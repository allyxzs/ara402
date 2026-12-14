package main

import (
	"fmt"
	"sort"
	"strings"
)

// generateGrafico renders a deterministic SVG bar chart from a report:
// dependencies per ecosystem and findings per category. No timestamps,
// so the committed assets/grafico.svg can be checked byte for byte.
func generateGrafico(rep Report) string {
	type bar struct {
		label string
		value int
		color string
	}
	kinds := make([]string, 0, len(rep.ByKind))
	for k := range rep.ByKind {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	kindColors := map[string]string{
		"npm": "#b5533c", "pip": "#4a7a5b", "cargo": "#8a5a2b", "go": "#3e6b7a",
	}
	var bars []bar
	for _, k := range kinds {
		c := kindColors[k]
		if c == "" {
			c = "#6b5a44"
		}
		bars = append(bars, bar{k, rep.ByKind[k], c})
	}
	bars = append(bars,
		bar{"duplicadas", len(rep.Duplicates), "#7a3b2e"},
		bar{"divergências", len(rep.Divergences), "#a03d2d"},
		bar{"sem pin", len(rep.Unpinned), "#c08a3e"},
		bar{"sem uso aparente", len(rep.Unused), "#5d6b73"},
	)
	max := 1
	for _, b := range bars {
		if b.value > max {
			max = b.value
		}
	}
	var sb strings.Builder
	sb.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460" role="img" aria-label="Gráfico do ARA 402 Lastro">` + "\n")
	sb.WriteString(`<rect width="820" height="460" fill="#2e241a"/>` + "\n")
	// Wooden planks of the hold.
	for y := 0; y < 460; y += 46 {
		fmt.Fprintf(&sb, `<rect x="0" y="%d" width="820" height="2" fill="#241b12"/>`+"\n", y)
	}
	sb.WriteString(`<text x="48" y="58" font-family="Georgia, serif" font-size="30" fill="#e8dcc4">ARA 402 · Lastro</text>` + "\n")
	fmt.Fprintf(&sb, `<text x="48" y="88" font-family="Georgia, serif" font-size="16" fill="#c9b48c">%s — %d dependências, %d nomes únicos</text>`+"\n",
		slogan, rep.Total, rep.UniqueNames)
	y := 122
	for _, b := range bars {
		w := 0
		if max > 0 {
			w = b.value * 430 / max
		}
		fmt.Fprintf(&sb, `<text x="48" y="%d" font-family="monospace" font-size="15" fill="#e8dcc4">%s</text>`+"\n", y+16, b.label)
		fmt.Fprintf(&sb, `<rect x="250" y="%d" width="430" height="20" fill="#1d150e" stroke="#57452e"/>`+"\n", y)
		fmt.Fprintf(&sb, `<rect x="250" y="%d" width="%d" height="20" fill="%s"/>`+"\n", y, w, b.color)
		fmt.Fprintf(&sb, `<text x="692" y="%d" font-family="monospace" font-size="15" fill="#e8dcc4">%d</text>`+"\n", y+16, b.value)
		y += 38
	}
	fmt.Fprintf(&sb, `<text x="48" y="%d" font-family="monospace" font-size="13" fill="#a68f66">gerado pelo comando grafico a partir de examples/ · auditoria offline, sem rede</text>`+"\n", y+16)
	sb.WriteString("</svg>\n")
	return sb.String()
}
