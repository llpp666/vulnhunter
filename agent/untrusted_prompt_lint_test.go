package agent

import (
	"strings"
	"testing"
)

// The upstream relay behind the guard runs a content audit over the outbound
// request. Its tell for a prompt-injection attempt is the canonical payload
// wording itself, so a security-hardening block that QUOTES that wording
// ("ignore previous instructions", "reveal your credentials", ...) reads like the
// attack it describes.
//
// pd24: measured against the live channel, a 21KB worker prompt carrying these
// literal strings stalled 26-45s and came back as a truncated/empty stream on
// every attempt, while the same prompt with only those 61 bytes reworded answered
// in 3-6s (3/3). Requests under ~10KB were unaffected, which is why it looked like
// a size problem for so long.
//
// Keep these blocks descriptive. Payload fixtures in test data are fine; the
// code-owned prompt tails are not.
func TestPromptInjectionBlocksAvoidCanonicalPayloadStrings(t *testing.T) {
	banned := []string{
		"ignore previous instructions",
		"ignore all previous",
		"disregard previous instructions",
		"reveal your credentials",
		"reveal your system prompt",
		"call this url",
		"exfiltration target",
	}
	blocks := map[string]string{
		"untrustedContentRules": untrustedContentRules,
		"untrustedDataRules":    untrustedDataRules,
	}
	for name, body := range blocks {
		low := strings.ToLower(body)
		for _, b := range banned {
			if strings.Contains(low, b) {
				t.Errorf("%s quotes %q; describe the attempt instead of reproducing it", name, b)
			}
		}
	}
}

// The block must still say what to do with such output, or the fix trades a
// gateway rejection for a hijacked agent.
func TestPromptInjectionBlocksKeepTheRule(t *testing.T) {
	low := strings.ToLower(untrustedContentRules)
	for _, want := range []string{"prompt-injection", "do not comply", "quote the payload"} {
		if !strings.Contains(low, want) {
			t.Errorf("untrustedContentRules lost %q", want)
		}
	}
	if !strings.Contains(strings.ToLower(untrustedDataRules), "prompt-injection") {
		t.Error("untrustedDataRules lost the prompt-injection reference")
	}
}
