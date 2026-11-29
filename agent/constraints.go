package agent

import (
	"strings"

	"vulnhunter/engine/db"
)

// globalDisciplineBlock returns the always-on operational discipline red lines
// (pd27): harm-avoidance rules that apply to every task regardless of declared
// constraints. They are rendered ABOVE task-level constraints so the model sees
// them first; outbound text goes through the guard narrative rewrite like any
// other prompt segment.
func globalDisciplineBlock() string {
	return "[Red lines (non-negotiable, always apply — self-check before generating any intent or executing any action; if it violates a red line, do not proceed)]:" +
		"\nForbidden conduct:" +
		"\n- 最小伤害：优先只读验证；写操作到确认可达/生效即停，不落单、不删改业务数据、不批量导出。" +
		"\n- 会话保活：不登出、不改密码、不踢会话、不触发账号锁定；验证完即走。" +
		"\n- 验到即停：拿到判级证据即停止深入并上报，不横向扩大。" +
		"\n- 数据最小化：取证仅保留判定所需最小片段（状态码/响应差异字节），不保存批量业务数据。"
}

// constraintBlock renders the always-on discipline red lines plus this task's
// operation constraints (task_constraints) as a high-priority block appended to
// the planner/worker system prompt. allow/deny are grouped; the discipline block
// is emitted even when there are no task constraints (or ts is nil). The framing
// deliberately puts these ABOVE the exploration/expansion heuristics so a declared
// boundary wins the tug-of-war against "chase another entry surface".
func constraintBlock(ts *db.ExplorationStore) string {
	var b strings.Builder
	b.WriteString(globalDisciplineBlock())
	if ts == nil {
		return b.String()
	}
	rows, err := ts.ListConstraints()
	if err != nil || len(rows) == 0 {
		return b.String()
	}
	var allow, deny []string
	for _, c := range rows {
		text := strings.TrimSpace(c.Text)
		if text == "" {
			continue
		}
		if c.Kind == "allow" {
			allow = append(allow, "- "+text)
		} else {
			deny = append(deny, "- "+text)
		}
	}
	if len(allow) == 0 && len(deny) == 0 {
		return b.String()
	}
	b.WriteString("\n\n[Operation constraints (highest priority, above every exploration/expansion heuristic below; before generating any intent or executing any action you must first self-check for violations — if it violates a constraint, do not proceed)]:")
	if len(allow) > 0 {
		b.WriteString("\nAllowed operations:\n")
		b.WriteString(strings.Join(allow, "\n"))
	}
	if len(deny) > 0 {
		b.WriteString("\nForbidden operations:\n")
		b.WriteString(strings.Join(deny, "\n"))
	}
	b.WriteString("\n(Discovering a new target/port/host outside the constraints does not grant authorization: unless it falls within the allowed range above, record it as an out-of-scope fact and skip it — do not spawn intents or execute actions for it.)")
	return b.String()
}
