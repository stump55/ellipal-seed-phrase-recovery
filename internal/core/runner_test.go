package core

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunnerScanClassifiesPhrases(t *testing.T) {
	runner := NewRunner()
	valid := "abandon ability able about above absent absorb abstract absurd abuse access accident"
	phrases := []string{
		valid,
		valid,
		"abandon ability able about above",
		"  " + strings.ToUpper(valid) + "  ",
	}

	sum := runner.Scan(phrases)
	if sum.Total != 4 {
		t.Fatalf("expected 4 candidates, got %d", sum.Total)
	}
	if sum.Valid != 1 {
		t.Fatalf("expected 1 valid phrase, got %d", sum.Valid)
	}
	if sum.Duplicate != 2 {
		t.Fatalf("expected 2 duplicates, got %d", sum.Duplicate)
	}
	if sum.Invalid != 1 {
		t.Fatalf("expected 1 invalid phrase, got %d", sum.Invalid)
	}

	var buf bytes.Buffer
	if err := runner.WriteReport(&buf, sum); err != nil {
		t.Fatalf("report failed: %v", err)
	}
	if !strings.Contains(buf.String(), "valid=1") {
		t.Fatalf("report missing summary: %s", buf.String())
	}
}

func TestParserRejectsBadWordCount(t *testing.T) {
	p := NewParser()
	if _, err := p.ParseLine("abandon ability able", 7); err == nil {
		t.Fatal("expected parse error for short phrase")
	} else if !strings.Contains(err.Error(), "line 7") {
		t.Fatalf("expected line number in error, got %v", err)
	}

	phrase := p.Normalize("Abandon, Ability; Able!")
	if phrase != "abandon ability able" {
		t.Fatalf("unexpected normalization: %q", phrase)
	}
	if err := ValidateFormat("abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon"); err == nil {
		t.Fatal("expected duplicate word rejection")
	}
}
