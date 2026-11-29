package server

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Autumn-27/norma/llm"
)

// framingOnly is exactly what a gateway that answers 200 with nothing produces
// once the SDK is done with it: message start/delta/stop, no content.
func framingOnly() []llm.StreamEvent {
	return []llm.StreamEvent{
		{Type: llm.SEMessageStart, Usage: llm.Usage{InputTokens: 38238, OutputTokens: 190}},
		{Type: llm.SEMessageDelta, StopReason: "end_turn", Usage: llm.Usage{InputTokens: 38238, OutputTokens: 190}},
		{Type: llm.SEMessageStop},
	}
}

func withZeroEmptyStreamBackoff() func() {
	prev := emptyStreamBackoff
	emptyStreamBackoff = 0
	return func() { emptyStreamBackoff = prev }
}

// An empty stream must never reach the caller as an assistant turn: it is
// replayed once and then reported as errEmptyModelStream, so the intent re-runs
// instead of dying as "the model thought and stopped".
func TestEmptyStreamGuardReplaysThenErrors(t *testing.T) {
	defer withZeroEmptyStreamBackoff()()

	inner := &scriptedLLMProvider{events: framingOnly()}
	guard := withEmptyStreamGuard(inner, "test")

	var delivered []llm.StreamEvent
	var gotErr error
	for ev, err := range guard.Stream(context.Background(), llm.CompletionRequest{}) {
		if err != nil {
			gotErr = err
			break
		}
		delivered = append(delivered, ev)
	}

	if !errors.Is(gotErr, errEmptyModelStream) {
		t.Fatalf("want errEmptyModelStream, got %v", gotErr)
	}
	// Nothing that commits output may reach the caller — otherwise the harness
	// reads the attempt as a finished turn again. The attempt's usage is still
	// re-emitted as one message_start so the physical call gets billed.
	for _, ev := range delivered {
		switch ev.Type {
		case llm.SEMessageStart:
		case llm.SEMessageDelta, llm.SEMessageStop:
			t.Fatalf("framing event %s must not be delivered on an empty stream", ev.Type)
		default:
			t.Fatalf("unexpected event %s delivered on an empty stream", ev.Type)
		}
	}
	if len(delivered) == 1 && delivered[0].Usage.InputTokens != 38238 {
		t.Fatalf("usage of the failed attempt must be preserved, got %+v", delivered[0].Usage)
	}
	if want := emptyStreamExtraAttempts + 1; inner.calls != want {
		t.Fatalf("want %d provider calls (1 + %d replays), got %d", want, emptyStreamExtraAttempts, inner.calls)
	}
}

// A healthy stream is passed through untouched, buffered prefix included, and
// must not be replayed.
func TestEmptyStreamGuardPassesContentThrough(t *testing.T) {
	defer withZeroEmptyStreamBackoff()()

	inner := &scriptedLLMProvider{events: []llm.StreamEvent{
		{Type: llm.SEMessageStart, Usage: llm.Usage{InputTokens: 12}},
		{Type: llm.SETextDelta, Text: "hello"},
		{Type: llm.SEMessageDelta, StopReason: "end_turn"},
		{Type: llm.SEMessageStop},
	}}
	guard := withEmptyStreamGuard(inner, "test")

	var delivered []llm.StreamEvent
	for ev, err := range guard.Stream(context.Background(), llm.CompletionRequest{}) {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		delivered = append(delivered, ev)
	}

	if inner.calls != 1 {
		t.Fatalf("healthy stream must not be replayed, provider calls = %d", inner.calls)
	}
	if len(delivered) != 4 {
		t.Fatalf("want all 4 events delivered in order, got %d", len(delivered))
	}
	if delivered[1].Text != "hello" {
		t.Fatalf("content must survive buffering, got %q", delivered[1].Text)
	}
}

// A tool-call-only turn is real work: it must commit, not be mistaken for an
// empty stream.
func TestEmptyStreamGuardAcceptsToolCallOnlyTurn(t *testing.T) {
	defer withZeroEmptyStreamBackoff()()

	inner := &scriptedLLMProvider{events: []llm.StreamEvent{
		{Type: llm.SEMessageStart},
		{Type: llm.SEToolUseStart},
		{Type: llm.SEMessageDelta, StopReason: "tool_use"},
		{Type: llm.SEMessageStop},
	}}
	guard := withEmptyStreamGuard(inner, "test")

	count := 0
	for _, err := range guard.Stream(context.Background(), llm.CompletionRequest{}) {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		count++
	}
	if inner.calls != 1 {
		t.Fatalf("tool-only turn must not be replayed, provider calls = %d", inner.calls)
	}
	if count != 4 {
		t.Fatalf("want 4 events, got %d", count)
	}
}

// A caller that cancels while the guard is backing off must not wait out the
// whole backoff and must see the cancellation, not a model error.
func TestEmptyStreamGuardHonoursCancellation(t *testing.T) {
	prev := emptyStreamBackoff
	emptyStreamBackoff = time.Hour
	defer func() { emptyStreamBackoff = prev }()

	ctx, cancel := context.WithCancel(context.Background())
	inner := &scriptedLLMProvider{events: framingOnly()}
	guard := withEmptyStreamGuard(inner, "test")

	cancel()
	var gotErr error
	for _, err := range guard.Stream(ctx, llm.CompletionRequest{}) {
		if err != nil {
			gotErr = err
			break
		}
	}
	if !errors.Is(gotErr, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", gotErr)
	}
	if inner.calls != 1 {
		t.Fatalf("cancelled run must not replay, provider calls = %d", inner.calls)
	}
}
