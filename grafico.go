package main

import (
	"fmt"
	"strings"
)

// GraficoSVG renders the demo scores as a deterministic SVG bar chart.
func GraficoSVG() string {
	results, _ := Analyze(DemoTargets())
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 720 420">` + "\n")
	b.WriteString(`<rect width="720" height="420" fill="#070b12"/>` + "\n")
	b.WriteString(`<text x="36" y="48" fill="#e8eef7" font-family="sans-serif" font-size="24" font-weight="bold">Asteroid Mining Scenarios — demo score</text>` + "\n")
	for i, r := range results {
		y := 90 + i*76
		w := r.Score * 5.6
		fmt.Fprintf(&b, `<text x="36" y="%d" fill="#9fb2c8" font-family="sans-serif" font-size="15">%s</text>`+"\n", y, r.Name)
		fmt.Fprintf(&b, `<rect x="36" y="%d" width="%.1f" height="26" rx="8" fill="#34d399"/>`+"\n", y+10, w)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" fill="#ecfdf5" font-family="sans-serif" font-size="16" font-weight="bold">%.1f</text>`+"\n", 48+w, y+29, r.Score)
	}
	b.WriteString(`<text x="36" y="402" fill="#8fa4bd" font-family="sans-serif" font-size="13">Fictional targets · speculative economics · ARA 2080</text>` + "\n</svg>\n")
	return b.String()
}
