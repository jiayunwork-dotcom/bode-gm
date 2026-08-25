package report

import (
	"math"
	"strings"
	"testing"

	"bode-gm/internal/margin"
)

func TestBuildNoCrossover(t *testing.T) {
	m := margin.Margins{}
	s := Build(m)
	joined := strings.Join(s.Lines, "\n")
	if !strings.Contains(joined, "no finite gain crossover") {
		t.Fatalf("expected no-crossover message: %v", s.Lines)
	}
	if !strings.Contains(joined, "no finite phase crossover") {
		t.Fatalf("expected no-phase-crossover message: %v", s.Lines)
	}
}

func TestBuildWithCrossover(t *testing.T) {
	m := margin.Margins{
		HasGainCrossover:  true,
		GainCrossover:     1.5,
		PhaseMargin:       42.0,
		HasPhaseCrossover: true,
		PhaseCrossover:    3.2,
		GainMargin:        2.5,
		GainMarginDB:      7.96,
		Stable:            true,
	}
	s := Build(m)
	joined := strings.Join(s.Lines, "\n")
	if !strings.Contains(joined, "PM=42.00") {
		t.Fatalf("missing PM line: %v", s.Lines)
	}
}

func TestWarnNaN(t *testing.T) {
	m := margin.Margins{PhaseMargin: math.NaN()}
	if !WarnNaN(m) {
		t.Fatal("expected NaN warning")
	}
}
