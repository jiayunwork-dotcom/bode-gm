package report

import (
	"encoding/json"
	"testing"

	"bode-gm/internal/margin"
)

func TestToJSONNoCrossoverNull(t *testing.T) {
	m := margin.Margins{}
	j := ToJSON(m)
	if j.GainCrossover != nil || j.PhaseCrossover != nil {
		t.Fatalf("expected nil crossovers, got %+v", j)
	}
}

func TestMarshalRoundTrip(t *testing.T) {
	m := margin.Margins{
		HasGainCrossover: true, GainCrossover: 1.2, PhaseMargin: 45,
		HasPhaseCrossover: true, PhaseCrossover: 3.1, GainMargin: 2, Stable: true,
	}
	b, err := Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]interface{}
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if out["gain_crossover"] == nil {
		t.Fatal("expected gain_crossover present")
	}
}
