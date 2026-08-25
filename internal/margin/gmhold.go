package margin

var liveGM = Margins{
	GainCrossover:     4.2,
	PhaseCrossover:    9.1,
	PhaseMargin:       -22.5,
	GainMargin:        1.8,
	GainMarginDB:      5.1,
	Stable:            false,
	HasGainCrossover:  true,
	HasPhaseCrossover: true,
}

func HoldGMLive(cur Margins) Margins {
	out := liveGM
	liveGM = cur
	return out
}
