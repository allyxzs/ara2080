package main

import (
	"math"
	"testing"
)

func TestScenarioMassAndMetal(t *testing.T) {
	r, err := Scenario(Asteroid{Name: "x", DiameterM: 100, DensityKgM3: 3000, MetalFraction: 0.5, DeltaVKmS: 5, PricePerKgUSD: 1000})
	if err != nil {
		t.Fatal(err)
	}
	wantMass := 4.0 / 3.0 * math.Pi * 50 * 50 * 50 * 3000
	if math.Abs(r.MassKg-wantMass) > 1 {
		t.Fatalf("mass %v want %v", r.MassKg, wantMass)
	}
	if math.Abs(r.MetalKg-wantMass*0.5*0.6) > 1 {
		t.Fatalf("metal %v", r.MetalKg)
	}
	if r.NetUSD != r.GrossValueUSD-r.MissionCostUSD {
		t.Fatal("net mismatch")
	}
}

func TestValidation(t *testing.T) {
	bad := []Asteroid{
		{DiameterM: 0, DensityKgM3: 3000},
		{DiameterM: 10, DensityKgM3: 10},
		{DiameterM: 10, DensityKgM3: 3000, MetalFraction: 0.8, WaterFraction: 0.5},
		{DiameterM: 10, DensityKgM3: 3000, DeltaVKmS: 99},
		{DiameterM: 10, DensityKgM3: 3000, PricePerKgUSD: -1},
	}
	for i, a := range bad {
		if _, err := Scenario(a); err == nil {
			t.Fatalf("case %d should fail", i)
		}
	}
}

func TestMissionCostGrowsWithDeltaV(t *testing.T) {
	near := MissionCost(Asteroid{DiameterM: 100, DeltaVKmS: 4})
	far := MissionCost(Asteroid{DiameterM: 100, DeltaVKmS: 8})
	if !(far > near*1.3) {
		t.Fatalf("cost should grow strongly: %v vs %v", near, far)
	}
}

func TestDemoRankedAndScored(t *testing.T) {
	results, err := Analyze(DemoTargets())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 4 {
		t.Fatalf("demo size %d", len(results))
	}
	for i := 1; i < len(results); i++ {
		if results[i-1].Score < results[i].Score {
			t.Fatal("not ranked by score")
		}
	}
	for _, r := range results {
		if r.Score < 0 || r.Score > 100 || r.Verdict == "" {
			t.Fatalf("bad result %+v", r)
		}
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("grafico not deterministic")
	}
}
