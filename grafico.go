package main

import (
	"fmt"
	"sort"
	"strings"
)

// generateGrafico renders a deterministic SVG in the same identity as the
// web interface: a ruled customs-manifest sheet with binder holes, a red
// margin, dotted-leader romaneio rows whose ink bar is the "weight" of each
// line, and a rotated CONFERIDO stamp. No timestamps, so the committed
// assets/grafico.svg can be checked byte for byte.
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
		"npm": "#9c4a34", "pip": "#476b52", "cargo": "#8a5a2b", "go": "#3e6b7a",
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
		bar{"divergências", len(rep.Divergences), "#9c3226"},
		bar{"sem pin", len(rep.Unpinned), "#b07d2e"},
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
	// Desk blotter and the manifest sheet on top of it.
	sb.WriteString(`<rect width="820" height="460" fill="#22332a"/>` + "\n")
	sb.WriteString(`<rect x="30" y="22" width="760" height="416" fill="#f6efdb" stroke="#cbbd97"/>` + "\n")
	// Ruled paper.
	for y := 50; y < 438; y += 28 {
		fmt.Fprintf(&sb, `<line x1="30" y1="%d" x2="790" y2="%d" stroke="#8fa8c4" stroke-opacity="0.28"/>`+"\n", y, y)
	}
	// Binder holes and the double red margin.
	for y := 64; y < 438; y += 84 {
		fmt.Fprintf(&sb, `<circle cx="52" cy="%d" r="8" fill="#22332a" stroke="#a08c5f"/>`+"\n", y)
	}
	sb.WriteString(`<line x1="86" y1="22" x2="86" y2="438" stroke="#9c3226" stroke-opacity="0.55"/>` + "\n")
	sb.WriteString(`<line x1="90" y1="22" x2="90" y2="438" stroke="#9c3226" stroke-opacity="0.35"/>` + "\n")

	sb.WriteString(`<text x="112" y="66" font-family="Georgia, serif" font-size="13" letter-spacing="3" fill="#5c4630">ALFÂNDEGA DO PORTO · FORMULÁRIO Nº 402-A</text>` + "\n")
	sb.WriteString(`<text x="112" y="106" font-family="Georgia, serif" font-size="38" letter-spacing="6" fill="#2a2118">LASTRO</text>` + "\n")
	fmt.Fprintf(&sb, `<text x="112" y="132" font-family="Georgia, serif" font-style="italic" font-size="16" fill="#5c4630">%s — %d dependências, %d nomes únicos</text>`+"\n",
		slogan, rep.Total, rep.UniqueNames)
	sb.WriteString(`<line x1="112" y1="146" x2="758" y2="146" stroke="#5c4630" stroke-width="2"/>` + "\n")
	sb.WriteString(`<line x1="112" y1="150" x2="758" y2="150" stroke="#5c4630"/>` + "\n")

	// Romaneio rows: item, dotted leader, ink bar as weight, value.
	y := 170
	for _, b := range bars {
		w := b.value * 300 / max
		fmt.Fprintf(&sb, `<text x="112" y="%d" font-family="Courier New, monospace" font-size="15" fill="#2a2118">%s</text>`+"\n", y, b.label)
		fmt.Fprintf(&sb, `<line x1="292" y1="%d" x2="712" y2="%d" stroke="#9a855e" stroke-width="2" stroke-dasharray="1 6" stroke-linecap="round"/>`+"\n", y-4, y-4)
		if w > 0 {
			fmt.Fprintf(&sb, `<rect x="400" y="%d" width="%d" height="11" fill="%s" fill-opacity="0.85"/>`+"\n", y-11, w, b.color)
		}
		fmt.Fprintf(&sb, `<text x="724" y="%d" font-family="Courier New, monospace" font-weight="bold" font-size="16" fill="#2a2118">%d</text>`+"\n", y, b.value)
		y += 27
	}

	// Rotated customs stamp over the foot of the sheet.
	sb.WriteString(`<g transform="rotate(-5 656 396)" opacity="0.88">` + "\n")
	sb.WriteString(`<rect x="552" y="374" width="208" height="44" fill="none" stroke="#274b73" stroke-width="3"/>` + "\n")
	sb.WriteString(`<rect x="559" y="381" width="194" height="30" fill="none" stroke="#274b73" stroke-width="1.5"/>` + "\n")
	sb.WriteString(`<text x="656" y="402" text-anchor="middle" font-family="Courier New, monospace" font-weight="bold" font-size="21" letter-spacing="4" fill="#274b73">CONFERIDO</text>` + "\n")
	sb.WriteString("</g>\n")

	fmt.Fprintf(&sb, `<text x="112" y="%d" font-family="Courier New, monospace" font-size="13" fill="#5c4630">gerado pelo comando grafico · examples/ · offline</text>`+"\n", y+18)
	sb.WriteString("</svg>\n")
	return sb.String()
}
