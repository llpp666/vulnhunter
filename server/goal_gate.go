package server

import (
	"errors"
	"regexp"
	"strings"
)

// Ambiguity gate (ouroboros take, #99): a task goal must name a concrete target
// and be long enough to carry a testable objective before any token is spent.
// The live failure this guards against: a benchmark task whose goal named no
// target URL passed creation silently and the planner sent every worker to an
// unrelated asset. A goal that is deliberately target-less (pure analysis over
// provided material) can opt out with the literal marker [targetless].
var (
	goalMinLen = 80

	goalTargetlessRE = regexp.MustCompile(`\[targetless\]`)
	goalURLRE        = regexp.MustCompile(`(?i)\bhttps?://\S+`)
	goalDomainRE     = regexp.MustCompile(`(?i)\b[a-z0-9][a-z0-9-]{1,61}\.[a-z]{2,}(:[0-9]+)?(/\S*)?\b`)
	goalIPv4RE       = regexp.MustCompile(`\b\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}(:\d+)?\b`)
	goalLocalhostRE  = regexp.MustCompile(`(?i)\blocalhost:[0-9]+\b`)
	goalPathRE       = regexp.MustCompile(`(?i)(^|\s)/[a-z0-9_-]+(/[a-z0-9_.-]+)+`)
)

// fileTokenLabels are label spellings that mark a domain-shaped token as a local
// file name rather than a host: "batch-1.jsonl", "grade-tree.md", "run.py". PD2:
// a goal that names its input material (a data file, a reference doc) must not be
// read as naming a target site (https://batch-1.jsonl) by the gate or by seed's
// parseTarget. Deliberately extension spellings only — a few collide with real
// TLDs (md, sh, zip), where the cost of skipping one exotic target is far lower
// than silently dispatching workers at a fabricated file://-style site.
var fileTokenLabels = map[string]bool{
	"json": true, "jsonl": true, "jsonc": true, "md": true, "markdown": true, "rst": true, "txt": true,
	"py": true, "rb": true, "pl": true, "lua": true, "sh": true, "bash": true, "ps1": true, "bat": true,
	"js": true, "mjs": true, "cjs": true, "ts": true, "tsx": true, "jsx": true, "go": true, "java": true,
	"php": true, "asp": true, "aspx": true, "jsp": true, "html": true, "htm": true, "css": true, "scss": true,
	"csv": true, "tsv": true, "log": true, "yaml": true, "yml": true, "toml": true, "ini": true, "conf": true,
	"cfg": true, "env": true, "xml": true, "sql": true, "db": true, "sqlite": true, "sqlite3": true,
	"bak": true, "tmp": true, "swp": true, "old": true, "orig": true, "dat": true, "bin": true, "iso": true,
	"doc": true, "docx": true, "xls": true, "xlsx": true, "ppt": true, "pptx": true, "pdf": true,
	"png": true, "jpg": true, "jpeg": true, "gif": true, "svg": true, "ico": true, "webp": true,
	"mp4": true, "mp3": true, "wav": true, "avi": true, "mkv": true, "mov": true,
	"zip": true, "tar": true, "gz": true, "bz2": true, "xz": true, "7z": true, "rar": true,
	"war": true, "jar": true, "exe": true, "dll": true, "so": true, "deb": true, "rpm": true,
	"pem": true, "key": true, "crt": true, "cer": true, "p12": true, "pfx": true, "onnx": true, "pt": true,
}

// domainMatchIsFileToken reports whether a domain-regex match in text at
// [lo,hi) is really a local file name/path component rather than a host. Two
// signals, either is conclusive: the match is preceded by a path separator
// (references/grade-tree.md, D:/x/batch-1.jsonl — a host never is), or the
// token's final dotted label is a known file extension (batch-1.jsonl).
// A trailing separator is NOT one: example.com/path is a host with a path.
func domainMatchIsFileToken(text string, lo, hi int) bool {
	if lo > 0 && (text[lo-1] == '/' || text[lo-1] == '\\') {
		return true
	}
	tok := text[lo:hi]
	if i := strings.IndexByte(tok, '/'); i >= 0 { // drop any captured path tail
		tok = tok[:i]
	}
	if i := strings.LastIndex(tok, ":"); i >= 0 { // drop a trailing :port
		tok = tok[:i]
	}
	if i := strings.LastIndex(tok, "."); i >= 0 {
		return fileTokenLabels[strings.ToLower(tok[i+1:])]
	}
	return false
}

// goalNamesHost reports whether the text contains a domain-shaped token that is
// a real host — not a file name/path component (PD2).
func goalNamesHost(g string) bool {
	for _, m := range goalDomainRE.FindAllStringIndex(g, -1) {
		if !domainMatchIsFileToken(g, m[0], m[1]) {
			return true
		}
	}
	return false
}

// goalGateCheck returns a descriptive error when the goal is too ambiguous to
// dispatch workers against. Order: explicit opt-out, length floor, target
// presence (URL, domain, IPv4, localhost:port, or absolute path).
func goalGateCheck(goal string) error {
	g := strings.TrimSpace(goal)
	if goalTargetlessRE.MatchString(g) {
		return nil
	}
	if len(g) < goalMinLen {
		return errors.New("goal is too short to carry a testable objective (min 80 chars): name the target and what counts as success; add the literal marker [targetless] only for genuinely target-less analysis tasks")
	}
	if goalURLRE.MatchString(g) || goalNamesHost(g) ||
		goalIPv4RE.MatchString(g) || goalLocalhostRE.MatchString(g) || goalPathRE.MatchString(g) {
		return nil
	}
	return errors.New("goal names no target: include the URL/host/IP/path under test (or the literal marker [targetless] for target-less analysis tasks) so workers cannot be dispatched against an unrelated asset")
}
