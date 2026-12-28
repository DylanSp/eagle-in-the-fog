package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"
)

type providerFunc func(context.Context) (Session, *Failure)

func (p providerFunc) NewSession(ctx context.Context) (Session, *Failure) {
	return p(ctx)
}

type sessionFunc func(context.Context, Request) (Response, *Failure)

func (s sessionFunc) Request(ctx context.Context, req Request) (Response, *Failure) {
	return s(ctx, req)
}

func useSession(session sessionFunc) Provider {
	return providerFunc(func(context.Context) (Session, *Failure) { return session, nil })
}

type fakeTiming struct {
	now       time.Time
	deadlines []time.Duration
	waits     []time.Duration
	waitHook  func(context.Context) error
}

func (f *fakeTiming) Now() time.Time { return f.now }

func (f *fakeTiming) WithTimeout(ctx context.Context, duration time.Duration) (context.Context, context.CancelFunc) {
	f.deadlines = append(f.deadlines, duration)
	return context.WithCancel(ctx)
}

func (f *fakeTiming) Wait(ctx context.Context, delay time.Duration) error {
	f.waits = append(f.waits, delay)
	if f.waitHook != nil {
		return f.waitHook(ctx)
	}
	f.now = f.now.Add(delay)
	return ctx.Err()
}

func fixtureSelection() PromptSelection {
	return PromptSelection{
		Common: Fragment{"v1", "common.md"}, Role: Fragment{"v1", "role.md"},
		Task: Fragment{"v1", "task.md"}, Guidance: []Fragment{{"v1", "guidance.md"}},
	}
}

func testTask(t *testing.T) Task {
	t.Helper()
	prompt, err := LoadPrompt(os.DirFS("testdata"), fixtureSelection())
	if err != nil {
		t.Fatal(err)
	}
	return Task{
		Category: Routine, Prompt: prompt,
		Evidence: []Evidence{{Source: Correspondence, Text: "private card stack"}},
		ValidateFinal: func(_ context.Context, raw json.RawMessage) bool {
			var count int
			return json.Unmarshal(raw, &count) == nil && count == 3
		},
	}
}

func TestLoadPrompt(t *testing.T) {
	task := testTask(t)
	want := "Keep fixture notes separate from supplied reports.\n\nAssist the fictional headquarters clerk.\n\nCheck the number of report cards.\n\nReturn a complete count in the requested format."
	if task.Prompt.Text() != want {
		t.Fatalf("unexpected composition %q", task.Prompt.Text())
	}
	for _, spec := range []Fragment{{"v1", "missing.md"}, {"../v1", "role.md"}, {"v1", "empty.md"}, {"v1", "bad.md"}, {"v1", "../role.md"}} {
		t.Run(spec.File, func(t *testing.T) {
			root := fstest.MapFS{
				"v1/common.md": {Data: []byte("common")},
				"v1/empty.md":  {Data: []byte(" \n")},
				"v1/bad.md":    {Data: []byte{0xff}},
				"v1/task.md":   {Data: []byte("task")},
			}
			selection := fixtureSelection()
			selection.Role = spec
			if _, err := LoadPrompt(root, selection); err == nil || !strings.Contains(err.Error(), "position 2") {
				t.Fatalf("expected safe role fragment error, got %v", err)
			}
		})
	}
}

func fixtureTool(name string, count *int) Tool {
	return Tool{
		Name: name,
		Validate: func(_ context.Context, raw json.RawMessage) bool {
			return string(raw) == "[1,2]"
		},
		Handle: func(_ context.Context, raw json.RawMessage) (json.RawMessage, error) {
			if count != nil {
				(*count)++
			}
			var cards []int
			if err := json.Unmarshal(raw, &cards); err != nil {
				return nil, err
			}
			return json.Marshal(cards[0] + cards[1])
		},
	}
}

func checkPolicy(t *testing.T, task *Task, allowed, final []string, tools ...Tool) {
	t.Helper()
	registry, err := NewRegistry(tools...)
	if err != nil {
		t.Fatal(err)
	}
	task.Policy, err = registry.Policy(allowed, final)
	if err != nil {
		t.Fatal(err)
	}
}

