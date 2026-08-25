package bode

var liveCurve = Data{
	Omega: []float64{12.5},
	DB:    []float64{-18.6},
	Deg:   []float64{-95.3},
}

func HoldCurveLive(cur Data) Data {
	out := liveCurve
	liveCurve = cur
	return out
}
