package review

import (
	"strings"
	"testing"
)

func TestPerfectText(t *testing.T) {
	results := Review([]string{"We measured the sample at 300 K."}, "american")
	if len(results) != 1 || results[0] != "Looks like this text is perfect!" {
		t.Fatalf("unexpected results: %v", results)
	}
}

func TestBadPatternsAndPhrases(t *testing.T) {
	line := "It is known that this is very clear and novel ."
	results := Review([]string{line}, "american")
	joined := strings.Join(results, "\n")

	expected := []string{
		"very clear",
		"If the word \"novel\"",
		"It is known",
		"Avoid constructions with \"It is\"",
	}
	for _, want := range expected {
		if !strings.Contains(joined, want) {
			t.Errorf("expected result containing %q, got:\n%s", want, joined)
		}
	}
}

func TestAmericanAndBritishSpelling(t *testing.T) {
	american := Review([]string{"The colour of vapour."}, "american")
	if len(american) != 2 {
		t.Fatalf("expected two American spelling hits, got %v", american)
	}

	british := Review([]string{"The color of vapor."}, "british")
	if len(british) != 2 {
		t.Fatalf("expected two British spelling hits, got %v", british)
	}
}

func TestNumbersNextToUnits(t *testing.T) {
	results := Review([]string{"The value was 5K."}, "american")
	if len(results) == 0 || !strings.Contains(results[0], "Put a space between the digit 5") {
		t.Fatalf("expected unit spacing hit, got %v", results)
	}
}

func TestClichesAndRedundancy(t *testing.T) {
	results := Review([]string{"In a nutshell, this is a necessary requirement "}, "american")
	joined := strings.Join(results, "\n")
	if !strings.Contains(joined, "cliché") {
		t.Errorf("expected cliché hit, got:\n%s", joined)
	}
	if !strings.Contains(joined, "necessary requirement") {
		t.Errorf("expected redundancy hit, got:\n%s", joined)
	}
}

func TestLatexTitleLength(t *testing.T) {
	line := `\documentclass{article}`
	title := `\title{` + strings.Repeat("word ", 17) + `}`
	results := Review([]string{line, title}, "american")
	joined := strings.Join(results, "\n")
	if !strings.Contains(joined, "Your title has 17 words") {
		t.Errorf("expected title length hit, got:\n%s", joined)
	}
}
