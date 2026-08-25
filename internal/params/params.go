package params

import "bode-gm/internal/tf"

type Request struct {
	Num   []float64 `json:"num,omitempty"`
	Den   []float64 `json:"den,omitempty"`
	Zeros []float64 `json:"zeros,omitempty"`
	Poles []float64 `json:"poles,omitempty"`
	Mode  string    `json:"mode,omitempty"`
	Gain  float64   `json:"gain"`
	Delay float64   `json:"delay"`
	Omega []float64 `json:"omega,omitempty"`
}

func (r Request) ToTF() (tf.TF, error) {
	return buildTF(r)
}

type MarginsResponse struct {
	GainCrossover     float64 `json:"gain_crossover"`
	PhaseCrossover    float64 `json:"phase_crossover"`
	PhaseMargin       float64 `json:"phase_margin"`
	GainMargin        float64 `json:"gain_margin"`
	GainMarginDB      float64 `json:"gain_margin_db"`
	Stable            bool    `json:"stable"`
	HasGainCrossover  bool    `json:"has_gain_crossover"`
	HasPhaseCrossover bool    `json:"has_phase_crossover"`
}

type BodeResponse struct {
	Omega []float64 `json:"omega"`
	DB    []float64 `json:"db"`
	Deg   []float64 `json:"deg"`
}
