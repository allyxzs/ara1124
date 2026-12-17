package main

import (
	"os"
	"strings"
	"testing"
)

func TestPlanDemoOrderingAndJumps(t *testing.T) {
	s, err := Plan(DemoSteps())
	if err != nil {
		t.Fatal(err)
	}
	want := []int{2, 3, 4, 5, 8}
	for i, w := range want {
		if s.Steps[i].Difficulty != w {
			t.Fatalf("position %d difficulty %d, want %d", i, s.Steps[i].Difficulty, w)
		}
	}
	if len(s.BigJumps) != 1 || s.BigJumps[0].Gap != 3 || s.BigJumps[0].To != 8 {
		t.Fatalf("big jumps: %+v", s.BigJumps)
	}
	if !s.Steps[4].BigJump || s.Steps[3].BigJump {
		t.Fatal("big jump flag on wrong step")
	}
}

func TestPlanProgressNextSessionsSupport(t *testing.T) {
	s, _ := Plan(DemoSteps())
	if s.DoneCount != 2 || s.RemainingCount != 3 || s.ProgressPercent != 40 {
		t.Fatalf("progress: %+v", s)
	}
	if s.NextStep != "Wait at the stop for five minutes" || s.NextDifficulty != 4 || !s.NextHasSupport {
		t.Fatalf("next: %q %d %v", s.NextStep, s.NextDifficulty, s.NextHasSupport)
	}
	if s.WeeklySessions != 11 || s.WeeklySessionsLeft != 5 {
		t.Fatalf("sessions total/left %d/%d", s.WeeklySessions, s.WeeklySessionsLeft)
	}
	if s.SupportCount != 4 || s.SupportPercent != 80 {
		t.Fatalf("support %d %.1f", s.SupportCount, s.SupportPercent)
	}
}

func TestPlanAllDoneAndEqualDifficultyStable(t *testing.T) {
	s, err := Plan([]Step{
		{Title: "b", Difficulty: 3, Done: true},
		{Title: "a", Difficulty: 3, Done: true},
	})
	if err != nil || s.NextStep != "" || s.ProgressPercent != 100 {
		t.Fatalf("%+v %v", s, err)
	}
	if s.Steps[0].Title != "b" {
		t.Fatal("stable order for equal difficulty broken")
	}
}

func TestPlanErrors(t *testing.T) {
	for _, steps := range [][]Step{
		nil,
		{{Title: " ", Difficulty: 3}},
		{{Title: "x", Difficulty: 0}},
		{{Title: "x", Difficulty: 11}},
		{{Title: "x", Difficulty: 3, WeeklyFrequency: -1}},
		{{Title: "x", Difficulty: 3, WeeklyFrequency: 15}},
	} {
		if _, err := Plan(steps); err == nil {
			t.Errorf("expected error for %+v", steps)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoSteps()), ChartSVG(DemoSteps())
	if a != b || !strings.Contains(a, "Gradual bridge") || !strings.Contains(a, "⚠ +3") {
		t.Fatal("chart not deterministic or missing bridge/jump")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1124-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "CVV 188"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	// same key set in the three dictionaries: each key appears 3 times as "key:\""
	keys := []string{"title", "subtitle", "bridge", "bridgenote", "progress", "nextstep", "sessions", "support", "jumps", "steps", "done", "todo", "bigjump", "nosupport", "perweek", "try", "tryhint", "organize", "limits", "crisis", "pause", "ok", "err", "alldone"}
	// count only inside the I18N dictionary literal (example JSON also has title/support)
	dict := pageHTML[strings.Index(pageHTML, "const I18N="):]
	dict = dict[:strings.Index(dict, "\nlet lang=")]
	for _, key := range keys {
		if n := strings.Count(dict, "{"+key+":\"") + strings.Count(dict, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
	// strong mental-health limits present in all three languages
	for _, needle := range []string{"NOT a clinical exposure prescription", "NÃO é prescrição clínica de exposição", "NO es una prescripción clínica de exposición", "does NOT diagnose", "NÃO diagnostica", "NO diagnostica"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing limit text %q", needle)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "CVV 188", "11240"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
