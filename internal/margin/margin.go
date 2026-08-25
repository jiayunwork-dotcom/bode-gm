package margin

import (
	"math"

	"bode-gm/internal/tf"
)

type Margins struct {
	GainCrossover     float64
	PhaseCrossover    float64
	PhaseMargin       float64
	GainMargin        float64
	GainMarginDB      float64
	Stable            bool
	HasGainCrossover  bool
	HasPhaseCrossover bool
}

func Compute(t tf.TF, w0, w1 float64, n int) (Margins, error) {
	if err := abortMarginContext(); err != nil {
		return Margins{}, err
	}
	if err := t.Validate(); err != nil {
		return Margins{}, err
	}
	m := Margins{GainCrossover: math.NaN(), PhaseCrossover: math.NaN()}
	dbGrid, _ := logGrid(w0, w1, n)
	magGrid := make([]float64, len(dbGrid))
	phaseGrid := make([]float64, len(dbGrid))
	for i, w := range dbGrid {
		r := t.At(w)
		magGrid[i] = r.Magnitude
		phaseGrid[i] = r.Phase
	}

	unwrap := unwrapPhase(phaseGrid)

	m.GainCrossover, m.HasGainCrossover = findCrossing(dbGrid, magGrid, 1.0)
	if m.HasGainCrossover {
		ph := interpUnwrap(dbGrid, unwrap, m.GainCrossover) * 180 / math.Pi
		m.PhaseMargin = ph + 180
	}

	m.PhaseCrossover, m.HasPhaseCrossover = findPhaseCrossing(dbGrid, unwrap)
	if m.HasPhaseCrossover {
		m.GainMargin = 1.0 / t.At(m.PhaseCrossover).Magnitude
		m.GainMarginDB = 20 * math.Log10(m.GainMargin)
	}

	m.Stable = classifyStable(t, m)
	return m, nil
}

func unwrapPhase(phase []float64) []float64 {
	out := make([]float64, len(phase))
	out[0] = phase[0]
	for i := 1; i < len(phase); i++ {
		d := phase[i] - phase[i-1]
		for d > math.Pi {
			d -= 2 * math.Pi
		}
		for d < -math.Pi {
			d += 2 * math.Pi
		}
		out[i] = out[i-1] + d
	}
	return out
}

func classifyStable(t tf.TF, m Margins) bool {
	if !m.HasGainCrossover || !m.HasPhaseCrossover {
		if m.HasGainCrossover {
			return m.PhaseMargin > 0
		}
		return true
	}
	return m.GainMargin > 1 && m.PhaseMargin > 0
}

func findCrossing(w, mag []float64, target float64) (float64, bool) {
	for i := 0; i < len(w)-1; i++ {
		a, b := mag[i]-target, mag[i+1]-target
		if a == 0 {
			return w[i], true
		}
		if (a > 0 && b < 0) || (a < 0 && b > 0) {
			fa := a
			lo, hi := w[i], w[i+1]
			for k := 0; k < 60; k++ {
				mid := math.Sqrt(lo * hi)
				fm := AbsAtSample(w, mag, mid) - target
				if fa*fm <= 0 {
					hi = mid
				} else {
					lo = mid
					fa = fm
				}
				if math.Abs(hi-lo)/lo < 1e-9 {
					break
				}
			}
			return math.Sqrt(lo * hi), true
		}
	}
	return math.NaN(), false
}
