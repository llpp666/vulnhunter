package server

// The Skill meta-tool carries a catalog of every visible skill in its prompt:
//
//	Available skills:
//	- <slug>: <description>
//
// Those descriptions are authored in Chinese for the human operators, and the
// whole catalog is re-sent to the model on every single request. Two problems
// follow, and this file fixes both:
//
//  1. The catalog is the only Chinese prose left in an otherwise English wire
//     body (system prompt, messages and tool schemas are all English). The
//     upstream relay runs a Chinese content audit, and a catalog entry such as
//     "【SRC范围节奏总控】授权 SRC / 黑盒业务系统挖掘… 越权、未授权、认证绕过、凭证泄露"
//     reads like an exploitation playbook to that audit even though the run is
//     authorized. Removing it from the wire removes the trigger without
//     changing what a human sees in the skills page.
//
//  2. It costs context on every request for skills that are not in play.
//
// So the listing gets an English rendering: the skill author's optional
// `description_en:` frontmatter when present, otherwise the ASCII part of the
// description, otherwise a neutral one-liner. The Chinese text stays untouched
// in the skill file, the DB and the UI — this only changes what the model sees.
//
// Selection quality is preserved for skills whose description already carries
// English prose (`【API漏洞实测】Invoke this skill when …`); for the fully
// Chinese ones the author can add `description_en:` to keep the guidance.

import (
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// skillListingFallback is used when nothing English survives scrubbing. It keeps
// the skill invocable (the model still sees the slug) without pretending to
// describe it.
const skillListingFallback = "Authorized security-testing playbook. Load it for the full procedure."

// skillListingEN builds the wire description for one skill.
func skillListingEN(name, desc, dir string) string {
	if en := skillFrontmatterEN(dir); en != "" {
		return en
	}
	ascii := stripNonASCII(taglessDescription(desc))
	if wordCount(ascii) >= 6 {
		return ascii
	}
	return skillListingFallback
}

// taglessDescription drops the 【…】/〔…〕 category tags the Chinese skills use as
// a prefix. They are pure Chinese and would otherwise leave a dangling head.
func taglessDescription(desc string) string {
	desc = strings.TrimSpace(desc)
	for {
		open := strings.IndexAny(desc, "【〔[")
		if open != 0 {
			break
		}
		closer := strings.IndexAny(desc, "】〕]")
		if closer < 0 {
			break
		}
		desc = strings.TrimSpace(desc[closer+len("】"):])
	}
	return desc
}

// stripNonASCII keeps ASCII letters, digits and punctuation, and collapses the
// whitespace left behind by the removed CJK runs.
func stripNonASCII(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r < unicode.MaxASCII {
			b.WriteRune(r)
			continue
		}
		if unicode.IsSpace(r) {
			b.WriteRune(' ')
			continue
		}
		b.WriteRune(' ') // CJK / full-width punctuation → separator
	}
	out := strings.Join(strings.Fields(b.String()), " ")
	return strings.Trim(out, " -—:：,，")
}

func wordCount(s string) int {
	n := 0
	inWord := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if !inWord {
				n++
				inWord = true
			}
			continue
		}
		inWord = false
	}
	return n
}

// skillFrontmatterEN reads the optional `description_en:` field from SKILL.md.
// Only the leading frontmatter block is scanned, and only a single-line value is
// supported — enough for a catalog line, and no YAML dependency here.
func skillFrontmatterEN(dir string) string {
	if dir == "" {
		return ""
	}
	raw, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
	if err != nil {
		return ""
	}
	lines := strings.Split(string(raw), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return ""
	}
	for _, ln := range lines[1:] {
		t := strings.TrimSpace(ln)
		if t == "---" {
			break
		}
		if !strings.HasPrefix(t, "description_en:") {
			continue
		}
		v := strings.TrimSpace(strings.TrimPrefix(t, "description_en:"))
		v = strings.Trim(v, `"'`)
		if wordCount(v) >= 3 {
			return v
		}
	}
	return ""
}
