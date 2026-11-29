package server

import "testing"

// PD3: only a round that changed nothing while nothing is in flight counts as a
// stall round; every other combination must reset the counter.
func TestPlannerRoundIdle(t *testing.T) {
	cases := []struct {
		name    string
		prevFP  string
		hadPrev bool
		fp      string
		active  bool
		want    bool
	}{
		{"unchanged, drained", "1,2", true, "1,2", false, true},
		{"first round (no baseline)", "", false, "1", false, false},
		{"goal proven (fingerprint moved)", "1,2", true, "1", false, false},
		{"intent dispatched", "1", true, "1", true, false},
		{"goal set empty both rounds", "", true, "", false, true},
	}
	for _, c := range cases {
		if got := plannerRoundIdle(c.prevFP, c.hadPrev, c.fp, c.active); got != c.want {
			t.Errorf("%s: plannerRoundIdle() = %v, want %v", c.name, got, c.want)
		}
	}
}

// The counter is per task, monotonic within a run, and cleared by stallReset.
func TestStallCounter(t *testing.T) {
	e := &Engine{}
	if n := e.stallTick("t1"); n != 1 {
		t.Fatalf("first tick = %d, want 1", n)
	}
	if n := e.stallTick("t1"); n != 2 {
		t.Fatalf("second tick = %d, want 2", n)
	}
	if n := e.stallTick("t2"); n != 1 {
		t.Fatalf("other task tick = %d, want 1", n)
	}
	e.stallReset("t1")
	if n := e.stallTick("t1"); n != 1 {
		t.Fatalf("tick after reset = %d, want 1", n)
	}
}
