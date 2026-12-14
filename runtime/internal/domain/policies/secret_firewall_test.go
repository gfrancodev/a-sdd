package policies_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

func syntheticPatterns() []entities.SecretPattern {
	return []entities.SecretPattern{
		{ID: "cloud-key", Kind: "cloud-access-key", Expression: `\bAKIA[0-9A-Z]{16}\b`},
		{ID: "assigned", Kind: "assigned-secret", Expression: `(?i)\b(password|token)\s*[:=]\s*["']?[^\s"']{8,}`},
		{ID: "key-block", Kind: "private-key", Expression: `-----BEGIN [A-Z ]*PRIVATE KEY-----`},
	}
}

func cloudKey() string {
	return "AKIA" + strings.Repeat("Z", 16)
}

func TestSecretFirewallScan(t *testing.T) {
	firewall, invalid := policies.NewSecretFirewall(syntheticPatterns(), "")
	if len(invalid) != 0 {
		t.Fatalf("no pattern is invalid, got %v", invalid)
	}
	text := strings.Join([]string{
		"first line is clean",
		"key = " + cloudKey(),
		"password: correct-horse-battery",
		"-----BEGIN RSA PRIVATE KEY-----",
		"both " + cloudKey() + " token=abcdefgh12345678",
	}, "\n")
	findings := firewall.Scan(text)
	expected := []policies.SecretFinding{
		{Pattern: "cloud-key", Kind: "cloud-access-key", Line: 2},
		{Pattern: "assigned", Kind: "assigned-secret", Line: 3},
		{Pattern: "key-block", Kind: "private-key", Line: 4},
		{Pattern: "cloud-key", Kind: "cloud-access-key", Line: 5},
		{Pattern: "assigned", Kind: "assigned-secret", Line: 5},
	}
	if len(findings) != len(expected) {
		t.Fatalf("got %d findings, expected %d: %+v", len(findings), len(expected), findings)
	}
	for index, finding := range findings {
		if finding != expected[index] {
			t.Errorf("finding %d: got %+v, expected %+v", index, finding, expected[index])
		}
	}
}

func TestSecretFirewallScanCleanText(t *testing.T) {
	firewall, _ := policies.NewSecretFirewall(syntheticPatterns(), "")
	for _, text := range []string{"", "\n\n", "the password policy is documented", "AKIA is a prefix", "token: short", "BEGIN PUBLIC KEY"} {
		if findings := firewall.Scan(text); len(findings) != 0 {
			t.Errorf("%q must be clean, got %+v", text, findings)
		}
	}
}

func TestSecretFirewallRedact(t *testing.T) {
	firewall, _ := policies.NewSecretFirewall(syntheticPatterns(), "")
	redacted := firewall.Redact("export AWS=" + cloudKey() + "\npassword=correct-horse-battery\nplain")
	if strings.Contains(redacted, cloudKey()) || strings.Contains(redacted, "correct-horse-battery") {
		t.Fatalf("the secret survived the redaction: %q", redacted)
	}
	for _, marker := range []string{"[REDACTED:cloud-access-key]", "[REDACTED:assigned-secret]", "plain"} {
		if !strings.Contains(redacted, marker) {
			t.Errorf("expected %q in %q", marker, redacted)
		}
	}
	if len(firewall.Scan(redacted)) != 0 {
		t.Fatalf("a redacted text must scan clean, got %+v from %q", firewall.Scan(redacted), redacted)
	}
	if again := firewall.Redact(redacted); again != redacted {
		t.Fatalf("redaction is not idempotent: %q then %q", redacted, again)
	}
}

func TestSecretFirewallReplacement(t *testing.T) {
	custom, _ := policies.NewSecretFirewall(syntheticPatterns(), "<hidden {kind} {kind}>")
	if redacted := custom.Redact(cloudKey()); redacted != "<hidden cloud-access-key cloud-access-key>" {
		t.Fatalf("every kind token is replaced, got %q", redacted)
	}
	fixed, _ := policies.NewSecretFirewall(syntheticPatterns(), "***")
	if redacted := fixed.Redact("a " + cloudKey() + " b"); redacted != "a *** b" {
		t.Fatalf("a replacement without token is used as is, got %q", redacted)
	}
}

