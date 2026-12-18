package main

import ("math"; "sort")

type Item struct {
	Name string `json:"name"`; Place string `json:"place"`; Kind string `json:"kind"`
	Value float64 `json:"value"`; Aux float64 `json:"aux"`; Year int `json:"year"`
	SharePct float64 `json:"share_pct,omitempty"`
}
type Summary struct {
	Count int `json:"count"`; Total float64 `json:"total"`; Mean float64 `json:"mean"`
	TopName string `json:"top_name"`; TopValue float64 `json:"top_value"`
	Insight float64 `json:"insight"`; Kinds map[string]int `json:"kinds"`
}
type Report struct {
	Agent string `json:"agent"`; Name string `json:"name"`; Port int `json:"port"`
	Items []Item `json:"items"`; Summary Summary `json:"summary"`
}
var kindKeys = []string{"asia","europe","americas"}
var dataset = []Item{
	{Name: "Shinjuku", Place: "Tokyo, Japan", Kind: "asia", Value: 365.0, Aux: 16, Year: 1885},
	{Name: "Shibuya", Place: "Tokyo, Japan", Kind: "asia", Value: 292.0, Aux: 10, Year: 1885},
	{Name: "Ikebukuro", Place: "Tokyo, Japan", Kind: "asia", Value: 283.0, Aux: 10, Year: 1903},
	{Name: "Osaka / Umeda", Place: "Osaka, Japan", Kind: "asia", Value: 234.0, Aux: 21, Year: 1874},
	{Name: "Nagoya", Place: "Nagoya, Japan", Kind: "asia", Value: 208.0, Aux: 15, Year: 1886},
	{Name: "Yokohama", Place: "Yokohama, Japan", Kind: "asia", Value: 203.0, Aux: 10, Year: 1872},
	{Name: "Gare du Nord", Place: "Paris, France", Kind: "europe", Value: 214.0, Aux: 32, Year: 1846},
	{Name: "Hamburg Hauptbahnhof", Place: "Hamburg, Germany", Kind: "europe", Value: 196.0, Aux: 20, Year: 1906},
	{Name: "Zürich Hauptbahnhof", Place: "Zürich, Switzerland", Kind: "europe", Value: 152.0, Aux: 26, Year: 1847},
	{Name: "Grand Central Terminal", Place: "New York, United States", Kind: "americas", Value: 67.0, Aux: 44, Year: 1913},
	{Name: "São Paulo Luz", Place: "São Paulo, Brazil", Kind: "americas", Value: 36.0, Aux: 8, Year: 1901},
}
func round2(v float64) float64 { return math.Round(v*100) / 100 }
func insight(items []Item) float64 {
	if len(items) == 0 { return 0 }
	top := items[0]
	for _, i := range items { if i.Value > top.Value { top = i } }
	if top.Aux == 0 { return 0 }
	return round2(top.Value / top.Aux)
}
func analyze(items []Item, threshold float64, kind string) Report {
	out := []Item{}
	for _, i := range items {
		if i.Value >= threshold && (kind == "" || kind == "all" || i.Kind == kind) { out = append(out, i) }
	}
	sort.Slice(out, func(x, y int) bool { return out[x].Value > out[y].Value })
	total := 0.0; kinds := map[string]int{}
	for _, k := range kindKeys { kinds[k] = 0 }
	for _, i := range out { total += i.Value; kinds[i.Kind]++ }
	for x := range out { if total > 0 { out[x].SharePct = round2(100 * out[x].Value / total) } }
	s := Summary{Count: len(out), Total: round2(total), Insight: insight(items), Kinds: kinds}
	if len(out) > 0 { s.Mean = round2(total / float64(len(out))); s.TopName = out[0].Name; s.TopValue = out[0].Value }
	return Report{Agent: "ara1868", Name: "Railway Stations Atlas", Port: 18680, Items: out, Summary: s}
}
func demo() Report { return analyze(dataset, 0, "all") }
