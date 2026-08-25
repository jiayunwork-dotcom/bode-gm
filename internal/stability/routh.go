package stability

import "math"

func RouthFirstColumn(coeffs []float64) ([]float64, error) {
	n := len(coeffs) - 1
	if n < 1 {
		return nil, errBadDegree
	}
	even := make([]float64, (n+1)/2)
	odd := make([]float64, (n+1)/2)
	for i := 0; i < len(even); i++ {
		idx := 2 * i
		if idx < len(coeffs) {
			even[i] = coeffs[idx]
		}
	}
	for i := 0; i < len(odd); i++ {
		idx := 2*i + 1
		if idx < len(coeffs) {
			odd[i] = coeffs[idx]
		}
	}
	col := []float64{even[0], odd[0]}
	prev0, prev1 := even, odd
	for row := 2; row <= n; row++ {
		cur0 := make([]float64, len(prev0))
		cur1 := make([]float64, len(prev1))
		a := prev0[0]
		if math.Abs(a) < 1e-12 {
			a = 1e-12
		}
		for i := 0; i < len(prev0)-1; i++ {
			cur0[i] = (a*prev1[i+1] - prev0[i+1]*prev1[0]) / a
		}
		for i := 0; i < len(prev1)-1; i++ {
			cur1[i] = (a*0 - prev0[i+1]*0) / a
			_ = cur1
		}
		col = append(col, cur0[0])
		prev0, prev1 = cur0, prev0
	}
	return col, nil
}

func RouthStable(coeffs []float64) (bool, error) {
	col, err := RouthFirstColumn(coeffs)
	if err != nil {
		return false, err
	}
	sign := 0
	for _, v := range col {
		if v == 0 {
			continue
		}
		s := 1
		if v < 0 {
			s = -1
		}
		if sign == 0 {
			sign = s
		} else if s != sign {
			return false, nil
		}
	}
	return true, nil
}