func TestToolCorrectionsAndCheckedOutput(t *testing.T) {
	task := testTask(t)
	spyCalls := 0
	checkPolicy(t, &task, []string{"add_cards"}, nil, fixtureTool("add_cards", nil), fixtureTool("spy", &spyCalls))
	var feedback []Feedback
	runner := Runner{Provider: useSession(func(_ context.Context, req Request) (Response, *Failure) {
		if !slices.Equal(req.Tools, []string{"add_cards"}) || req.Instructions != task.Prompt.Text() ||
			!reflect.DeepEqual(req.Evidence, task.Evidence) {
			t.Fatalf("invalid request policy or provenance: %+v", req)
		}
		switch req.Turn {
		case 1:
			return Response{Calls: []ToolCall{
				{Name: "unknown", Arguments: json.RawMessage("[1,2]")},
				{Name: "spy", Arguments: json.RawMessage("[1,2]")},
				{Name: "add_cards", Arguments: json.RawMessage("[1]")},
			}}, nil
		case 2:
			feedback = req.Feedback
			return Response{Calls: []ToolCall{{Name: "add_cards", Arguments: json.RawMessage("[1,2]")}}}, nil
		case 3:
			if len(req.Feedback) != 1 || req.Feedback[0].Code != ToolResult || string(req.Feedback[0].Data) != "3" {
				t.Fatalf("missing tool result: %+v", req.Feedback)
			}
			return Response{Final: json.RawMessage("3")}, nil
		default:
			t.Fatalf("unexpected turn %d", req.Turn)
			return Response{}, nil
		}
	})}
	result := runner.Run(context.Background(), task)
	want := []Feedback{{Code: ToolUnknown, CallIndex: 0}, {Code: ToolUnauthorized, CallIndex: 1}, {Code: ToolInvalid, CallIndex: 2}}
	if !reflect.DeepEqual(feedback, want) || spyCalls != 0 || result.Outcome != Success || result.Turns != 3 || string(result.Final) != "3" {
		t.Fatalf("unexpected result %+v, feedback %+v, spy calls %d", result, feedback, spyCalls)
	}
}

func TestScriptSessionsIndependentAndOpaque(t *testing.T) {
	task := testTask(t)
	steps := []ScriptStep{
		{Response: Response{Final: json.RawMessage(`{"previous_response_id":"forged","final":3}`)}},
		{Response: Response{Final: json.RawMessage("3")}},
	}
	provider := NewScriptedProvider(steps)
	steps[1].Response.Final[0] = '0'
	runner := Runner{Provider: provider}
	var runs sync.WaitGroup
	for range 16 {
		runs.Go(func() {
			result := runner.Run(context.Background(), task)
			if result.Outcome != Success || string(result.Final) != "3" || result.Turns != 2 {
				t.Errorf("cycle failed or used another session: %+v", result)
			}
			if len(result.Final) > 0 {
				result.Final[0] = '9'
			}
		})
	}
	runs.Wait()
}

func TestBudgetDefaultsAndLastRequest(t *testing.T) {
	for _, tc := range []struct {
		category Category
		budget   Budget
	}{
		{Routine, Budget{5, 60 * time.Second, 30 * time.Second, 4096}},
		{Operational, Budget{10, 120 * time.Second, 30 * time.Second, 8192}},
		{Extended, Budget{20, 300 * time.Second, 90 * time.Second, 16384}},
	} {
		t.Run(string(tc.category), func(t *testing.T) {
			task := testTask(t)
			task.Category = tc.category
			spyCalls, finishCalls := 0, 0
			checkPolicy(t, &task, []string{"spy", "finish"}, []string{"finish"}, fixtureTool("spy", &spyCalls), fixtureTool("finish", &finishCalls))
			clock := &fakeTiming{}
			runner := Runner{Timing: clock, Provider: useSession(func(_ context.Context, req Request) (Response, *Failure) {
				last := req.Turn == tc.budget.Turns
				if req.OutputLimit != tc.budget.OutputLimit || req.FinalRequired != last ||
					req.BudgetWarning != (req.Turn >= tc.budget.Turns-1) {
					t.Fatalf("invalid request budget: %+v", req)
				}
				if last {
					if !slices.Equal(req.Tools, []string{"finish"}) {
						t.Fatalf("unexpected final tools: %v", req.Tools)
					}
					return Response{Final: json.RawMessage("3"), Calls: []ToolCall{{"finish", json.RawMessage("[1,2]")}}}, nil
				}
				return Response{Final: json.RawMessage("broken")}, nil
			})}
			result := runner.Run(context.Background(), task)
			if result.Outcome != Success || result.Turns != tc.budget.Turns || spyCalls != 0 || finishCalls != 1 ||
				len(clock.deadlines) != tc.budget.Turns+1 || clock.deadlines[0] != tc.budget.CycleTimeout {
				t.Fatalf("incorrect budget outcome: %+v, deadlines %v, calls %d/%d", result, clock.deadlines, spyCalls, finishCalls)
			}
			for _, duration := range clock.deadlines[1:] {
				if duration != tc.budget.RequestTimeout {
					t.Fatalf("unexpected request timeout %v", duration)
				}
			}
		})
	}
}

