package agent

import (
	"context"
	"encoding/json"
	"log/slog"
	"math/rand/v2"
	"slices"
	"time"
)

type Category string

const (
	Routine     Category = "routine"
	Operational Category = "operational"
	Extended    Category = "extended"
)

type Budget struct {
	Turns          int
	CycleTimeout   time.Duration
	RequestTimeout time.Duration
	OutputLimit    int
}

func BudgetFor(category Category) (Budget, bool) {
	switch category {
	case Routine:
		return Budget{5, 60 * time.Second, 30 * time.Second, 4096}, true
	case Operational:
		return Budget{10, 120 * time.Second, 30 * time.Second, 8192}, true
	case Extended:
		return Budget{20, 300 * time.Second, 90 * time.Second, 16384}, true
	default:
		return Budget{}, false
	}
}

type Outcome string

const (
	Success         Outcome = "success"
	Exhausted       Outcome = "exhausted"
	Cancelled       Outcome = "cancelled"
	TerminalFailure Outcome = "terminal_failure"
)

type Result struct {
	Outcome Outcome
	Final   json.RawMessage
	Failure FailureClass
	Turns   int
	Retries int
}

type Task struct {
	Category      Category
	Prompt        Prompt
	Evidence      []Evidence
	Policy        ToolPolicy
	ValidateFinal func(context.Context, json.RawMessage) bool
}

// Timing supplies one coherent monotonic clock, timeout creation and
// cancelable waiting. Implementations shared across cycles must be concurrent.
type Timing interface {
	Now() time.Time
	WithTimeout(context.Context, time.Duration) (context.Context, context.CancelFunc)
	Wait(context.Context, time.Duration) error
}

type systemTiming struct{}

func (systemTiming) Now() time.Time { return time.Now() }

func (systemTiming) WithTimeout(ctx context.Context, duration time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, duration)
}

func (systemTiming) Wait(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return ctx.Err()
	}
}

type Runner struct {
	Provider Provider
	Timing   Timing // Nil uses the system clock.
	Jitter   func(time.Duration) time.Duration
	Operator *slog.Logger
}

const (
	maxCalls      = 8
	maxRetries    = 2
	maxRetryDelay = 5 * time.Second
)

// Run executes one independent cycle. Trust the caller to supply only
// participant-local evidence and a final validator appropriate to the task.
func (r Runner) Run(ctx context.Context, task Task) (result Result) {
	budget, valid := BudgetFor(task.Category)
	if !valid || r.Provider == nil || task.Prompt.text == "" || task.ValidateFinal == nil {
		return Result{Outcome: TerminalFailure, Failure: ConfigurationFailure}
	}
	for _, evidence := range task.Evidence {
		switch evidence.Source {
		case PlayerInput, Correspondence, Observation, Note:
		default:
			return Result{Outcome: TerminalFailure, Failure: ConfigurationFailure}
		}
	}
	if r.Timing == nil {
		r.Timing = systemTiming{}
	}
	if r.Jitter == nil {
		r.Jitter = func(base time.Duration) time.Duration {
			return rand.N(base / 2)
		}
	}
	start := r.Timing.Now()
	cycle, cancel := r.Timing.WithTimeout(ctx, budget.CycleTimeout)
	defer cancel()
	deadline := start.Add(budget.CycleTimeout)
	if callerDeadline, ok := ctx.Deadline(); ok {
		deadline = earlier(deadline, callerDeadline)
	}
	defer func() {
		if r.Operator != nil {
			r.Operator.Info("agent_cycle_finished", "category", task.Category, "outcome", result.Outcome,
				"failure_class", result.Failure, "latency_ms", r.Timing.Now().Sub(start).Milliseconds(),
				"turns", result.Turns, "retries", result.Retries)
		}
	}()
	stopped := func() bool {
		switch {
		case ctx.Err() != nil:
			result.Outcome = Cancelled
		case cycle.Err() != nil || !r.Timing.Now().Before(deadline):
			result.Outcome = Exhausted
		default:
			return false
		}
		return true
	}
	if stopped() {
		return result
	}
	session, failure := r.Provider.NewSession(cycle)
	if stopped() {
		return result
	}
	if failure != nil || session == nil {
		result.Outcome = TerminalFailure
		result.Failure = ApplicationFailure
		if failure != nil {
			result.Failure = normalizedFailure(failure.Class)
		}
		return result
	}
	var feedback []Feedback
	for turn := 1; turn <= budget.Turns; turn++ {
		if stopped() {
			return result
		}
		request := Request{
			Instructions: task.Prompt.text, Evidence: task.Evidence, Tools: task.Policy.allowed,
			Feedback: feedback, Turn: turn, OutputLimit: budget.OutputLimit,
			BudgetWarning: turn >= budget.Turns-1 || deadline.Sub(r.Timing.Now()) <= budget.RequestTimeout,
			FinalRequired: turn == budget.Turns,
		}
		if request.FinalRequired {
			request.Tools = task.Policy.final
		}
		result.Turns = turn
		response, failure := r.request(cycle, session, request, budget, deadline, &result.Retries)
		if stopped() {
			return result
		}
		if failure != "" {
			result.Failure = failure
			result.Outcome = TerminalFailure
			if isTransient(failure) {
				result.Outcome = Exhausted
			}
			return result
		}
		var final json.RawMessage
		final, feedback = processResponse(cycle, task, request, response)
		if stopped() {
			return result
		}
		if final != nil {
			result.Outcome = Success
			result.Final = final
			return result
		}
	}
	result.Outcome = Exhausted
	return result
}

