package server

import (
	"io"
	"strings"
	"testing"
	"unicode/utf8"
)

// A log line whose bytes are not valid UTF-8 must still land in the sink. Before
// pd25 the raw bytes went straight into server_logs, postgres answered
// SQLSTATE 22021 (invalid byte sequence for encoding "UTF8": 0xe8 0xae 0xe2) and
// the row — i.e. the evidence — was dropped. Seen live on 2026-11-24 during a
// smoke run: two [logsink] db write errors per task.
func TestLogSinkRepairsInvalidUTF8(t *testing.T) {
	s := &logSinkT{cap: 8, subs: map[chan LogLine]struct{}{}, out: io.Discard}

	// Truncated 3-byte rune followed by the start of another one, exactly the
	// shape postgres rejected, plus a GBK byte for good measure.
	raw := []byte("2026/11/24 16:29:00 [worker] evidence tail \xe8\xae\xe2\xd6\n")
	if utf8.Valid(raw) {
		t.Fatal("fixture must be invalid UTF-8")
	}
	if _, err := s.Write(raw); err != nil {
		t.Fatalf("Write: %v", err)
	}

	lines, _ := s.recent(0, 8)
	if len(lines) != 1 {
		t.Fatalf("got %d lines, want 1", len(lines))
	}
	if !utf8.ValidString(lines[0].Text) {
		t.Fatalf("stored text is still invalid UTF-8: %q", lines[0].Text)
	}
	if !strings.Contains(lines[0].Text, "evidence tail") {
		t.Fatalf("readable prefix was lost: %q", lines[0].Text)
	}
	if lines[0].Tag != "worker" {
		t.Fatalf("tag = %q, want worker", lines[0].Tag)
	}
}

// Valid input must pass through byte-identically: the repair is not a license to
// reformat logs.
func TestLogSinkKeepsValidUTF8(t *testing.T) {
	s := &logSinkT{cap: 8, subs: map[chan LogLine]struct{}{}, out: io.Discard}
	const msg = "2026/11/24 16:29:00 [planner] 缺陷排查 done (facts=1)"
	if _, err := s.Write([]byte(msg + "\n")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	lines, _ := s.recent(0, 8)
	if len(lines) != 1 {
		t.Fatalf("got %d lines, want 1", len(lines))
	}
	if lines[0].Text != "[planner] 缺陷排查 done (facts=1)" {
		t.Fatalf("text = %q", lines[0].Text)
	}
}
