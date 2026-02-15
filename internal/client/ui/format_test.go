package ui

import (
	"strings"
	"testing"
)

func TestFormatLineDM(t *testing.T) {
	out := FormatLine("[dm -> Bob] hi", false)
	if !strings.HasPrefix(out, "→ ") {
		t.Fatalf("expected dm-out prefix, got %q", out)
	}
	out = FormatLine("[dm <- Bob] hi", false)
	if !strings.HasPrefix(out, "← ") {
		t.Fatalf("expected dm-in prefix, got %q", out)
	}
}

func TestFormatLineErrors(t *testing.T) {
	out := FormatLine("ERR nope", false)
	if !strings.HasPrefix(out, "✗ ") {
		t.Fatalf("expected error prefix, got %q", out)
	}
	out = FormatLine("cannot do", false)
	if !strings.HasPrefix(out, "! ") {
		t.Fatalf("expected warn prefix, got %q", out)
	}
}

func TestFormatLineSuccess(t *testing.T) {
	out := FormatLine("OK direct request sent", false)
	if !strings.HasPrefix(out, "✓ ") {
		t.Fatalf("expected success prefix, got %q", out)
	}
}
