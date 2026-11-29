package intercept

import "testing"

// TestMatchAnyPrefix covers the wildcard form used for MCP tools: names are
// generated per discovered server, so the operator enables "mcp__browser__*"
// instead of listing 25 names that change whenever the server is upgraded.
func TestMatchAnyPrefix(t *testing.T) {
	prefixes := []string{"mcp__browser__", "mcp__fofa__"}
	cases := []struct {
		name string
		want bool
	}{
		{"mcp__browser__browser_click", true},
		{"mcp__browser__browser_run_code_unsafe", true},
		{"mcp__fofa__get_alerts", true},
		{"mcp__rea__open_binary", false},
		{"Bash", false},
		{"mcp__browser", false}, // prefix needs the trailing separator
	}
	for _, c := range cases {
		if got := matchAnyPrefix(prefixes, c.name); got != c.want {
			t.Errorf("matchAnyPrefix(%q) = %v, want %v", c.name, got, c.want)
		}
	}
	if matchAnyPrefix(nil, "mcp__browser__x") {
		t.Error("nil prefixes must not match")
	}
	if matchAnyPrefix([]string{""}, "anything") {
		t.Error("empty prefix must not match everything")
	}
}

// TestIsToolEnabledWildcard exercises the cached fast path: no DB is involved
// once the sets are populated, so this runs without a database.
func TestIsToolEnabledWildcard(t *testing.T) {
	i := &Interceptor{
		enabledTools:    map[string]bool{"Bash": true},
		enabledPrefixes: []string{"mcp__browser__"},
	}
	if !i.IsToolEnabled("Bash") {
		t.Error("exact name should be enabled")
	}
	if !i.IsToolEnabled("mcp__browser__browser_navigate") {
		t.Error("wildcard prefix should be enabled")
	}
	if i.IsToolEnabled("mcp__rea__open_binary") {
		t.Error("unlisted MCP server should stay out of the rule path")
	}
	if i.IsToolEnabled("Write") {
		t.Error("never-listed tool should be disabled")
	}
}
