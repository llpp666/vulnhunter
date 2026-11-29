package server

import (
	"context"
	"errors"
	"iter"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Autumn-27/norma/llm"
)

// errEmptyModelStream reports a completion whose stream carried no model output
// at all: no text, no thinking, no tool call.
//
// This is NOT the same thing as a "thinking-only turn". There the model reasoned
// and stopped: thinking deltas were streamed, the harness saw an assistant message
// with reasoning but no body, and the engine's idle-turn nudge (steerHooks.Stop)
// is the right remedy — it appends an instruction so the model continues from the
// thinking it already produced.
//
// Here nothing at all was produced. In practice that is a gateway answering 200
// with an error body or an empty SSE shell: the SDK's scanner finds no frames,
// judges the attempt an empty completion, re-sends it twice (llm.emptyResponseRetries),
// and finally surfaces an EMPTY assistant message. The harness reports that as a
// natural end (end_turn), so the upstream's real failure is lost and the run dies
// as "ended on an empty turn ... marking exhausted" after burning the intent budget.
//
// Observed on deepseek-v4.1-flash behind hk2.geek2api.com: three identical 200s
// per turn, six in a row for one worker, "cut off" right after a successful
// navigate (tasks 54 and 58).
var errEmptyModelStream = errors.New("stream carried no model output (no text, no thinking, no tool call)")

// emptyStreamExtraAttempts bounds the guard's own replay of a stream that
// produced nothing. The SDK already re-sent the request twice, so more replays
// mostly burn tokens and wall clock; one extra attempt absorbs a burst, and a
// deterministic silence is surfaced as a model error so layer ⑤ re-runs the
// intent in a fresh session instead of hiding inside an empty turn.
const emptyStreamExtraAttempts = 1

// emptyStreamBackoff is the pause before the guard's replay of an empty stream.
// Deliberately longer than the SDK's own ladder: a gateway that just answered
// with an empty body needs a moment, not a microsecond. A var, not a const, so
// tests can zero it.
var emptyStreamBackoff = 2 * time.Second

// emptyStreamGuard wraps a provider so that "200 but no model output" becomes a
// retry and then an error, instead of an empty assistant message the harness has
// to interpret.
//
// Every event is buffered until the first one that carries model output, so a
// replay can never duplicate content the caller already received. The buffer is
// dropped on replay (and on error) for the same reason — nothing was delivered,
// so nothing must be repeated.
type emptyStreamGuard struct {
	inner  llm.Provider
	taskID string
}

func withEmptyStreamGuard(p llm.Provider, taskID string) llm.Provider {
	if p == nil {
		return nil
	}
	return &emptyStreamGuard{inner: p, taskID: taskID}
}

func (g *emptyStreamGuard) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error) {
	return g.inner.Complete(ctx, req)
}

// carriesModelOutput reports whether an event is actual model work: body text,
// thinking text, or a tool call (start / input JSON / signature). Message start,
// message delta and message stop are framing — an empty completion consists of
// nothing but those, which is exactly what this guard has to catch.
func carriesModelOutput(ev llm.StreamEvent) bool {
	switch ev.Type {
	case llm.SETextDelta, llm.SEThinkingDelta, llm.SEToolInputJSON,
		llm.SEThinkingSignature, llm.SERedactedThinking, llm.SEToolUseSignature:
		return ev.Text != ""
	case llm.SEToolUseStart:
		return true
	}
	return false
}

func (g *emptyStreamGuard) Stream(ctx context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error] {
	return func(yield func(llm.StreamEvent, error) bool) {
		for attempt := 0; ; attempt++ {
			var buffered []llm.StreamEvent
			produced := false
			var streamErr error
			for ev, err := range g.inner.Stream(ctx, req) {
				if err != nil {
					streamErr = err
					break
				}
				if !produced {
					if !carriesModelOutput(ev) {
						buffered = append(buffered, ev)
						continue
					}
					produced = true
					for _, b := range buffered {
						if !yield(b, nil) {
							return
						}
					}
					buffered = nil
				}
				if !yield(ev, nil) {
					return
				}
			}
			// A real error is the engine's / SDK's business: nothing was delivered,
			// so drop the framing we buffered and let the existing retry layers
			// (same-provider safe window, profile failover) see the bare error.
			// The attempt's usage still has to be billed, though: it is re-emitted
			// as one message_start, exactly like task_llm's pendingUsage path — a
			// message_start does not commit output, so the attempt stays replayable.
			if streamErr != nil {
				yieldBufferedUsage(yield, buffered)
				yield(llm.StreamEvent{}, streamErr)
				return
			}
			// Cancelled before anything arrived: report the cancellation, not a
			// model error — the caller stopped us, the provider did nothing wrong.
			if !produced && ctx.Err() != nil {
				yield(llm.StreamEvent{}, ctx.Err())
				return
			}
			if produced {
				for _, b := range buffered {
					if !yield(b, nil) {
						return
					}
				}
				return
			}
			if attempt < emptyStreamExtraAttempts && ctx.Err() == nil {
				log.Printf("[task-llm] task %s %s (%d/%d), replaying the request",
					g.taskID, emptyStreamDiagnostics("stream carried no model output", buffered), attempt+1, emptyStreamExtraAttempts)
				select {
				case <-ctx.Done():
					yield(llm.StreamEvent{}, ctx.Err())
					return
				case <-time.After(emptyStreamBackoff):
				}
				continue
			}
			log.Printf("[task-llm] task %s %s, surfacing it as a model error after %d attempts",
				g.taskID, emptyStreamDiagnostics("stream carried no model output", buffered), attempt+1)
			yieldBufferedUsage(yield, buffered)
			yield(llm.StreamEvent{}, errEmptyModelStream)
			return
		}
	}
}

// yieldBufferedUsage re-emits the usage of an attempt whose events are being
// dropped. The caller bills per physical attempt, so losing it would under-report
// cost; a lone message_start carries usage without committing output, which keeps
// the attempt replayable by the layers above.
func yieldBufferedUsage(yield func(llm.StreamEvent, error) bool, buffered []llm.StreamEvent) {
	if u := pendingUsage(buffered); u != (llm.Usage{}) {
		yield(llm.StreamEvent{Type: llm.SEMessageStart, Usage: u}, nil)
	}
}

// emptyStreamDiagnostics renders what the provider actually sent on an empty
// stream. Without it the only visible trace of a silent gateway is a missing tool
// call: the stop reason tells "end_turn with zero tokens" (gateway returned an
// empty body) apart from "length" (output budget eaten elsewhere), and the usage
// shows whether the attempt was billed at all.
func emptyStreamDiagnostics(prefix string, buffered []llm.StreamEvent) string {
	var stop string
	var u llm.Usage
	kinds := make([]string, 0, len(buffered))
	for _, ev := range buffered {
		kinds = append(kinds, string(ev.Type))
		if ev.Type == llm.SEMessageDelta {
			if ev.StopReason != "" {
				stop = ev.StopReason
			}
			u.Add(ev.Usage)
		}
	}
	if stop == "" {
		stop = "<none>"
	}
	return prefix + " (stop_reason=" + stop +
		", in=" + strconv.Itoa(u.InputTokens) +
		" out=" + strconv.Itoa(u.OutputTokens) +
		" cache_read=" + strconv.Itoa(u.CacheReadTokens) +
		", events=[" + strings.Join(kinds, ",") + "])"
}
