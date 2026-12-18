package main

import ("fmt"; "strings")
func esc(s string) string { r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;"); return r.Replace(s) }
func chartSVG(rep Report) string {
	items := rep.Items; if len(items) > 8 { items = items[:8] }
	mx := 0.0; for _, i := range items { if i.Value > mx { mx = i.Value } }
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 980 520"><rect width="980" height="520" rx="24" fill="#0b1220"/>`)
	fmt.Fprintf(&b, `<text x="24" y="42" fill="#ffffff" font-size="24" font-weight="700">%s — %s</text>`, esc(rep.Name), esc("Passengers (million/year)"))
	for idx, i := range items {
		y := 70 + idx*52; w := 520 * i.Value / mx
		name := []rune(i.Name); if len(name) > 34 { name = name[:34] }
		fmt.Fprintf(&b, `<text x="24" y="%d" fill="#dbe7f5" font-size="15">%s</text><rect x="300" y="%d" width="%.1f" height="24" rx="8" fill="#f59e0b"/><text x="%.1f" y="%d" fill="#fbbf24" font-size="15">%g</text>`,
			y+18, esc(string(name)), y, w, 308+w, y+18, i.Value)
	}
	b.WriteString("</svg>\n"); return b.String()
}
