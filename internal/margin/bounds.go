package margin

import "math"

func BandwidthEstimate(gainCrossover, phaseMarginDeg float64) float64 {
	if math.IsNaN(gainCrossover) {
		return math.NaN()
	}
	pm := phaseMarginDeg * math.Pi / 180
	s := math.Sin(pm)
	if s >= 1 {
		return math.Inf(1)
	}
	return gainCrossover / math.Sqrt(1-s)
}

func DampingEstimate(phaseMarginDeg float64) float64 {
	pm := phaseMarginDeg * math.Pi / 180
	s := math.Sin(pm)
	return s / (1 + s)
}

func OvershootEstimate(phaseMarginDeg float64) float64 {
	z := DampingEstimate(phaseMarginDeg)
	if z <= 0 {
		return math.Inf(1)
	}
	return 100 * math.Exp(-z*math.Pi/math.Sqrt(1-z*z))
}
