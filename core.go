package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

type Drill struct {
	Name     string  `json:"name"`
	Made     int     `json:"made"`
	Total    int     `json:"total"`
	CutAngle float64 `json:"cut_angle"`
}
type Input struct {
	Drills []Drill `json:"drills"`
	Breaks []int   `json:"breaks"`
}
type DrillReport struct {
	Name       string  `json:"name"`
	PotPct     float64 `json:"pot_pct"`
	Difficulty float64 `json:"difficulty"`
	Expected   float64 `json:"expected_pct"`
	Gap        float64 `json:"gap"`
}
type Report struct {
	Headline   string        `json:"headline"`
	Drills     []DrillReport `json:"drills"`
	OverallPct float64       `json:"overall_pot_pct"`
	Focus      string        `json:"focus_drill"`
	BreakAvg   float64       `json:"break_avg"`
	BreakMax   int           `json:"break_max"`
	Breaks30   int           `json:"breaks_30_plus"`
	BreakCount int           `json:"break_count"`
}

func demoInput() Input {
	return Input{
		Drills: []Drill{
			{"straight reds", 18, 20, 5}, {"long blues", 9, 20, 18},
			{"black off spot", 13, 20, 32}, {"cushion escapes", 11, 15, 45},
		},
		Breaks: []int{24, 38, 12, 74, 31, 47, 18, 56},
	}
}

// difficulty grows with the cut angle: thin cuts leave less pocket margin.
func difficulty(cutDeg float64) float64 {
	return math.Round(100*math.Sin(cutDeg*math.Pi/180)) / 100
}

// expected pot rate for a club player at this cut angle (practice heuristic).
func expectedPct(cutDeg float64) float64 {
	return math.Max(15, 95-1.15*cutDeg)
}

func analyze(in Input) Report {
	r := Report{Drills: []DrillReport{}}
	made, total := 0, 0
	worstGap := math.Inf(1)
	for _, d := range in.Drills {
		pct := 0.0
		if d.Total > 0 {
			pct = 100 * float64(d.Made) / float64(d.Total)
		}
		exp := expectedPct(d.CutAngle)
		dr := DrillReport{d.Name, math.Round(pct*10) / 10, difficulty(d.CutAngle),
			math.Round(exp*10) / 10, math.Round((pct-exp)*10) / 10}
		r.Drills = append(r.Drills, dr)
		made += d.Made
		total += d.Total
		if dr.Gap < worstGap {
			worstGap = dr.Gap
			r.Focus = d.Name
		}
	}
	if total > 0 {
		r.OverallPct = math.Round(1000*float64(made)/float64(total)) / 10
	}
	sum := 0
	for _, b := range in.Breaks {
		sum += b
		if b > r.BreakMax {
			r.BreakMax = b
		}
		if b >= 30 {
			r.Breaks30++
		}
	}
	r.BreakCount = len(in.Breaks)
	if len(in.Breaks) > 0 {
		r.BreakAvg = math.Round(10*float64(sum)/float64(len(in.Breaks))) / 10
	}
	r.Headline = fmt.Sprintf("Focus: %s · best break %d", r.Focus, r.BreakMax)
	return r
}

func parseInput(data []byte) (Input, error) {
	var in Input
	err := json.Unmarshal(data, &in)
	return in, err
}

func sortedBreaks(in Input) []int {
	out := append([]int{}, in.Breaks...)
	sort.Ints(out)
	return out
}

func reportText(r Report) string {
	s := ""
	for _, d := range r.Drills {
		s += fmt.Sprintf("%-18s pot %.1f%% | cut difficulty %.2f | expected %.1f%% | gap %+.1f\n",
			d.Name, d.PotPct, d.Difficulty, d.Expected, d.Gap)
	}
	s += fmt.Sprintf("overall pot %.1f%% | focus drill: %s\n", r.OverallPct, r.Focus)
	s += fmt.Sprintf("breaks %d | average %.1f | best %d | 30+ breaks %d\n",
		r.BreakCount, r.BreakAvg, r.BreakMax, r.Breaks30)
	return s
}
