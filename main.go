package main

import (
	"encoding/json"
	"fmt"
	"os"
)

var cliText = map[string]map[string]string{
	"en": {"title": "ARA 1124 — Anxiety Plan (demo, 2026-12-17)", "done": "done", "todo": "to do", "jump": "big jump", "summary": "progress %.1f%% (%d/%d done) · next: %s (difficulty %d) · weekly sessions %d total / %d remaining · support on %.1f%% of steps · %d big jump(s)", "none": "(none — all steps done)", "limits": "Personal organization only: not a clinical exposure prescription, no diagnosis, not a substitute for a mental-health professional. Define facing/exposure steps with professional guidance; pause or adjust anytime. In crisis or risk of harm, seek professional help, a trusted person and local emergency services immediately (in Brazil, CVV 188, free, 24h)."},
	"pt": {"title": "ARA 1124 — Plano de Ansiedade (demo, 2026-12-17)", "done": "feito", "todo": "a fazer", "jump": "salto grande", "summary": "progresso %.1f%% (%d/%d feitos) · próximo: %s (dificuldade %d) · sessões semanais %d no total / %d restantes · apoio em %.1f%% dos passos · %d salto(s) grande(s)", "none": "(nenhum — todos os passos feitos)", "limits": "Só organização pessoal: não é prescrição clínica de exposição, não diagnostica, não substitui profissional de saúde mental. Defina passos de exposição/enfrentamento com orientação profissional; pause ou ajuste a qualquer momento. Em crise ou risco de se machucar/machucar outros, procure ajuda profissional, pessoa de confiança e serviço de emergência local imediatamente (no Brasil, CVV 188, gratuito, 24h)."},
	"es": {"title": "ARA 1124 — Plan de Ansiedad (demo, 2026-12-17)", "done": "hecho", "todo": "por hacer", "jump": "salto grande", "summary": "progreso %.1f%% (%d/%d hechos) · siguiente: %s (dificultad %d) · sesiones semanales %d en total / %d restantes · apoyo en %.1f%% de los pasos · %d salto(s) grande(s)", "none": "(ninguno — todos los pasos hechos)", "limits": "Solo organización personal: no es una prescripción clínica de exposición, no diagnostica, no sustituye a un profesional de salud mental. Define los pasos de exposición/afrontamiento con orientación profesional; pausa o ajusta en cualquier momento. En crisis o riesgo de dañarte/dañar a otros, busca ayuda profesional, una persona de confianza y el servicio de emergencia local de inmediato (en Brasil, CVV 188, gratuito, 24h)."},
}

func printSummary(s Summary, lang string) {
	t := cliText[lang]
	fmt.Println(t["title"])
	for _, st := range s.Steps {
		state := t["todo"]
		if st.Done {
			state = t["done"]
		}
		extra := ""
		if st.BigJump {
			extra = fmt.Sprintf("  ⚠ %s +%d", t["jump"], st.GapFromPrevious)
		}
		support := st.Support
		if support == "" {
			support = "—"
		}
		fmt.Printf("%d. [%2d/10] %-38s %-7s %dx/week · %s%s\n", st.Position, st.Difficulty, st.Title, state, st.WeeklyFrequency, support, extra)
	}
	next := s.NextStep
	if next == "" {
		next = t["none"]
	}
	fmt.Printf(t["summary"]+"\n", s.ProgressPercent, s.DoneCount, s.Count, next, s.NextDifficulty,
		s.WeeklySessions, s.WeeklySessionsLeft, s.SupportPercent, len(s.BigJumps))
	fmt.Println(t["limits"])
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es" || args[i+1] == "en") {
			return args[i+1]
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1124 1.0.0")
	case "demo":
		s, err := Plan(DemoSteps())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "plan", "plano":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1124 plan exemplo/plano.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req planRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Plan(req.Steps)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoSteps())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | plan <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
