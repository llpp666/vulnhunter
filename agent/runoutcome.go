package agent

import (
	"context"
	"strings"

	"github.com/Autumn-27/norma/llm"
)

// RunOutcome carries run-level facts that a terminal reason alone cannot express.
// The engine allocates one per run (WithRunOutcome), the worker fills it in before
// returning, and the engine reads it when routing the intent's terminal state.
type RunOutcome struct {
	// EmptyFinalTurn is true when the run finished as ReasonCompleted while its last
	// assistant turn produced neither body text nor a tool call — the model spent the
	// whole round thinking and stopped. The harness treats that as a natural end, so
	// the terminal reason says "completed" even though the run delivered nothing.
	// The engine must not record such an intent as done (see PD12): the planner would
	// otherwise believe the direction is covered and never schedule it again.
	EmptyFinalTurn bool
}

type runOutcomeKey struct{}

// WithRunOutcome attaches o to ctx so the worker can report run-level facts back.
// A nil o is a no-op, so callers can stay unconditional.
func WithRunOutcome(ctx context.Context, o *RunOutcome) context.Context {
	if o == nil {
		return ctx
	}
	return context.WithValue(ctx, runOutcomeKey{}, o)
}

// RunOutcomeFrom returns the outcome attached by WithRunOutcome, or nil.
func RunOutcomeFrom(ctx context.Context) *RunOutcome {
	if o, ok := ctx.Value(runOutcomeKey{}).(*RunOutcome); ok {
		return o
	}
	return nil
}

// lastTurnEmpty reports whether the newest assistant message carries neither text
// nor tool calls. Checking the session (not the stop hook) is deliberate: after one
// nudge the harness sets stopHookActive, so a second idle turn ends the run without
// ever calling the Stop hook again — the message list is the only reliable witness.
func lastTurnEmpty(msgs []llm.Message) bool {
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role != llm.RoleAssistant {
			continue
		}
		return strings.TrimSpace(msgs[i].Text()) == "" && len(msgs[i].ToolUses()) == 0
	}
	return false
}
