package main

import ("encoding/json"; "math"; "net/http"; "net/http/httptest"; "os"; "strings"; "testing")
func TestDemoSortedAndComplete(t *testing.T) {
	d := demo(); if d.Summary.Count != 11 { t.Fatalf("count %d", d.Summary.Count) }
	for i := 1; i < len(d.Items); i++ { if d.Items[i].Value > d.Items[i-1].Value { t.Fatal("not sorted") } }
	if d.Summary.TopName != d.Items[0].Name { t.Fatal("top mismatch") }
}
func TestFilterThresholdAndKind(t *testing.T) {
	r := analyze(dataset, 200, "all")
	for _, i := range r.Items { if i.Value < 200 { t.Fatal("below threshold") } }
	k := analyze(dataset, 0, "asia")
	for _, i := range k.Items { if i.Kind != "asia" { t.Fatal("kind leak") } }
	if k.Summary.Count == 0 { t.Fatal("empty kind") }
}
func TestInsightAndShares(t *testing.T) {
	d := demo(); if math.Abs(d.Summary.Insight-22.81) > 0.011 { t.Fatalf("insight %v", d.Summary.Insight) }
	sum := 0.0; for _, i := range d.Items { sum += i.SharePct }
	if math.Abs(sum-100) > 0.2 { t.Fatalf("shares %v", sum) }
}
func TestEmptyFilter(t *testing.T) { if analyze(dataset, 1e9, "all").Summary.Count != 0 { t.Fatal("expected empty") } }
func TestChartDeterministic(t *testing.T) {
	if chartSVG(demo()) != chartSVG(demo()) { t.Fatal("chart not deterministic") }
	raw, err := os.ReadFile("assets/grafico.svg"); if err != nil { t.Fatal(err) }
	if string(raw) != chartSVG(demo()) { t.Fatal("grafico.svg differs from command output") }
}
func TestI18nPage(t *testing.T) {
	for _, s := range []string{`"en":`, `"pt":`, `"es":`, "localStorage", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, s) { t.Fatalf("page missing %s", s) }
	}
	for _, key := range []string{"title","slogan","explore","results","footer","extrasTitle"} {
		if strings.Count(pageHTML, `"`+key+`":`) < 3 { t.Fatalf("key %s not in 3 languages", key) }
	}
}
func TestReadmesLinked(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f); if err != nil { t.Fatal(err) }
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(b), link) { t.Fatalf("%s missing %s", f, link) }
		}
	}
}
func TestHealthAndDemoAPI(t *testing.T) {
	rec := httptest.NewRecorder(); handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var h map[string]any; json.Unmarshal(rec.Body.Bytes(), &h)
	if h["ok"] != true || h["agente"] != "ara1868" { t.Fatalf("health %v", h) }
	rec = httptest.NewRecorder(); handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var d Report; if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil || d.Summary.Count == 0 { t.Fatal("demo api") }
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/rank", strings.NewReader(`{"threshold":200,"kind":"all"}`)))
	if rec.Code != http.StatusOK { t.Fatalf("post %d", rec.Code) }
}
