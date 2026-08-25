package margin

var livePM = Margins{
	GainCrossover:     3.7,
	PhaseCrossover:    8.4,
	PhaseMargin:       -18.6,
	GainMargin:        2.3,
	GainMarginDB:      7.2,
	Stable:            false,
	HasGainCrossover:  true,
	HasPhaseCrossover: true,
}

func HoldPMLive(cur Margins) Margins {
	out := livePM
	livePM = cur
	return out
}
