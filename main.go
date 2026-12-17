package main

import (
	"encoding/json"
	"fmt"
	"os"
)

var cliLabels = map[string]map[string]string{
	"en": {"title": "ARA 1296 — Small Shop Consultant (demo, 2026-12-17)", "health": "health", "worst": "worst", "gain": "est. gain/mo", "avg": "avg health", "top": "top bottleneck", "totalgain": "total est. gain/mo", "bottlenecks": "bottlenecks"},
	"pt": {"title": "ARA 1296 — Consultor de Pequenas Lojas (demo, 2026-12-17)", "health": "saúde", "worst": "pior área", "gain": "ganho est./mês", "avg": "saúde média", "top": "gargalo principal", "totalgain": "ganho est. total/mês", "bottlenecks": "gargalos"},
	"es": {"title": "ARA 1296 — Consultor de Pequeñas Tiendas (demo, 2026-12-17)", "health": "salud", "worst": "peor área", "gain": "ganancia est./mes", "avg": "salud media", "top": "cuello principal", "totalgain": "ganancia est. total/mes", "bottlenecks": "cuellos de botella"},
}

func printSummary(s Summary, lang string) {
	t := cliLabels[lang]
	fmt.Println(t["title"])
	for _, r := range s.Reports {
		top := "-"
		if len(r.Bottlenecks) > 0 {
			top = fmt.Sprintf("%s→%s", r.Bottlenecks[0].Dimension, r.Bottlenecks[0].Suggestion)
		}
		fmt.Printf("- %-18s %s %5.1f  %-9s %s %-8s op.margin %+6.1f%%  %s %.2f\n",
			r.Name, t["health"], r.Health, r.Status, t["worst"], r.WorstDimension,
			r.OperatingMarginPct, t["gain"], shopGain(r))
		fmt.Printf("    %s\n", top)
	}
	fmt.Printf("%s %.1f · %s: %s · %d %s · %s %.2f\n",
		t["avg"], s.AvgHealth, t["top"], s.TopBottleneck, s.BottleneckTotal,
		t["bottlenecks"], t["totalgain"], s.TotalEstimatedGain)
}

func shopGain(r ShopReport) float64 {
	var g float64
	for _, b := range r.Bottlenecks {
		g += b.EstimatedGainMonth
	}
	return round2(g)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1296 1.0.0")
	case "demo":
		s, err := Diagnose(DemoShops())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "diagnose", "diagnosticar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1296 diagnose exemplo/lojas.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req diagnoseRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Diagnose(req.Shops)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoShops())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | diagnose <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
