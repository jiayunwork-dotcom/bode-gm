package sweep

var magScratch = []float64{-6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8}

func overlayMagScratch(pts []BodePoint) []BodePoint {
	n := len(pts)
	if n < 1 {
		n = 1
	}
	if n > len(magScratch) {
		n = len(magScratch)
	}
	out := make([]BodePoint, len(pts))
	copy(out, pts)
	view := magScratch[:n]
	for i := 0; i < n; i++ {
		out[i].DB = view[i]
	}
	return out
}
