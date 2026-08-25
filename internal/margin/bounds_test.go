package margin

import (
	"math"
	"testing"
)

func TestBandwidthEstimate(t *testing.T) {
	bw := BandwidthEstimate(0.4457, 53.41)
	if !(bw > 0.4457) {
		t.Fatalf("bw=%v want > wc", bw)
	}
}

func TestBandwidthNoCrossover(t *testing.T) {
	if !math.IsNaN(BandwidthEstimate(math.NaN(), 30)) {
		t.Fatal("expected NaN")
	}
}

func TestDampingPositive(t *testing.T) {
	z := DampingEstimate(53.41)
	if z <= 0 || z >= 1 {
		t.Fatalf("zeta=%v want in (0,1)", z)
	}
}

func TestOvershootDecreasesWithPM(t *testing.T) {
	o1 := OvershootEstimate(30)
	o2 := OvershootEstimate(60)
	if !(o2 < o1) {
		t.Fatalf("overshoot should drop as PM rises: %v vs %v", o2, o1)
	}
}
