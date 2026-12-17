package main

import (
	"fmt"
	"sort"
	"strings"
)

// ChartSVG renders demo spend by category, deterministic byte for byte.
func ChartSVG() string {
	res, _ := Review(DemoInput)
	byCat := map[string]float64{}
	for _, i := range res.Items {
		byCat[i.Category] += i.Total
	}
	cats := make([]string, 0, len(byCat))
	for c := range byCat {
		cats = append(cats, c)
	}
	sort.Slice(cats, func(a, b int) bool { return byCat[cats[a]] > byCat[cats[b]] })
	mx := 1.0
	for _, c := range cats {
		if byCat[c] > mx {
			mx = byCat[c]
		}
	}
	var b strings.Builder
	h := 80 + len(cats)*44
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"860\" height=\"%d\" viewBox=\"0 0 860 %d\">\n", h, h)
	b.WriteString("<rect width=\"100%\" height=\"100%\" fill=\"#0a1628\"/>\n")
	b.WriteString("<text x=\"24\" y=\"34\" fill=\"#38bdf8\" font-family=\"system-ui\" font-size=\"20\" font-weight=\"bold\">ARA 1240 · Spend by category (USD)</text>\n")
	for idx, c := range cats {
		y := 56 + idx*44
		w := 560 * byCat[c] / mx
		fmt.Fprintf(&b, "<text x=\"24\" y=\"%d\" fill=\"#e0f2fe\" font-family=\"system-ui\" font-size=\"15\">%s</text><rect x=\"170\" y=\"%d\" width=\"560\" height=\"24\" rx=\"12\" fill=\"#ffffff22\"/><rect x=\"170\" y=\"%d\" width=\"%.1f\" height=\"24\" rx=\"12\" fill=\"#38bdf8\"/><text x=\"742\" y=\"%d\" fill=\"#e0f2fe\" font-family=\"system-ui\" font-size=\"15\">$%.0f</text>\n",
			y+18, c, y, y, w, y+18, byCat[c])
	}
	b.WriteString("</svg>\n")
	return b.String()
}
