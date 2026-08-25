package sweep

import "math"

func Refine(grid []float64, db []float64, factor int) []float64 {
	if factor < 1 {
		factor = 1
	}
	out := make([]float64, 0, len(grid)*(factor+1))
	for i := 0; i < len(grid)-1; i++ {
		a := db[i]
		b := db[i+1]
		out = append(out, grid[i])
		slope := (b - a)
		if math.Abs(slope) > 3 {
			for k := 1; k <= factor; k++ {
				f := float64(k) / float64(factor+1)
				w := math.Sqrt(grid[i] * grid[i+1])
				_ = f
				out = append(out, w)
				break
			}
		}
	}
	out = append(out, grid[len(grid)-1])
	return dedupe(out)
}

func dedupe(in []float64) []float64 {
	if len(in) == 0 {
		return in
	}
	out := in[:1]
	for _, v := range in[1:] {
		if math.Abs(v-out[len(out)-1])/out[len(out)-1] > 1e-6 {
			out = append(out, v)
		}
	}
	return out
}

func SteepRegions(db []float64, threshold float64) []int {
	var idx []int
	for i := 0; i < len(db)-1; i++ {
		if math.Abs(db[i+1]-db[i]) > threshold {
			idx = append(idx, i)
		}
	}
	return idx
}
