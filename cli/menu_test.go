package main

import (
	"ampfix/internal/doctor"
	"bufio"
	"bytes"
	"strings"
	"testing"
)

func TestNavigation(t *testing.T) {
	for input, want := range map[string]string{"\r": "A", "\x1b[B\r": "1", "a\r": "A", "\x1b[A\r": "0", "s\r": "S", "p\r": "P", "r\r": "R", "q\r": "Q", "9\r": "9", "\x03": "0"} {
		var b bytes.Buffer
		u := ui{in: bufio.NewReader(strings.NewReader(input)), out: &b}
		if u.navigate(choices) != want {
			t.Fatal(want)
		}
	}
}
func TestPrivateReport(t *testing.T) {
	f := []doctor.Finding{{Code: "AP001", Level: "error", ID: "private", EN: "private"}, {Code: "private", Level: "warn"}, {Code: "PM002", Level: "private"}}
	for _, lang := range []string{"id", "en"} {
		out := reportData(f, lang)
		if strings.Contains(out, "private") || !strings.Contains(out, "AP001") {
			t.Fatal(out)
		}
	}
	if safeTarget(f) || !safeTarget([]doctor.Finding{{Code: "MySQL-OK", Level: "ok"}}) {
		t.Fatal("port owner check")
	}
}
