package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Step is one self-written step in a person's own gradual plan.
// The person defines every field; this tool never invents steps.
type Step struct {
	Title           string `json:"title"`
	Difficulty      int    `json:"difficulty"` // perceived difficulty, 1..10
	Support         string `json:"support"`    // support available, may be empty
	WeeklyFrequency int    `json:"weekly_frequency"`
	Done            bool   `json:"done"`
	Note            string `json:"note"`
}

type OrderedStep struct {
	Position        int    `json:"position"`
	Title           string `json:"title"`
	Difficulty      int    `json:"difficulty"`
	Support         string `json:"support"`
	HasSupport      bool   `json:"has_support"`
	WeeklyFrequency int    `json:"weekly_frequency"`
	Done            bool   `json:"done"`
	Note            string `json:"note"`
	GapFromPrevious int    `json:"gap_from_previous"`
	BigJump         bool   `json:"big_jump"`
}

type Jump struct {
	FromTitle string `json:"from_title"`
	ToTitle   string `json:"to_title"`
	From      int    `json:"from_difficulty"`
	To        int    `json:"to_difficulty"`
	Gap       int    `json:"gap"`
}

type Summary struct {
	Agent              string        `json:"agent"`
	Date               string        `json:"date"`
	Count              int           `json:"count"`
	DoneCount          int           `json:"done_count"`
	RemainingCount     int           `json:"remaining_count"`
	ProgressPercent    float64       `json:"progress_percent"`
	NextStep           string        `json:"next_step"`
	NextDifficulty     int           `json:"next_difficulty"`
	NextHasSupport     bool          `json:"next_has_support"`
	WeeklySessions     int           `json:"weekly_sessions_total"`
	WeeklySessionsLeft int           `json:"weekly_sessions_remaining"`
	SupportCount       int           `json:"support_count"`
	SupportPercent     float64       `json:"support_percent"`
	BigJumps           []Jump        `json:"big_jumps"`
	Steps              []OrderedStep `json:"steps"`
}

// BigJumpThreshold: a gap of 3+ difficulty points between consecutive
// ordered steps is flagged so the person can consider, with professional
// guidance, whether an intermediate self-defined step would help.
const BigJumpThreshold = 3

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// Plan organizes a person's own steps from lightest to hardest and
// summarizes progress, the next step, weekly sessions and support coverage.
// It makes no clinical judgment and prescribes nothing.
func Plan(steps []Step) (Summary, error) {
	if len(steps) == 0 {
		return Summary{}, fmt.Errorf("no steps")
	}
	for _, s := range steps {
		if strings.TrimSpace(s.Title) == "" {
			return Summary{}, fmt.Errorf("step without title")
		}
		if s.Difficulty < 1 || s.Difficulty > 10 {
			return Summary{}, fmt.Errorf("difficulty of %q must be 1..10", s.Title)
		}
		if s.WeeklyFrequency < 0 || s.WeeklyFrequency > 14 {
			return Summary{}, fmt.Errorf("weekly_frequency of %q must be 0..14", s.Title)
		}
	}
	ordered := append([]Step(nil), steps...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].Difficulty < ordered[j].Difficulty })

	sum := Summary{Agent: "ara1124", Date: "2026-12-17", Count: len(ordered), BigJumps: []Jump{}}
	for i, s := range ordered {
		gap := 0
		if i > 0 {
			gap = s.Difficulty - ordered[i-1].Difficulty
		}
		big := gap >= BigJumpThreshold
		if big {
			sum.BigJumps = append(sum.BigJumps, Jump{
				FromTitle: ordered[i-1].Title, ToTitle: s.Title,
				From: ordered[i-1].Difficulty, To: s.Difficulty, Gap: gap,
			})
		}
		hasSupport := strings.TrimSpace(s.Support) != ""
		sum.Steps = append(sum.Steps, OrderedStep{
			Position: i + 1, Title: s.Title, Difficulty: s.Difficulty,
			Support: s.Support, HasSupport: hasSupport,
			WeeklyFrequency: s.WeeklyFrequency, Done: s.Done, Note: s.Note,
			GapFromPrevious: gap, BigJump: big,
		})
		sum.WeeklySessions += s.WeeklyFrequency
		if hasSupport {
			sum.SupportCount++
		}
		if s.Done {
			sum.DoneCount++
		} else {
			sum.RemainingCount++
			sum.WeeklySessionsLeft += s.WeeklyFrequency
			if sum.NextStep == "" {
				sum.NextStep = s.Title
				sum.NextDifficulty = s.Difficulty
				sum.NextHasSupport = hasSupport
			}
		}
	}
	sum.ProgressPercent = round1(float64(sum.DoneCount) / float64(sum.Count) * 100)
	sum.SupportPercent = round1(float64(sum.SupportCount) / float64(sum.Count) * 100)
	return sum, nil
}

// DemoSteps is a fixed, fictional example of steps a person wrote for
// themselves. It is illustrative data only, not a recommended plan.
func DemoSteps() []Step {
	return []Step{
		{"Ride one bus stop with a friend", 5, "Friend Ana", 2, false, "Weekday morning, quieter route"},
		{"Look at the bus route map at home", 2, "Sister by phone", 3, true, "Felt manageable"},
		{"Take a longer ride across town", 8, "", 1, false, "No support arranged yet"},
		{"Walk to the corner shop alone", 3, "Neighbour knows", 3, true, "Short trip"},
		{"Wait at the stop for five minutes", 4, "Friend Ana", 2, false, "Can leave anytime"},
	}
}