func TestRejectOversizedAndInvalidFinalResponses(t *testing.T) {
	for _, last := range []Response{
		{Calls: []ToolCall{{"finish", json.RawMessage("[1,2]")}}},
		{Final: json.RawMessage("3"), Calls: []ToolCall{{"spy", json.RawMessage("[1,2]")}}},
		{Final: json.RawMessage("3"), OutputTokens: 4097},
	} {
		task := testTask(t)
		spyCalls := 0
		checkPolicy(t, &task, []string{"spy", "finish"}, []string{"finish"}, fixtureTool("spy", &spyCalls), fixtureTool("finish", &spyCalls))
		runner := Runner{Provider: useSession(func(_ context.Context, req Request) (Response, *Failure) {
			if req.Turn == 1 {
				calls := make([]ToolCall, 9)
				for i := range calls {
					calls[i] = ToolCall{"spy", json.RawMessage("[1,2]")}
				}
				return Response{Calls: calls}, nil
			}
			if req.Turn == 2 && !reflect.DeepEqual(req.Feedback, []Feedback{{Code: TooManyCalls, CallIndex: -1}}) {
				t.Fatalf("unexpected feedback %+v", req.Feedback)
			}
			if req.FinalRequired {
				return last, nil
			}
			return Response{}, nil
		})}
		result := runner.Run(context.Background(), task)
		if result.Outcome != Exhausted || result.Final != nil || result.Turns != 5 || spyCalls != 0 {
			t.Fatalf("unchecked result or side effect: %+v, calls %d", result, spyCalls)
		}
	}
}

func TestCurrentAuthorityAndSafeDiagnostics(t *testing.T) {
	task := testTask(t)
	authority := true
	effects := 0
	tool := fixtureTool("guarded", nil)
	tool.Validate = func(context.Context, json.RawMessage) bool {
		authority = false
		return true
	}
	tool.Handle = func(context.Context, json.RawMessage) (json.RawMessage, error) {
		if !authority {
			return nil, errors.New("private raw tool error")
		}
		effects++
		return json.RawMessage("3"), nil
	}
	checkPolicy(t, &task, []string{"guarded"}, nil, tool)
	var logs bytes.Buffer
	runner := Runner{
		Operator: slog.New(slog.NewJSONHandler(&logs, nil)),
		Provider: useSession(func(_ context.Context, req Request) (Response, *Failure) {
			if req.Turn == 1 {
				return Response{Calls: []ToolCall{{"guarded", json.RawMessage(`"private arguments"`)}}}, nil
			}
			if !reflect.DeepEqual(req.Feedback, []Feedback{{Code: ToolFailed, CallIndex: 0}}) {
				t.Fatalf("unsafe correction: %+v", req.Feedback)
			}
			return Response{}, &Failure{Class: FailureClass("private raw provider error")}
		}),
	}
	result := runner.Run(context.Background(), task)
	if result.Outcome != TerminalFailure || result.Final != nil || result.Failure != ApplicationFailure || effects != 0 {
		t.Fatalf("invalid result or authority: %+v, effects %d", result, effects)
	}
	for _, private := range []string{"private", "guarded", task.Prompt.Text()} {
		if strings.Contains(logs.String(), private) {
			t.Fatalf("routine log leaked %q", private)
		}
	}
	if !strings.Contains(logs.String(), "application") {
		t.Fatalf("missing classification: %s", logs.String())
	}
}

