package agent

import (
	"context"
	"encoding/json"
	"slices"
	"time"
)

type Provenance string

const (
	PlayerInput    Provenance = "player_input"
	Correspondence Provenance = "correspondence"
	Observation    Provenance = "observation"
	Note           Provenance = "note"
)

type Evidence struct {
	Source Provenance
	Text   string
}

type Request struct {
	Instructions  string
	Evidence      []Evidence
	Tools         []string
	Feedback      []Feedback
	Turn          int
	OutputLimit   int
	BudgetWarning bool
	FinalRequired bool
}

type ToolCall struct {
	Name      string
	Arguments json.RawMessage
}

type Response struct {
	Final        json.RawMessage
	Calls        []ToolCall
	OutputTokens int // Zero if omitted by the simulated provider.
}

type FailureClass string

const (
	NetworkFailure        FailureClass = "network"
	RequestTimeout        FailureClass = "request_timeout"
	RateLimited           FailureClass = "rate_limited"
	ServiceFailure        FailureClass = "service_failure"
	AuthenticationFailure FailureClass = "authentication"
	PermissionFailure     FailureClass = "permission"
	ConfigurationFailure  FailureClass = "configuration"
	ApplicationFailure    FailureClass = "application"
)

type Failure struct {
	Class      FailureClass
	RetryAfter time.Duration
}

// Provider opens an independent session per cycle. Implementations must honor
// contexts and NewSession must be safe to invoke concurrently.
type Provider interface {
	NewSession(context.Context) (Session, *Failure)
}

type Session interface {
	// Request advances logical continuation only after a successful attempt.
	// Scripted transport outcomes advance separately on each attempt.
	Request(context.Context, Request) (Response, *Failure)
}

type ScriptStep struct {
	Response Response
	Failure  *Failure
}

type ScriptedProvider struct {
	steps []ScriptStep
}

func NewScriptedProvider(steps []ScriptStep) *ScriptedProvider {
	copySteps := make([]ScriptStep, len(steps))
	for i, step := range steps {
		copySteps[i].Response = cloneResponse(step.Response)
		if step.Failure != nil {
			failure := *step.Failure
			copySteps[i].Failure = &failure
		}
	}
	return &ScriptedProvider{steps: copySteps}
}

func (p *ScriptedProvider) NewSession(ctx context.Context) (Session, *Failure) {
	if ctx.Err() != nil {
		return nil, &Failure{Class: RequestTimeout}
	}
	return &scriptSession{steps: p.steps}, nil
}

type scriptSession struct {
	steps []ScriptStep
	next  int
}

func (s *scriptSession) Request(ctx context.Context, _ Request) (Response, *Failure) {
	if ctx.Err() != nil {
		return Response{}, &Failure{Class: RequestTimeout}
	}
	if s.next == len(s.steps) {
		return Response{}, &Failure{Class: ConfigurationFailure}
	}
	step := s.steps[s.next]
	s.next++
	if step.Failure != nil {
		failure := *step.Failure
		return Response{}, &failure
	}
	return cloneResponse(step.Response), nil
}

func cloneResponse(response Response) Response {
	response.Final = slices.Clone(response.Final)
	response.Calls = slices.Clone(response.Calls)
	for i := range response.Calls {
		response.Calls[i].Arguments = slices.Clone(response.Calls[i].Arguments)
	}
	return response
}
