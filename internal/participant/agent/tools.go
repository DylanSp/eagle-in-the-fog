package agent

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
)

type FeedbackCode string

const (
	ToolResult       FeedbackCode = "tool_result"
	ToolUnknown      FeedbackCode = "unknown_tool"
	ToolUnauthorized FeedbackCode = "unauthorized_tool"
	ToolInvalid      FeedbackCode = "invalid_arguments"
	ToolFailed       FeedbackCode = "tool_failed"
	InvalidResponse  FeedbackCode = "invalid_response"
	TooManyCalls     FeedbackCode = "too_many_calls"
)

type Feedback struct {
	Code      FeedbackCode
	CallIndex int // -1 for feedback about a response as a whole.
	Data      json.RawMessage
}

// Tool callbacks must honor contexts. Handlers that exercise authority
// must check current authority immediately before the operation.
type Tool struct {
	Name     string
	Validate func(context.Context, json.RawMessage) bool
	Handle   func(context.Context, json.RawMessage) (json.RawMessage, error)
}

type Registry struct {
	tools map[string]Tool
}

var toolNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

func NewRegistry(tools ...Tool) (Registry, error) {
	registry := Registry{tools: make(map[string]Tool, len(tools))}
	for _, tool := range tools {
		if !toolNamePattern.MatchString(tool.Name) || tool.Validate == nil || tool.Handle == nil {
			return Registry{}, errors.New("invalid tool registration")
		}
		if _, exists := registry.tools[tool.Name]; exists {
			return Registry{}, errors.New("duplicate tool registration")
		}
		registry.tools[tool.Name] = tool
	}
	return registry, nil
}

type ToolPolicy struct {
	registry Registry
	allowed  []string
	final    []string
}

// Policy freezes the task allowlist and its explicit finalization subset.
func (r Registry) Policy(allowed, final []string) (ToolPolicy, error) {
	for _, name := range allowed {
		if _, exists := r.tools[name]; !exists {
			return ToolPolicy{}, errors.New("unknown tool in policy")
		}
	}
	for _, name := range final {
		if !slices.Contains(allowed, name) {
			return ToolPolicy{}, errors.New("finalization tool is outside the allowlist")
		}
	}
	return ToolPolicy{registry: r, allowed: sortedUnique(allowed), final: sortedUnique(final)}, nil
}

func sortedUnique(names []string) []string {
	names = slices.Clone(names)
	slices.Sort(names)
	return slices.Compact(names)
}

func processResponse(ctx context.Context, task Task, request Request, response Response) (json.RawMessage, []Feedback) {
	if len(response.Calls) > maxCalls {
		return nil, []Feedback{{Code: TooManyCalls, CallIndex: -1}}
	}
	final := len(response.Final) != 0
	if response.OutputTokens < 0 || response.OutputTokens > request.OutputLimit ||
		(!final && (request.FinalRequired || len(response.Calls) == 0)) ||
		(final && (!json.Valid(response.Final) || !task.ValidateFinal(ctx, slices.Clone(response.Final)))) {
		return nil, []Feedback{{Code: InvalidResponse, CallIndex: -1}}
	}
	feedback := make([]Feedback, 0, len(response.Calls))
	for i, call := range response.Calls {
		if ctx.Err() != nil {
			return nil, nil
		}
		tool, exists := task.Policy.registry.tools[call.Name]
		var code FeedbackCode
		switch {
		case !exists:
			code = ToolUnknown
		case !slices.Contains(request.Tools, call.Name):
			code = ToolUnauthorized
		case !json.Valid(call.Arguments) || !tool.Validate(ctx, slices.Clone(call.Arguments)):
			code = ToolInvalid
		}
		if code != "" {
			feedback = append(feedback, Feedback{Code: code, CallIndex: i})
		}
	}
	if len(feedback) != 0 {
		return nil, feedback
	}
	for i, call := range response.Calls {
		if ctx.Err() != nil {
			return nil, nil
		}
		data, err := task.Policy.registry.tools[call.Name].Handle(ctx, slices.Clone(call.Arguments))
		if err != nil || !json.Valid(data) {
			return nil, append(feedback, Feedback{Code: ToolFailed, CallIndex: i})
		}
		feedback = append(feedback, Feedback{Code: ToolResult, CallIndex: i, Data: slices.Clone(data)})
	}
	if final {
		return slices.Clone(response.Final), nil
	}
	return nil, feedback
}