func earlier(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}

func (r Runner) request(ctx context.Context, session Session, request Request, budget Budget, deadline time.Time, retries *int) (Response, FailureClass) {
	for attempt := 0; ; attempt++ {
		start := r.Timing.Now()
		timeout := min(budget.RequestTimeout, deadline.Sub(start))
		if timeout <= 0 || ctx.Err() != nil {
			return Response{}, RequestTimeout
		}
		if attempt > 0 {
			(*retries)++
		}
		attemptCtx, cancel := r.Timing.WithTimeout(ctx, timeout)
		response, failure := session.Request(attemptCtx, cloneRequest(request))
		class := FailureClass("")
		switch {
		case attemptCtx.Err() != nil || !r.Timing.Now().Before(start.Add(timeout)):
			class = RequestTimeout
		case failure != nil:
			class = normalizedFailure(failure.Class)
		}
		cancel()
		if r.Operator != nil {
			attrs := []any{"category_output_limit", request.OutputLimit, "turn", request.Turn,
				"attempt", attempt + 1, "failure_class", class,
				"latency_ms", r.Timing.Now().Sub(start).Milliseconds(), "tool_calls", len(response.Calls)}
			if response.OutputTokens > 0 {
				attrs = append(attrs, "output_tokens", response.OutputTokens)
			}
			r.Operator.Info("agent_request_finished", attrs...)
		}
		if class == "" {
			return response, ""
		}
		if ctx.Err() != nil || !isTransient(class) || attempt == maxRetries {
			return Response{}, class
		}
		base := 250 * time.Millisecond << attempt
		delay := base + min(max(r.Jitter(base), 0), base/2)
		if failure != nil {
			delay = min(maxRetryDelay, max(delay, failure.RetryAfter))
		}
		if delay >= deadline.Sub(r.Timing.Now()) || r.Timing.Wait(ctx, delay) != nil {
			return Response{}, class
		}
	}
}

func cloneRequest(request Request) Request {
	request.Evidence = slices.Clone(request.Evidence)
	request.Tools = slices.Clone(request.Tools)
	request.Feedback = slices.Clone(request.Feedback)
	for i := range request.Feedback {
		request.Feedback[i].Data = slices.Clone(request.Feedback[i].Data)
	}
	return request
}

func normalizedFailure(class FailureClass) FailureClass {
	switch class {
	case NetworkFailure, RequestTimeout, RateLimited, ServiceFailure,
		AuthenticationFailure, PermissionFailure, ConfigurationFailure:
		return class
	default:
		return ApplicationFailure
	}
}

func isTransient(class FailureClass) bool {
	switch class {
	case NetworkFailure, RequestTimeout, RateLimited, ServiceFailure:
		return true
	default:
		return false
	}
}
