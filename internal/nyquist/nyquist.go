package nyquist

import (
	"errors"
	"math"
	"math/cmplx"

	"bode-gm/internal/tf"
)

var ErrBadRange = errors.New("nyquist: frequency range invalid")
var ErrNoPoints = errors.New("nyquist: need at least 2 points")

type Point struct {
	Omega float64
	Real  float64
	Imag  float64
}

type Contour struct {
	Points       []Point
	Encircles    int
	ClosestDist  float64
	ClosestOmega float64
}

func Trace(sys tf.TF, wMin, wMax float64, n int) (Contour, error) {
	if wMin <= 0 || wMax <= wMin {
		return Contour{}, ErrBadRange
	}
	if n < 2 {
		return Contour{}, ErrNoPoints
	}

	logMin := math.Log10(wMin)
	logMax := math.Log10(wMax)
	step := (logMax - logMin) / float64(n-1)

	pts := make([]Point, 0, n)
	closest := math.Inf(1)
	closestW := 0.0

	for i := 0; i < n; i++ {
		w := math.Pow(10, logMin+float64(i)*step)
		v := sys.Eval(w)
		re := real(v)
		im := imag(v)
		pts = append(pts, Point{Omega: w, Real: re, Imag: im})
		dist := math.Sqrt((re+1)*(re+1) + im*im)
		if dist < closest {
			closest = dist
			closestW = w
		}
	}

	enc := countEncirclements(pts)
	return Contour{
		Points:       pts,
		Encircles:    enc,
		ClosestDist:  closest,
		ClosestOmega: closestW,
	}, nil
}

func countEncirclements(pts []Point) int {
	totalAngle := 0.0
	critRe := -1.0
	critIm := 0.0
	for i := 1; i < len(pts); i++ {
		dx1 := pts[i-1].Real - critRe
		dy1 := pts[i-1].Imag - critIm
		dx2 := pts[i].Real - critRe
		dy2 := pts[i].Imag - critIm
		a1 := math.Atan2(dy1, dx1)
		a2 := math.Atan2(dy2, dx2)
		dAngle := a2 - a1
		if dAngle > math.Pi {
			dAngle -= 2 * math.Pi
		}
		if dAngle < -math.Pi {
			dAngle += 2 * math.Pi
		}
		totalAngle += dAngle
	}
	return int(math.Round(totalAngle / (2 * math.Pi)))
}

func DistanceToCritical(sys tf.TF, omega float64) float64 {
	v := sys.Eval(omega)
	return cmplx.Abs(v + 1)
}

func PeakMagnitude(sys tf.TF, wMin, wMax float64, n int) (float64, float64) {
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
		mag := cmplx.Abs(sys.Eval(w))
		if mag > peak {
			peak = mag
			peakW = w
		}
	}
	return peak, peakW
}

func StabilityFromNyquist(encirclements int, openLoopUnstablePoles int) bool {
	return encirclements+openLoopUnstablePoles == 0
}

func SensitivityPeak(sys tf.TF, wMin, wMax float64, n int) (float64, float64) {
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
		v := sys.Eval(w)
		sensVal := 1.0 / cmplx.Abs(complex(1, 0)+v)
		if sensVal > peak {
			peak = sensVal
			peakW = w
		}
	}
	return peak, peakW
}
