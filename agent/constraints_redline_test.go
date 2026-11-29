package agent

import (
	"strings"
	"testing"
)

// pd27: the always-on discipline red lines must be present even when a task
// has no declared constraints (ts == nil), and the four harm-avoidance rules
// must all be listed under the Red lines header.
func TestConstraintBlockDisciplineAlwaysOn(t *testing.T) {
	got := constraintBlock(nil)
	if got == "" {
		t.Fatal("constraintBlock(nil) returned empty: discipline red lines missing")
	}
	if !strings.Contains(got, "[Red lines (non-negotiable, always apply") {
		t.Fatalf("Red lines header missing:\n%s", got)
	}
	for _, rule := range []string{"最小伤害", "会话保活", "验到即停", "数据最小化"} {
		if !strings.Contains(got, rule) {
			t.Fatalf("discipline rule %q missing:\n%s", rule, got)
		}
	}
	// ts == nil means no task constraints: the task-specific section must not appear.
	if strings.Contains(got, "[Operation constraints") {
		t.Fatalf("task constraints section leaked for nil store:\n%s", got)
	}
	// Red lines come first, above any task-level block added later.
	idx := strings.Index(got, "[Red lines")
	if idx != 0 {
		t.Fatalf("Red lines must be the first segment, got prefix %q", got[:min(idx+20, len(got))])
	}
}
