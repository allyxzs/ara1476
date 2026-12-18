package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type mapRequest struct {
	Points []Point `json:"points"`
}

func printMap(m MapResult, lang string) {
	titles := map[string]string{
		"en": "ARA 1476 — Milky Way Mapper (demo, 2026-12-18)",
		"pt": "ARA 1476 — Mapeador da Via Láctea (demo, 2026-12-18)",
		"es": "ARA 1476 — Cartógrafo de la Vía Láctea (demo, 2026-12-18)",
	}
	fmt.Println(titles[lang])
	fmt.Printf("R0 = %.1f kpc · flat rotation %.0f km/s · Sun period %.1f Myr\n",
		m.R0Kpc, m.VFlat, m.Summary.SunPeriodMyr)
	for _, r := range SortedByRadius(m.Results) {
		fmt.Printf("- %-24s l=%6.1f b=%5.1f d=%5.2f kpc  R=%6.2f kpc  z=%+6.2f  v=%6.1f km/s  T=%6.1f Myr  %s\n",
			r.Name, r.LDeg, r.BDeg, r.DistKpc, r.RKpc, r.ZKpc, r.VRotKmS, r.PeriodMyr, r.Arm)
	}
	fmt.Printf("%d points · R from %.2f to %.2f kpc · mean R %.2f kpc\n",
		m.Summary.Count, m.Summary.MinRKpc, m.Summary.MaxRKpc, m.Summary.MeanRKpc)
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
		fmt.Println("ara1476 1.0.0")
	case "demo":
		m, err := MapPoints(DemoPoints())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printMap(m, lang)
	case "map", "mapear":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1476 map exemplo/points.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req mapRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		m, err := MapPoints(req.Points)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printMap(m, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		m, err := MapPoints(DemoPoints())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := os.WriteFile(out, []byte(ChartSVG(m)), 0o644); err != nil {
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
		fmt.Fprintln(os.Stderr, "usage: ara1476 [demo|map exemplo/points.json|grafico [out.svg]|serve|--version] [--lang en|pt|es]")
		os.Exit(2)
	}
}
