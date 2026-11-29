package server

import (
	"os"
	"path/filepath"
	"testing"
)

// The Skill catalog is re-sent on every request, so it must not carry the Chinese
// descriptions the operators read in the UI: the upstream's Chinese content audit
// treats a catalog entry like "【SRC范围节奏总控】… 越权、认证绕过、凭证泄露" as an
// exploitation playbook and drops the whole request.
func TestSkillListingENStripsChinese(t *testing.T) {
	desc := "【API漏洞实测】Invoke this skill when the task is authorized offensive testing of a REST API."
	got := skillListingEN("api-security", desc, "")
	if ContainsCJK(got) {
		t.Fatalf("listing still carries CJK: %q", got)
	}
	if want := "Invoke this skill when the task is authorized offensive testing of a REST API."; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSkillListingENFallsBackWhenNothingEnglishSurvives(t *testing.T) {
	got := skillListingEN("src-probe-matrix", "【分类差分探针矩阵】国产 SRC 与 Web/API 授权测试的探测矩阵。", "")
	if ContainsCJK(got) {
		t.Fatalf("fallback must be ASCII: %q", got)
	}
	if got != skillListingFallback {
		t.Fatalf("got %q, want the fallback line", got)
	}
}

func TestSkillListingENPrefersFrontmatterOverride(t *testing.T) {
	dir := t.TempDir()
	body := "---\nname: src-hunt-playbook\ndescription: \"【范围节奏总控】中文说明\"\n" +
		"description_en: \"Scope and pacing playbook for SRC hunting: close one seed loop first.\"\n---\n\n# body\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	got := skillListingEN("src-hunt-playbook", "【范围节奏总控】中文说明", dir)
	if got != "Scope and pacing playbook for SRC hunting: close one seed loop first." {
		t.Fatalf("got %q", got)
	}
}

func TestSkillListingENStripsBracketPrefixOnly(t *testing.T) {
	// A leading tag then English prose: keep the prose, drop the tag.
	got := skillListingEN("scopesentry", "【范围准入闸门】Manage the security scanning platform through the ScopeSentry MCP.", "")
	if got != "Manage the security scanning platform through the ScopeSentry MCP." {
		t.Fatalf("got %q", got)
	}
}

func TestStripNonASCIIKeepsStructure(t *testing.T) {
	got := stripNonASCII("SRC 打穿短表: 274 条真实假点")
	if got != "SRC : 274" {
		t.Fatalf("got %q", got)
	}
}

// ContainsCJK is a test helper (kept here so the production file has no test-only
// dependency on unicode ranges).
func ContainsCJK(s string) bool {
	for _, r := range s {
		if r >= 0x4E00 && r <= 0x9FFF {
			return true
		}
	}
	return false
}
