package main

import (
	"fmt"
	"math"
	"sort"
)

// Asteroid is one mining target scenario. Fractions are mass fractions.
type Asteroid struct {
	Name          string  `json:"name"`
	DiameterM     float64 `json:"diameter_m"`
	DensityKgM3   float64 `json:"density_kg_m3"`
	MetalFraction float64 `json:"metal_fraction"`
	WaterFraction float64 `json:"water_fraction"`
	DeltaVKmS     float64 `json:"delta_v_km_s"`
	PricePerKgUSD float64 `json:"price_per_kg_usd"`
}

// Result is the computed scenario for one asteroid.
type Result struct {
	Name           string  `json:"name"`
	MassKg         float64 `json:"mass_kg"`
	MetalKg        float64 `json:"metal_kg"`
	ReturnedKg     float64 `json:"returned_kg"`
	WaterKg        float64 `json:"water_kg"`
	GrossValueUSD  float64 `json:"gross_value_usd"`
	MissionCostUSD float64 `json:"mission_cost_usd"`
	NetUSD         float64 `json:"net_usd"`
	ROI            float64 `json:"roi"`
	Score          float64 `json:"score"`
	Verdict        string  `json:"verdict"`
}

const (
	metalRecovery = 0.60 // share of contained metal actually recovered
	waterRecovery = 0.80
	baseCostUSD   = 180_000_000.0
	returnCapKg   = 2_000_000.0 // mass one campaign can actually bring back / sell
)

func validate(a Asteroid) error {
	if a.DiameterM <= 0 || a.DiameterM > 100000 {
		return fmt.Errorf("diameter_m must be in (0,100000]")
	}
	if a.DensityKgM3 < 100 || a.DensityKgM3 > 20000 {
		return fmt.Errorf("density_kg_m3 must be in [100,20000]")
	}
	if a.MetalFraction < 0 || a.MetalFraction > 1 || a.WaterFraction < 0 || a.WaterFraction > 1 {
		return fmt.Errorf("fractions must be in [0,1]")
	}
	if a.MetalFraction+a.WaterFraction > 1 {
		return fmt.Errorf("metal_fraction + water_fraction must be <= 1")
	}
	if a.DeltaVKmS < 0 || a.DeltaVKmS > 30 {
		return fmt.Errorf("delta_v_km_s must be in [0,30]")
	}
	if a.PricePerKgUSD < 0 {
		return fmt.Errorf("price_per_kg_usd must be >= 0")
	}
	return nil
}

// MissionCost is a transparent toy model: fixed base plus a delta-v term
// that grows faster than linearly (propellant and time), plus operations
// scaled by target size. It is an assumption, not a quote.
func MissionCost(a Asteroid) float64 {
	return baseCostUSD + 45_000_000*math.Pow(a.DeltaVKmS, 1.6) + 250_000*a.DiameterM
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Scenario computes mass, recoverable resources, economics and score.
func Scenario(a Asteroid) (Result, error) {
	if err := validate(a); err != nil {
		return Result{}, err
	}
	r := a.DiameterM / 2
	mass := 4.0 / 3.0 * math.Pi * r * r * r * a.DensityKgM3
	metal := mass * a.MetalFraction * metalRecovery
	water := mass * a.WaterFraction * waterRecovery
	returned := math.Min(metal, returnCapKg)
	gross := returned * a.PricePerKgUSD
	cost := MissionCost(a)
	net := gross - cost
	roi := net / cost
	// Score: economics dominate, accessibility (low delta-v) and water
	// (useful in space even when metal economics fail) add points.
	score := clamp(62+22*math.Log10(1+math.Max(roi, 0))-3.2*a.DeltaVKmS+60*a.WaterFraction, 0, 100)
	if roi < 0 {
		score = clamp(score+18*roi, 0, 100)
	}
	verdict := "unviable"
	if roi >= 1 && score >= 55 {
		verdict = "promising"
	} else if roi >= 0 {
		verdict = "marginal"
	}
	name := a.Name
	if name == "" {
		name = "Custom"
	}
	return Result{Name: name, MassKg: mass, MetalKg: metal, ReturnedKg: returned, WaterKg: water,
		GrossValueUSD: gross, MissionCostUSD: cost, NetUSD: net, ROI: roi,
		Score: math.Round(score*10) / 10, Verdict: verdict}, nil
}

// Analyze ranks a list of targets by score, best first.
func Analyze(list []Asteroid) ([]Result, error) {
	if len(list) == 0 {
		return nil, fmt.Errorf("no asteroids given")
	}
	out := make([]Result, 0, len(list))
	for _, a := range list {
		r, err := Scenario(a)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", a.Name, err)
		}
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	return out, nil
}

// DemoTargets are fictional, fixed, offline demo data.
func DemoTargets() []Asteroid {
	return []Asteroid{
		{Name: "Vein-9 (fictional M-type)", DiameterM: 120, DensityKgM3: 5200, MetalFraction: 0.55, WaterFraction: 0.01, DeltaVKmS: 4.8, PricePerKgUSD: 900},
		{Name: "Cistern Rock (fictional C-type)", DiameterM: 340, DensityKgM3: 1600, MetalFraction: 0.04, WaterFraction: 0.22, DeltaVKmS: 5.6, PricePerKgUSD: 900},
		{Name: "Far Nickel (fictional)", DiameterM: 80, DensityKgM3: 4800, MetalFraction: 0.48, WaterFraction: 0.0, DeltaVKmS: 9.5, PricePerKgUSD: 900},
		{Name: "Pebble Claim (fictional)", DiameterM: 18, DensityKgM3: 2700, MetalFraction: 0.15, WaterFraction: 0.05, DeltaVKmS: 3.9, PricePerKgUSD: 900},
	}
}
