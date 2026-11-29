package server

import (
	"testing"
	"time"
)

// PD21: a planning round that dies on a model error must be re-queued with an
// escalating, bounded backoff. The heartbeat floor is 600s, so without this the
// task parked in status=running until its deadline even though the evidence it
// needed was already on the graph.
func TestPlannerErrorBackoffEscalates(t *testing.T) {
	prev := plannerErrorBackoff(1)
	if prev <= 0 {
		t.Fatalf("first backoff must be positive, got %v", prev)
	}
	if prev >= time.Duration(plannerHeartbeatFloorForTest())*time.Second {
		t.Fatalf("first backoff %v must be shorter than the heartbeat floor, otherwise the retry is pointless", prev)
	}
	for n := 2; n <= plannerErrorRetryLimit; n++ {
		cur := plannerErrorBackoff(n)
		if cur < prev {
			t.Fatalf("backoff must not shrink: n=%d got %v, previous %v", n, cur, prev)
		}
		prev = cur
	}
	if got := plannerErrorBackoff(99); got != plannerErrorBackoff(plannerErrorRetryLimit) {
		t.Fatalf("backoff past the limit must stay at the last step, got %v", got)
	}
}

func TestPlannerErrorCounter(t *testing.T) {
	e := &Engine{}
	if n := e.planErrTick("t1"); n != 1 {
		t.Fatalf("first tick = %d, want 1", n)
	}
	if n := e.planErrTick("t1"); n != 2 {
		t.Fatalf("second tick = %d, want 2", n)
	}
	// A completed round clears it, so a later hiccup starts from 15s again.
	e.planErrReset("t1")
	if n := e.planErrTick("t1"); n != 1 {
		t.Fatalf("tick after reset = %d, want 1", n)
	}
	// Counters are per task.
	if n := e.planErrTick("t2"); n != 1 {
		t.Fatalf("independent task tick = %d, want 1", n)
	}
}

// plannerHeartbeatFloorForTest mirrors the floor documented on plannerHeartbeatInterval.
func plannerHeartbeatFloorForTest() int64 { return 600 }
