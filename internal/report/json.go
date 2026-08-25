package report

import (
	"encoding/json"

	"bode-gm/internal/margin"
)

type JSON struct {
	GainCrossover  *float64 `json:"gain_crossover"`
	PhaseCrossover *float64 `json:"phase_crossover"`
	PhaseMargin    float64  `json:"phase_margin"`
	GainMargin     float64  `json:"gain_margin"`
	GainMarginDB   float64  `json:"gain_margin_db"`
	Stable         bool     `json:"stable"`
	HasGainX       bool     `json:"has_gain_crossover"`
	HasPhaseX      bool     `json:"has_phase_crossover"`
}

func ToJSON(m margin.Margins) JSON {
	j := JSON{
		PhaseMargin:  m.PhaseMargin,
		GainMargin:   m.GainMargin,
		GainMarginDB: m.GainMarginDB,
		Stable:       m.Stable,
		HasGainX:     m.HasGainCrossover,
		HasPhaseX:    m.HasPhaseCrossover,
	}
	if m.HasGainCrossover {
		v := m.GainCrossover
		j.GainCrossover = &v
	}
	if m.HasPhaseCrossover {
		v := m.PhaseCrossover
		j.PhaseCrossover = &v
	}
	return j
}

func Marshal(m margin.Margins) ([]byte, error) {
	return json.MarshalIndent(ToJSON(m), "", "  ")
}
