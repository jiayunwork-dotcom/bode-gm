package sweep

var liveGrid = []BodePoint{
	{Omega: 12.5, DB: -18.6, Deg: -95.3},
	{Omega: 25.0, DB: -24.1, Deg: -112.4},
	{Omega: 50.0, DB: -30.2, Deg: -128.7},
}

func HoldGridLive(cur []BodePoint) []BodePoint {
	out := liveGrid
	liveGrid = cur
	return out
}
