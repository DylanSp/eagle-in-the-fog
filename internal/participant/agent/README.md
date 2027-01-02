# Simulated reasoning cycles

DEV-06 implements one offline reasoning cycle under ADR-0037, ADR-0040 and
ADR-0043. The trusted caller constructs a `Task` and calls
`Runner.Run(ctx, task) Result`. The caller owns scheduling, freshness and
conversation checks, durable publication and any recovery after the result.
Each cycle opens its own provider session. A session's trusted provider
implementation manages its private continuation. The model payload supplies
only candidate final JSON and named tool calls. There is no model-supplied
session selector.

## Example

The example is for the test fixture root, relative to this package.

```go
prompt, err := agent.LoadPrompt(os.DirFS("testdata"), agent.PromptSelection{
    Common: agent.Fragment{Version: "v1", File: "common.md"},
    Role:   agent.Fragment{Version: "v1", File: "role.md"},
    Task:   agent.Fragment{Version: "v1", File: "task.md"},
})
if err != nil {
    return err
}

runner := agent.Runner{Provider: agent.NewScriptedProvider([]agent.ScriptStep{
    {Response: agent.Response{Final: json.RawMessage("3")}},
})}
result := runner.Run(ctx, agent.Task{
    Category: agent.Routine,
    Prompt:   prompt,
    Evidence: []agent.Evidence{{Source: agent.Observation, Text: "Three report cards"}},
    ValidateFinal: func(_ context.Context, raw json.RawMessage) bool {
        return string(raw) == "3"
    },
})
```

`LoadPrompt(fs.FS, PromptSelection) (Prompt, error)` reads common, role, task
and the ordered guidance list. The caller selects and controls the versioned
filesystem and files, including any symbolic links. Content must be readable,
nonempty UTF-8 Markdown with no NULs. Keep caller configuration separate from
provider output. Evidence has an explicit provenance and remains a separate
field from instructions. The caller is responsible for validating access to
the evidence and giving it the correct provenance.

`NewRegistry(...Tool) (Registry, error)` validates unique tool registrations.
`Registry.Policy(allowed, final []string) (ToolPolicy, error)` snapshots the
task allowlist and its finalization subset. Validators are pure and handlers
must check current authority if they exercise it. Both callbacks should
honor context cancellation. A denied call rejects its batch before any
handler starts. After validation, handlers run in order. A handler error
stops the batch and preserves feedback from earlier successful calls.
Use deterministic fixture tools. Durable authority, transactions and
reconciliation belong to future callers. Handler errors produce fixed
correction codes so internal error details stay inside the handler.

`Provider.NewSession(ctx) (Session, *Failure)` creates an independent cycle.
`Session.Request(ctx, Request) (Response, *Failure)` accepts immutable request
inputs supplied as fresh copies. The provider must honor cancellation and
the output limit and advance logical continuation only after a successful
request. The simulator advances its separate transport-outcome cursor on
each request attempt, including failures, so tests can script retry sequences. Reapply prompts, evidence and
tool policy each request. Propagate supplied output usage and reject a
response if reported output exceeds the limit. A last-turn response must
contain validated final JSON before any allowed finalization tool runs.
A tool failure bars publication of that response's final output.

`BudgetFor(category) (Budget, bool)` exposes the ADR-0043 defaults. Each
reasoning turn may retry up to twice for a classified transient failure.
Backoffs start at 250 ms and 500 ms with nonnegative jitter up to half the
base. Retry hints can raise the delay to at most five seconds. If the
resulting delay leaves no time for another request, the cycle returns
exhaustion. Inject `Timing` and `Jitter` to control wall-time decisions in
tests. Tool and validation callbacks run under the remaining cycle context.

The result carries checked JSON on success and safe outcome, failure and
count fields for recovery. Invalid responses consume their turn. Exhaustion
covers a budget limit or a transient request with no retry left.
Cancellation includes a caller deadline. Confirmed terminal failures carry
an allowlisted classification. Pass a dedicated operator-only slog logger
for routine events. Events carry duration, counts, reported usage and
classified outcomes. Operations should use a logger whose bound attributes
also follow the routine diagnostics allowlist.
