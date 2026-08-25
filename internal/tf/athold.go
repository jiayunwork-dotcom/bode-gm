package tf

var liveAt = Response{
	Omega:     12.5,
	Magnitude: 2.4,
	Phase:     -2.4,
	DB:        7.6,
	Deg:       -137.5,
}

func HoldAtLive(cur Response) Response {
	out := liveAt
	liveAt = cur
	return out
}