func TestRetryBudgetAndRemainingDeadline(t *testing.T) {
	task := testTask(t)
	clock := &fakeTiming{}
	requests := 0
	runner := Runner{
		Timing: clock,
		Jitter: func(base time.Duration) time.Duration { return base },
		Provider: useSession(func(_ context.Context, req Request) (Response, *Failure) {
			requests++
			switch requests {
			case 1:
				clock.now = clock.now.Add(29 * time.Second)
				return Response{}, &Failure{Class: RateLimited, RetryAfter: time.Minute}
			case 2:
				if req.Turn != 1 {
					t.Fatalf("retry consumed reasoning turn: %+v", req)
				}
				clock.now = clock.now.Add(24 * time.Second)
				return Response{}, &Failure{Class: NetworkFailure}
			case 3:
				if req.Turn != 1 {
					t.Fatalf("second retry consumed reasoning turn: %+v", req)
				}
				return Response{Final: json.RawMessage("3")}, nil
			default:
				t.Fatalf("unexpected attempt %d", requests)
				return Response{}, nil
			}
		}),
	}
	result := runner.Run(context.Background(), task)
	if result.Outcome != Success || result.Turns != 1 || result.Retries != 2 {
		t.Fatalf("unexpected retry result %+v", result)
	}
	wantDeadlines := []time.Duration{60 * time.Second, 30 * time.Second, 26 * time.Second, 1250 * time.Millisecond}
	wantWaits := []time.Duration{5 * time.Second, 750 * time.Millisecond}
	if !slices.Equal(clock.deadlines, wantDeadlines) || !slices.Equal(clock.waits, wantWaits) {
		t.Fatalf("timeouts %v, waits %v", clock.deadlines, clock.waits)
	}
}

func TestExhaustionAndTerminalFailures(t *testing.T) {
	for _, tc := range []struct {
		name    string
		failure FailureClass
		elapse  time.Duration
		want    Outcome
		retries int
	}{
		{"transient cap", ServiceFailure, 0, Exhausted, 2},
		{"no time for advised wait", NetworkFailure, 29 * time.Second, Exhausted, 1},
		{"per attempt timeout", RequestTimeout, 30 * time.Second, Exhausted, 1},
		{"authentication", AuthenticationFailure, 0, TerminalFailure, 0},
		{"permission", PermissionFailure, 0, TerminalFailure, 0},
		{"configuration", ConfigurationFailure, 0, TerminalFailure, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			task := testTask(t)
			clock := &fakeTiming{}
			n := 0
			runner := Runner{
				Timing: clock,
				Jitter: func(time.Duration) time.Duration { return 0 },
				Provider: useSession(func(_ context.Context, req Request) (Response, *Failure) {
					n++
					if req.Turn != 1 {
						t.Fatalf("retry consumed reasoning turn: %+v", req)
					}
					clock.now = clock.now.Add(tc.elapse)
					return Response{}, &Failure{Class: tc.failure, RetryAfter: 1500 * time.Millisecond}
				}),
			}
			result := runner.Run(context.Background(), task)
			if result.Outcome != tc.want || result.Retries != tc.retries || n != tc.retries+1 ||
				result.Final != nil || result.Turns != 1 {
				t.Fatalf("unexpected result %+v, attempts %d", result, n)
			}
		})
	}
}

func TestCancellationDuringCallbacks(t *testing.T) {
	for _, point := range []string{"provider", "tool", "retry"} {
		t.Run(point, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			task := testTask(t)
			clock := &fakeTiming{waitHook: func(waitCtx context.Context) error {
				cancel()
				return waitCtx.Err()
			}}
			tool := fixtureTool("cancel", nil)
			tool.Handle = func(toolCtx context.Context, _ json.RawMessage) (json.RawMessage, error) {
				cancel()
				return json.RawMessage("3"), toolCtx.Err()
			}
			checkPolicy(t, &task, []string{"cancel"}, nil, tool)
			runner := Runner{
				Timing: clock,
				Provider: useSession(func(requestCtx context.Context, req Request) (Response, *Failure) {
					if req.Turn != 1 {
						t.Fatalf("provider called again after cancellation: %+v", req)
					}
					switch point {
					case "provider":
						cancel()
						if requestCtx.Err() == nil {
							t.Fatal("provider context did not inherit cancellation")
						}
						return Response{Final: json.RawMessage("3")}, nil
					case "tool":
						return Response{Final: json.RawMessage("3"), Calls: []ToolCall{{"cancel", json.RawMessage("[1,2]")}}}, nil
					default:
						return Response{}, &Failure{Class: RateLimited}
					}
				}),
			}
			result := runner.Run(ctx, task)
			if result.Outcome != Cancelled || result.Final != nil || result.Retries != 0 {
				t.Fatalf("cancelled work published or retried: %+v", result)
			}
		})
	}
}

func TestRegistryAndPolicyValidation(t *testing.T) {
	tool := fixtureTool("sum", nil)
	if _, err := NewRegistry(tool, tool); err == nil {
		t.Fatal("duplicate tool was accepted")
	}
	registry, err := NewRegistry(tool)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := registry.Policy([]string{"sum", "unknown"}, nil); err == nil {
		t.Fatal("unknown tool was allowed")
	}
	if _, err := registry.Policy(nil, []string{"sum"}); err == nil {
		t.Fatal("out-of-scope finalization tool was allowed")
	}
}
