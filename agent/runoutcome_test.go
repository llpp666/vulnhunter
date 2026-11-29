package agent

import (
	"context"
	"testing"

	"github.com/Autumn-27/norma/llm"
)

func TestLastTurnEmpty(t *testing.T) {
	cases := []struct {
		name string
		msgs []llm.Message
		want bool
	}{
		{"no messages", nil, false},
		{"thinking only", []llm.Message{
			{Role: llm.RoleUser, Content: []llm.ContentBlock{llm.TextBlock("go")}},
			{Role: llm.RoleAssistant},
		}, true},
		{"whitespace only", []llm.Message{
			{Role: llm.RoleAssistant, Content: []llm.ContentBlock{llm.TextBlock("  \n\t ")}},
		}, true},
		{"text reply", []llm.Message{
			{Role: llm.RoleAssistant, Content: []llm.ContentBlock{llm.TextBlock("batch-1 判读完成 12 条")}},
		}, false},
		{"tool call", []llm.Message{
			{Role: llm.RoleAssistant, Content: []llm.ContentBlock{
				{Type: llm.BlockToolUse, ID: "t1", Name: "record_fact"},
			}},
		}, false},
		{"last assistant wins", []llm.Message{
			{Role: llm.RoleAssistant, Content: []llm.ContentBlock{llm.TextBlock("thinking out loud")}},
			{Role: llm.RoleUser, Content: []llm.ContentBlock{llm.TextBlock("continue")}},
			{Role: llm.RoleAssistant},
		}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := lastTurnEmpty(c.msgs); got != c.want {
				t.Fatalf("lastTurnEmpty() = %v, want %v", got, c.want)
			}
		})
	}
}

func TestRunOutcomeRoundTrip(t *testing.T) {
	if RunOutcomeFrom(context.Background()) != nil {
		t.Fatal("a bare context must not carry a run outcome")
	}
	o := &RunOutcome{}
	ctx := WithRunOutcome(context.Background(), o)
	if got := RunOutcomeFrom(ctx); got != o {
		t.Fatalf("RunOutcomeFrom() = %p, want %p", got, o)
	}
	o.EmptyFinalTurn = true
	if !RunOutcomeFrom(ctx).EmptyFinalTurn {
		t.Fatal("the worker mutates the shared outcome, the engine must see it")
	}
	if WithRunOutcome(ctx, nil) != ctx {
		t.Fatal("a nil outcome must be a no-op")
	}
}
