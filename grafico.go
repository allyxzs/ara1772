package main

import "fmt"

func graficoSVG() string {
	breaks := demoInput().Breaks
	max := 1
	for _, b := range breaks { if b > max { max = b } }
	s := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 820 300"><rect width="820" height="300" rx="24" fill="#070b14"/><text x="40" y="44" fill="#eef2f7" font-size="25" font-weight="800" font-family="sans-serif">Breaks in the notebook</text>`
	for i, b := range breaks {
		h := b * 180 / max
		x := 70 + i*92
		y := 240 - h
		s += fmt.Sprintf(`<rect x="%d" y="%d" width="58" height="%d" rx="10" fill="#fbbf24" opacity="%.2f"/><text x="%d" y="%d" text-anchor="middle" fill="#eef2f7" font-size="19" font-weight="700" font-family="sans-serif">%d</text>`, x, y, h, 0.55+0.45*float64(i+1)/float64(len(breaks)), x+29, y-10, b)
	}
	s += `<line x1="40" y1="240" x2="780" y2="240" stroke="#334155" stroke-width="2"/></svg>` + "\n"
	return s
}
