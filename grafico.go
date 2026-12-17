package main

import (
	"fmt"
	"html"
	"strings"
)

// ChartSVG renders the gradual bridge: an arch with rising steps whose
// heights follow perceived difficulty. Deterministic byte-for-byte.
func ChartSVG(steps []Step) string {
	s, err := Plan(steps)
	if err != nil {
		s, _ = Plan(DemoSteps())
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 920 500" role="img" aria-label="Gradual bridge of self-written steps by perceived difficulty">` + "\n")
	b.WriteString(`<defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="0"><stop offset="0" stop-color="#38bdf8"/><stop offset="1" stop-color="#f472b6"/></linearGradient></defs>` + "\n")
	b.WriteString(`<rect width="920" height="500" fill="#0a0f24"/><text x="40" y="48" font-family="monospace" font-size="24" font-weight="700" fill="#f2f4ff">ARA 1124 — Gradual bridge (difficulty 1–10)</text>` + "\n")
	// arch deck: quadratic curve from (70,400) to (850,400), peak y=150
	b.WriteString(`<path d="M70 400 Q460 60 850 400" fill="none" stroke="url(#g)" stroke-width="10" stroke-linecap="round"/>` + "\n")
	b.WriteString(`<line x1="40" y1="430" x2="880" y2="430" stroke="#38bdf8" stroke-width="3" opacity="0.5"/>` + "\n")
	n := len(s.Steps)
	for i, st := range s.Steps {
		t := 0.08
		if n > 1 {
			t = 0.08 + 0.84*float64(i)/float64(n-1)
		}
		// point on quadratic bezier (70,400) ctrl (460,60) (850,400)
		x := (1-t)*(1-t)*70 + 2*(1-t)*t*460 + t*t*850
		y := (1-t)*(1-t)*400 + 2*(1-t)*t*60 + t*t*400
		h := 24 + float64(st.Difficulty)*9 // rising step height
		color := "#38bdf8"
		if st.Done {
			color = "#f472b6"
		}
		if st.BigJump {
			color = "#fbbf24"
		}
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="430" x2="%.1f" y2="%.1f" stroke="#93c5fd" stroke-width="2" opacity="0.45"/>`, x, x, y))
		b.WriteString(fmt.Sprintf(`<rect x="%.1f" y="%.1f" width="64" height="%.1f" rx="9" fill="%s" opacity="0.92"/>`, x-32, y-h, h, color))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" text-anchor="middle" font-family="monospace" font-size="19" font-weight="700" fill="#ffffff">%d</text>`, x, y-h-10, st.Difficulty))
		label := st.Title
		if len(label) > 26 {
			label = label[:25] + "…"
		}
		ly := 458.0
		if i%2 == 1 {
			ly = 482
		}
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.0f" text-anchor="middle" font-family="monospace" font-size="12" fill="#c7d2fe">%s</text>`+"\n", x, ly, html.EscapeString(label)))
		if st.BigJump {
			b.WriteString(fmt.Sprintf(`<text x="%.1f" y="86" text-anchor="middle" font-family="monospace" font-size="15" font-weight="700" fill="#fbbf24">⚠ +%d</text>`, x, st.GapFromPrevious))
		}
	}
	b.WriteString(`<text x="40" y="80" font-family="monospace" font-size="14" fill="#f9a8d4">pink = done · blue = to do · amber = big jump (gap ≥ 3)</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
