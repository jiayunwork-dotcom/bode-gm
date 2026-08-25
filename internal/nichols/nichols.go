package nichols

import (
	"errors"
	"math"
	"math/cmplx"

	"bode-gm/internal/tf"
)

var ErrBadRange = errors.New("nichols: frequency range invalid")
var ErrNoPoints = errors.New("nichols: need at least 2 points")

type Point struct {
	Omega    float64
	PhaseDeg float64
	MagDB    float64
}

type Chart struct {
	Points       []Point
	PeakDB       float64
	PeakOmega    float64
	BandwidthDB  float64
	BandwidthHz  float64
}

func Compute(sys tf.TF, wMin, wMax float64, n int) (Chart, error) {
	if wMin <= 0 || wMax <= wMin {
		return Chart{}, ErrBadRange
	}
	if n < 2 {
		return Chart{}, ErrNoPoints
	}

	logMin := math.Log10(wMin)
	logMax := math.Log10(wMax)
	step := (logMax - logMin) / float64(n-1)

	pts := make([]Point, 0, n)
	peakDB := -math.MaxFloat64
	peakW := wMin
	bwFound := false
	bwHz := 0.0

	for i := 0; i < n; i++ {
		w := math.Pow(10, logMin+float64(i)*step)
		v := sys.Eval(w)
		mag := cmplx.Abs(v)
		phase := cmplx.Phase(v) * 180 / math.Pi
		db := 20 * math.Log10(mag)
		pts = append(pts, Point{Omega: w, PhaseDeg: phase, MagDB: db})
		if db > peakDB {
			peakDB = db
			peakW = w
		}
		if !bwFound && db < -3 && i > 0 {
			bwFound = true
			bwHz = w / (2 * math.Pi)
		}
	}

	return Chart{
		Points:       pts,
		PeakDB:       peakDB,
		PeakOmega:    peakW,
		BandwidthDB:  -3,
		BandwidthHz:  bwHz,
	}, nil
}

func ClosedLoopMagnitude(sys tf.TF, omega float64) float64 {
	v := sys.Eval(omega)
	cl := v / (complex(1, 0) + v)
	return cmplx.Abs(cl)
}

func ClosedLoopPhase(sys tf.TF, omega float64) float64 {
	v := sys.Eval(omega)
	cl := v / (complex(1, 0) + v)
	return cmplx.Phase(cl) * 180 / math.Pi
}

func MContour(m float64, nPoints int) []Point {
	if nPoints <= 0 {
		nPoints = 100
	}
	if m <= 0 || m == 1 {
		return nil
	}
	pts := make([]Point, 0, nPoints)
	for i := 0; i < nPoints; i++ {
		theta := float64(i) / float64(nPoints-1) * 2 * math.Pi
		r := m / math.Abs(m*m-1)
		cx := -m*m/(m*m-1) + r*math.Cos(theta)
		cy := r * math.Sin(theta)
		mag := math.Sqrt(cx*cx + cy*cy)
		phase := math.Atan2(cy, cx) * 180 / math.Pi
		db := 20 * math.Log10(mag)
		pts = append(pts, Point{Omega: 0, PhaseDeg: phase, MagDB: db})
	}
	return pts
}

func NContour(n float64, nPoints int) []Point {
	if nPoints <= 0 {
		nPoints = 100
	}
	tanN := math.Tan(n * math.Pi / 180)
	if math.Abs(tanN) < 1e-12 {
		return nil
	}
	pts := make([]Point, 0, nPoints)
	r := 1.0 / (2.0 * math.Abs(tanN))
	for i := 0; i < nPoints; i++ {
		theta := float64(i) / float64(nPoints-1) * 2 * math.Pi
		cx := -0.5 + r*math.Cos(theta)
		cy := 1.0/(2.0*tanN) + r*math.Sin(theta)
		mag := math.Sqrt(cx*cx + cy*cy)
		phase := math.Atan2(cy, cx) * 180 / math.Pi
		db := 20 * math.Log10(mag)
		pts = append(pts, Point{Omega: 0, PhaseDeg: phase, MagDB: db})
	}
	return pts
}

func ResonantPeak(sys tf.TF, wMin, wMax float64, n int) (float64, float64) {
	if n <= 0 {
		n = 200
	}
	logMin := math.Log10(wMin)
	logMax := math.Log10(wMax)
	step := (logMax - logMin) / float64(n-1)
	peak := 0.0
	peakW := wMin
	for i := 0; i < n; i++ {
		w := math.Pow(10, logMin+float64(i)*step)
		m := ClosedLoopMagnitude(sys, w)
		if m > peak {
			peak = m
			peakW = w
		}
	}
	return 20 * math.Log10(peak), peakW
}