func TestSecretFirewallInvalidAndEmptyPatterns(t *testing.T) {
	patterns := append(syntheticPatterns(), entities.SecretPattern{ID: "broken", Kind: "broken", Expression: "(unclosed"}, entities.SecretPattern{ID: "broken-too", Kind: "broken", Expression: "[z-a]"})
	firewall, invalid := policies.NewSecretFirewall(patterns, "")
	if len(invalid) != 2 || invalid[0] != "broken" || invalid[1] != "broken-too" {
		t.Fatalf("the broken patterns are reported by identifier, got %v", invalid)
	}
	if len(firewall.Scan(cloudKey())) != 1 {
		t.Fatal("the valid patterns keep working beside a broken one")
	}
	empty, invalid := policies.NewSecretFirewall(nil, "")
	if len(invalid) != 0 || len(empty.Scan(cloudKey())) != 0 || empty.Redact(cloudKey()) != cloudKey() {
		t.Fatal("a firewall without patterns finds and changes nothing")
	}
}

// A secret that spans lines is found by the scan when the pattern starts on one line.
func TestSecretFirewallMultipleLines(t *testing.T) {
	firewall, _ := policies.NewSecretFirewall(syntheticPatterns(), "")
	block := "-----BEGIN OPENSSH PRIVATE KEY-----\nb3BlbnNzaC1rZXktdjEAAAAA\n-----END OPENSSH PRIVATE KEY-----"
	findings := firewall.Scan("header\r\n" + block)
	if len(findings) != 1 || findings[0].Line != 2 {
		t.Fatalf("expected the key block on line 2, got %+v", findings)
	}
}

// What the redaction hides the scan must report, also when the secret is assigned on the next line.
func TestSecretFirewallScanAgreesWithRedact(t *testing.T) {
	firewall, _ := policies.NewSecretFirewall(syntheticPatterns(), "")
	text := "first\npassword =\n  correct-horse-battery\nlast"
	if firewall.Redact(text) == text {
		t.Fatal("the redaction is expected to hide the value assigned on the next line")
	}
	findings := firewall.Scan(text)
	if len(findings) != 1 || findings[0].Line != 2 || findings[0].Pattern != "assigned" {
		t.Fatalf("the scan must report the assignment that starts on line 2, got %+v", findings)
	}
}

func FuzzSecretFirewall(f *testing.F) {
	f.Add("plain text", "")
	f.Add("key "+cloudKey()+" end", "[X:{kind}]")
	f.Add("password = \"hunter2hunter2\"\n-----BEGIN PRIVATE KEY-----", "")
	f.Add("\xff\xfe"+cloudKey(), "{kind}{kind}")
	f.Add("pAssword\n=00000000", "0")
	f.Fuzz(func(t *testing.T, text string, replacement string) {
		firewall, invalid := policies.NewSecretFirewall(syntheticPatterns(), replacement)
		if len(invalid) != 0 {
			t.Fatalf("the synthetic patterns are valid, got %v", invalid)
		}
		findings := firewall.Scan(text)
		lines := strings.Count(text, "\n") + 1
		for _, finding := range findings {
			if finding.Line < 1 || finding.Line > lines {
				t.Fatalf("finding on line %d of a text of %d lines", finding.Line, lines)
			}
		}
		redacted := firewall.Redact(text)
		if len(findings) == 0 && redacted != text {
			t.Fatalf("a text without findings was changed: %q became %q", text, redacted)
		}
		if utf8.ValidString(text) && utf8.ValidString(replacement) && !utf8.ValidString(redacted) {
			t.Fatalf("redaction broke the encoding of %q", text)
		}
	})
}
