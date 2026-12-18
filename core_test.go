package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestDifficultyGrowsWithCut(t *testing.T) {
	if !(difficulty(45) > difficulty(18) && difficulty(18) > difficulty(5)) {
		t.Fatal("difficulty must grow with cut angle")
	}
}
func TestExpectedFallsWithCut(t *testing.T) {
	if !(expectedPct(5) > expectedPct(45)) {
		t.Fatal("expected pot rate must fall")
	}
}
func TestDemoReport(t *testing.T) {
	r := analyze(demoInput())
	if r.BreakMax != 74 || r.Breaks30 != 5 || r.BreakCount != 8 {
		t.Fatalf("breaks: %+v", r)
	}
	if math.Abs(r.BreakAvg-37.5) > 0.01 {
		t.Fatalf("avg %v", r.BreakAvg)
	}
	if r.Focus != "long blues" {
		t.Fatalf("focus %s", r.Focus)
	}
	if math.Abs(r.OverallPct-68) > 0.01 {
		t.Fatalf("overall %v", r.OverallPct)
	}
}
func TestParseExample(t *testing.T) {
	data, err := os.ReadFile("exemplo/practice.json")
	if err != nil {
		t.Fatal(err)
	}
	in, err := parseInput(data)
	if err != nil || len(in.Drills) != 4 {
		t.Fatalf("%v %+v", err, in)
	}
}
func TestSortedBreaks(t *testing.T) {
	s := sortedBreaks(demoInput())
	if s[0] != 12 || s[len(s)-1] != 74 {
		t.Fatalf("%v", s)
	}
}
func TestTrilingualPageAndReadmes(t *testing.T) {
	for _, k := range []string{`"en":`, `"pt":`, `"es":`, "localStorage", "ara1772-lang"} {
		if !strings.Contains(paginaHTML, k) {
			t.Fatalf("page missing %s", k)
		}
	}
	for _, key := range []string{"subtitle", "hint", "note", "calculate", "result"} {
		if strings.Count(paginaHTML, `"`+key+`"`) < 3 {
			t.Fatalf("key %s not in 3 languages", key)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		if _, err := os.Stat(f); err != nil {
			t.Fatal(f)
		}
	}
	en, _ := os.ReadFile("README.md")
	if !strings.Contains(string(en), "README.pt-BR.md") || !strings.Contains(string(en), "README.es.md") {
		t.Fatal("README links")
	}
}
