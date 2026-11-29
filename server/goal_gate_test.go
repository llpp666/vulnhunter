package server

import (
	"strings"
	"testing"
)

func TestGoalGateCheck(t *testing.T) {
	good := map[string]string{
		"url target":         "Audit " + strings.Repeat("x ", 60) + " at https://example.com/app every module for injection issues and record one finding per issue with evidence.",
		"bare domain":        strings.Repeat("probe ", 25) + "the api at target.example.org for unauthenticated data exposure, one record proof, then stop.",
		"ipv4":               strings.Repeat("recon ", 25) + "10.0.0.5 and map every listening service before any test.",
		"localhost port":     strings.Repeat("verify ", 25) + "localhost:3000 health endpoints respond identically before and after config reload.",
		"path":               strings.Repeat("review ", 25) + "the module at /app/data/core for hardcoded secrets and report each hit.",
		"targetless opt-out": "[targetless] " + strings.Repeat("summarize ", 20) + "the attached material into a prioritized hypothesis list.",
	}
	good["targetless short but marked"] = "[targetless] analyze nothing"

	bad := map[string]string{
		"no target long": strings.Repeat("do a thorough security review of everything and report anything interesting that comes up during the exploration phase of this audit, thanks. ", 2),
		"too short":      "audit the site",
		"short and bare": "find bugs",
	}
	for name, g := range good {
		if name == "targetless short+:url" {
			continue
		}
		if err := goalGateCheck(g); err != nil {
			t.Errorf("%s: unexpected error: %v", name, err)
		}
	}
	for name, g := range bad {
		if err := goalGateCheck(g); err == nil {
			t.Errorf("%s: expected error, got none", name)
		}
	}
}

// PD2: a goal that names only its input material (a data file / reference doc)
// must not count as naming a target — otherwise the gate passes and seed creates
// a bogus site such as https://batch-1.jsonl.
func TestGoalGateFileTokenIsNotATarget(t *testing.T) {
	fileOnly := map[string]string{
		"bare data file":    strings.Repeat("judge ", 20) + "every line of batch-1.jsonl and record a verdict per sample.",
		"reference doc":     strings.Repeat("follow ", 20) + "the rules in references/grade-tree.md for each sample.",
		"windows abs path":  strings.Repeat("read ", 20) + "C:/data/judge/retest.jsonl before judging anything.",
		"windows backslash": strings.Repeat("read ", 20) + `C:\data\judge\retest.jsonl before judging anything.`,
		"script file":       strings.Repeat("apply ", 20) + "the checklist in scripts/validate_b1.py to each class.",
	}
	for name, g := range fileOnly {
		if err := goalGateCheck(g); err == nil {
			t.Errorf("%s: file name counted as a target; want the no-target error", name)
		}
	}
	// A real host next to a file name still passes.
	withHost := strings.Repeat("probe ", 20) + "api.example.org then dump the results to out.jsonl."
	if err := goalGateCheck(withHost); err != nil {
		t.Errorf("host + file name: unexpected error: %v", err)
	}
}

func TestGoalNamesHost(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"api.example.org", true},
		{"batch-1.jsonl", false},
		{"references/grade-tree.md", false},
		{`D:\lab\judge\retest.jsonl`, false},
		{"out.py and api.example.org", true},
		{"notes.txt", false},
	}
	for _, c := range cases {
		if got := goalNamesHost(c.in); got != c.want {
			t.Errorf("goalNamesHost(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

// PD2: seed's parseTarget must skip file names and still find a real host.
func TestParseTargetSkipsFileTokens(t *testing.T) {
	cases := []struct {
		in     string
		ok     bool
		scheme string
		host   string
	}{
		{"judge batch-1.jsonl and report", false, "", ""},
		{"read references/grade-tree.md first", false, "", ""},
		{`D:\vulnhunter\lab\judge\retest.jsonl`, false, "", ""},
		{"target api.example.org, output to out.jsonl", true, "https", "api.example.org"},
		{"scan 10.0.0.5:8080 then save notes.md", true, "http", "10.0.0.5"},
		{"https://app.example.com/login", true, "https", "app.example.com"},
	}
	for _, c := range cases {
		scheme, host, _, ok := parseTarget(c.in)
		if ok != c.ok {
			t.Errorf("parseTarget(%q) ok = %v, want %v", c.in, ok, c.ok)
			continue
		}
		if !ok {
			continue
		}
		if scheme != c.scheme || host != c.host {
			t.Errorf("parseTarget(%q) = %s %s, want %s %s", c.in, scheme, host, c.scheme, c.host)
		}
	}
}
