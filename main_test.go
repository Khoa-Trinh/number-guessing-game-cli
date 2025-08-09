package main

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

// helper to simulate stdin and capture stdout
func runWithInput(t *testing.T, input string, fn func()) string {
	t.Helper()
	oldIn := os.Stdin
	oldOut := os.Stdout
	rIn, wIn, _ := os.Pipe()
	rOut, wOut, _ := os.Pipe()
	os.Stdin = rIn
	os.Stdout = wOut
	_, _ = wIn.WriteString(input)
	_ = wIn.Close()
	fn()
	_ = wOut.Close()
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, rOut)
	os.Stdin = oldIn
	os.Stdout = oldOut
	return buf.String()
}

func TestSelectDifficulty(t *testing.T) {
	out := runWithInput(t, "2\n", func() {
		d := selectDifficulty(bufio.NewReader(os.Stdin))
		if d.Name != "Medium" || d.Chances != 5 {
			t.Errorf("Expected Medium(5), got %v(%d)", d.Name, d.Chances)
		}
	})
	if !strings.Contains(out, "Medium") {
		t.Errorf("Output should mention Medium, got: %s", out)
	}
}

func TestHintFunction(t *testing.T) {
	secret := 50
	// Case 0: range hint
	h0 := hint(secret, 0)
	if !strings.Contains(h0, "between") {
		t.Errorf("Expected range hint, got: %s", h0)
	}
	// Case 1: even/odd
	h1 := hint(secret, 1)
	if !strings.Contains(h1, "even") {
		t.Errorf("Expected even hint, got: %s", h1)
	}
	// Case 2: divisibility or no small divisors
	h2 := hint(secret, 2)
	if !(strings.Contains(h2, "divisible") || strings.Contains(h2, "no small")) {
		t.Errorf("Expected divisibility hint, got: %s", h2)
	}
}

func TestHighScorePersistence(t *testing.T) {
	hs := &HighScore{Scores: map[string]int{"Easy": 3}}
	hs.save()
	loaded := loadHighScores()
	if loaded.Scores["Easy"] != 3 {
		t.Errorf("Expected saved high score 3, got: %d", loaded.Scores["Easy"])
	}
}
