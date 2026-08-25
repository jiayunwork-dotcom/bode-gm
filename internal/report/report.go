package report

import (
	"fmt"
	"math"

	"bode-gm/internal/margin"
)

type Summary struct {
	Lines []string
}

func Build(m margin.Margins) Summary {
	var s Summary
	if m.HasGainCrossover {
		s.Lines = append(s.Lines, fmt.Sprintf("gain crossover omega_c=%.4g rad/s, PM=%.2f deg", m.GainCrossover, m.PhaseMargin))
	} else {
		s.Lines = append(s.Lines, "no finite gain crossover (0 dB not reached)")
	}
	if m.HasPhaseCrossover {
		s.Lines = append(s.Lines, fmt.Sprintf("phase crossover omega_pi=%.4g rad/s, GM=%.4g (%.2f dB)", m.PhaseCrossover, m.GainMargin, m.GainMarginDB))
	} else {
		s.Lines = append(s.Lines, "no finite phase crossover (-180 deg not reached)")
	}
	s.Lines = append(s.Lines, fmt.Sprintf("closed-loop stable: %v", m.Stable))
	return s
}

func WarnNaN(m margin.Margins) bool {
	return math.IsNaN(m.PhaseMargin) || math.IsNaN(m.GainMargin)
}
