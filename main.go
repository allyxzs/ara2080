package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

const version = "1.0.0"

func printResults(results []Result) {
	for _, r := range results {
		fmt.Printf("%-34s score %5.1f  %-10s metal %.3g kg  water %.3g kg  net $%.3g  ROI %.2f\n",
			r.Name, r.Score, r.Verdict, r.MetalKg, r.WaterKg, r.NetUSD, r.ROI)
	}
}

func run(args []string) int {
	if len(args) == 0 {
		args = []string{"demo"}
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara2080", version)
	case "demo":
		fmt.Println("Asteroid Mining Scenarios — demo (fictional targets, fixed reference 2026-12-18)")
		results, err := Analyze(DemoTargets())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		printResults(results)
		fmt.Println("Speculative economics: illustrative prices/costs, composition unknown until visited.")
	case "scenario":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara2080 scenario exemplo/asteroids.json")
			return 2
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		var body struct {
			Asteroids []Asteroid `json:"asteroids"`
		}
		if err := json.Unmarshal(data, &body); err != nil || len(body.Asteroids) == 0 {
			fmt.Fprintln(os.Stderr, "expected JSON with an \"asteroids\" list")
			return 1
		}
		results, err := Analyze(body.Asteroids)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		printResults(results)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Println("wrote", out)
	case "serve":
		fmt.Println("ARA 2080 at http://127.0.0.1:20800 (local only)")
		if err := http.ListenAndServe("127.0.0.1:20800", handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | scenario <file.json> | grafico [path] | serve | --version")
		return 2
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:])) }
