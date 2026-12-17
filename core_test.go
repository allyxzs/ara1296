package main

import (
	"os"
	"strings"
	"testing"
)

func TestHealthStatus(t *testing.T) {
	cases := []struct {
		v float64
		s string
	}{{90, "healthy"}, {75, "healthy"}, {60, "watch"}, {45, "strained"}, {20, "critical"}}
	for _, c := range cases {
		if HealthStatus(c.v) != c.s {
			t.Errorf("%v: %s != %s", c.v, HealthStatus(c.v), c.s)
		}
	}
}

func TestScoreDimensionsTargets(t *testing.T) {
	ideal := Shop{"Ideal", 50000, 40, 12500, 10000, 35, 14.3, 25, 0, 3, 5, 0, 45}
	d := ScoreDimensions(ideal)
	if d.Funnel != 100 || d.Margin != 100 || d.Costs != 100 || d.Stock != 100 || d.Service != 100 || d.Loyalty != 100 {
		t.Fatalf("ideal shop should score 100 everywhere: %+v", d)
	}
	bad := Shop{"Bad", 10000, 10, 7000, 1000, 5, 10, 120, 20, 20, 2, 15, 5}
	d = ScoreDimensions(bad)
	if d.Margin != 25 || d.Costs != 0 || d.Stock != 0 || d.Service != 0 {
		t.Fatalf("bad shop scores: %+v", d)
	}
}

func TestDiagnoseDemo(t *testing.T) {
	s, err := Diagnose(DemoShops())
	if err != nil || s.Count != 5 {
		t.Fatalf("%+v %v", s, err)
	}
	if s.WorstShop != s.Reports[0].Name {
		t.Fatal("reports not sorted worst first")
	}
	for i := 1; i < len(s.Reports); i++ {
		if s.Reports[i].Health < s.Reports[i-1].Health {
			t.Fatal("health not ascending")
		}
	}
	if s.BottleneckTotal == 0 || s.TotalEstimatedGain <= 0 || s.TopBottleneck == "" {
		t.Fatalf("summary: %+v", s)
	}
	// healthiest demo shop should have no or few bottlenecks, worst several
	last := s.Reports[len(s.Reports)-1]
	if len(last.Bottlenecks) >= len(s.Reports[0].Bottlenecks) {
		t.Fatalf("best %s bottlenecks %d, worst %s %d", last.Name, len(last.Bottlenecks), s.Reports[0].Name, len(s.Reports[0].Bottlenecks))
	}
}

func TestBottlenecksRankedWithGain(t *testing.T) {
	s, err := Diagnose([]Shop{{"Loja Fraca", 15000, 20, 8000, 3000, 10, 30, 100, 12, 12, 2, 9, 10}})
	if err != nil {
		t.Fatal(err)
	}
	r := s.Reports[0]
	if len(r.Bottlenecks) < 4 {
		t.Fatalf("expected many bottlenecks: %+v", r.Bottlenecks)
	}
	for i, b := range r.Bottlenecks {
		if b.Score >= 60 || b.Suggestion == "" || b.EstimatedGainMonth <= 0 {
			t.Errorf("bottleneck %+v", b)
		}
		if i > 0 && b.Severity > r.Bottlenecks[i-1].Severity {
			t.Fatal("bottlenecks not ranked by severity")
		}
	}
	if r.Bottlenecks[0].Priority != "high" {
		t.Fatalf("worst bottleneck priority: %+v", r.Bottlenecks[0])
	}
	if r.OperatingResult != -5000 {
		t.Fatalf("operating result %v", r.OperatingResult)
	}
}

func TestEstimatedGainFormulas(t *testing.T) {
	shop := Shop{"X", 20000, 30, 6000, 5000, 20, 20, 60, 10, 8, 3, 5, 20}
	if g := estimatedGain("margin", shop); g != 400 {
		t.Errorf("margin gain %v want 400", g)
	}
	if g := estimatedGain("costs", shop); g != 300 {
		t.Errorf("costs gain %v want 300", g)
	}
	if g := estimatedGain("funnel", shop); g != 600 {
		t.Errorf("funnel gain %v want 600", g)
	}
}

func TestDiagnoseErrors(t *testing.T) {
	if _, err := Diagnose(nil); err == nil {
		t.Fatal("empty should fail")
	}
	bad := []Shop{
		{"", 1000, 30, 100, 100, 10, 10, 10, 1, 2, 1, 1, 10},
		{"X", 0, 30, 100, 100, 10, 10, 10, 1, 2, 1, 1, 10},
		{"X", 1000, 130, 100, 100, 10, 10, 10, 1, 2, 1, 1, 10},
		{"X", 1000, 30, -5, 100, 10, 10, 10, 1, 2, 1, 1, 10},
		{"X", 1000, 30, 100, 100, 10, 10, 10, 1, 2, 0, 1, 10},
	}
	for i, s := range bad {
		if _, err := Diagnose([]Shop{s}); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoShops()), ChartSVG(DemoShops())
	if a != b || !strings.Contains(a, "Corner Bakery") || !strings.Contains(a, "healthy 75") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1296-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	keys := []string{"title", "subtitle", "counter", "selectshop", "health", "worstarea",
		"dimensions", "indicators", "shops", "avghealth", "bottleneckcount", "totalgain",
		"bottlenecks", "estgain", "try", "tryhint", "diagnose", "limits",
		"healthy", "watch", "strained", "critical",
		"funnel", "margin", "costs", "stock", "service", "loyalty",
		"raise_conversion", "renegotiate_suppliers", "cut_fixed_costs",
		"trim_slow_stock", "speed_checkout", "build_loyalty",
		"high", "medium", "low", "ok", "err",
		"opmargin", "conversion", "wait", "stockdays", "priority"}
	for _, key := range keys {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "12960"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
