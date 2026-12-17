package main

import (
	"fmt"
	"sort"
	"strings"
)

// ChartSVG renders health-score bars per shop (worst first), with the
// strained/watch/healthy thresholds. Deterministic byte-for-byte.
func ChartSVG(shops []Shop) string {
	sum, err := Diagnose(shops)
	if err != nil {
		return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 120"><rect width="880" height="120" fill="#1a0b0e"/></svg>` + "\n"
	}
	reports := append([]ShopReport(nil), sum.Reports...)
	sort.SliceStable(reports, func(i, j int) bool { return reports[i].Health < reports[j].Health })
	colors := map[string]string{"healthy": "#2dd4bf", "watch": "#ffb199", "strained": "#ff6b57", "critical": "#e11d48"}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 460" role="img" aria-label="Shop health score by shop">` + "\n")
	b.WriteString(`<rect width="880" height="460" fill="#1a0b0e"/><text x="40" y="46" font-family="monospace" font-size="24" font-weight="700" fill="#fff1ec">ARA 1296 — Shop health score (0-100)</text>` + "\n")
	// threshold lines: scale 0..100 -> x 250..790
	for _, th := range []struct {
		v float64
		l string
	}{{40, "strained 40"}, {55, "watch 55"}, {75, "healthy 75"}} {
		x := 250 + th.v/100*540
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="70" x2="%.1f" y2="410" stroke="#ff8a75" stroke-dasharray="5 5" opacity="0.55"/><text x="%.1f" y="434" font-family="monospace" font-size="13" fill="#ffb199">%s</text>`+"\n", x, x, x-38, th.l))
	}
	for i, r := range reports {
		y := 86 + i*64
		w := r.Health / 100 * 540
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="16" fill="#ffd9cf">%s</text>`, y+22, r.Name))
		b.WriteString(fmt.Sprintf(`<rect x="250" y="%d" width="%.1f" height="34" rx="9" fill="%s"/>`, y, w, colors[r.Status]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="16" font-weight="700" fill="#ffffff">%.1f · %s</text>`+"\n", 262+w, y+22, r.Health, r.WorstDimension))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
