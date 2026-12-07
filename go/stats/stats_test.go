package stats

import (
	"math"
	"math/rand"
	"testing"
)

func TestMean(t *testing.T) {
	if got := Mean([]float64{1, 2, 3, 4}); got != 2.5 {
		t.Errorf("Mean = %v, want 2.5", got)
	}
	if got := Mean(nil); got != 0 {
		t.Errorf("Mean(nil) = %v, want 0", got)
	}
}

// A series of pure noise must not look significant.
//
// The bound is 0.2 rather than 0.05 so the test says something about where the
// p-value actually lands, not merely that it cleared a threshold. It does not
// on its own reject an implementation that always returns a constant — a
// constant 0.5 satisfies this assertion. TestSignFlipPValue_Signal is what
// rules that out, by requiring p below 0.01 on a series that is plainly
// positive. The two tests only discriminate as a pair.
func TestSignFlipPValue_Noise(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	xs := make([]float64, 500)
	for i := range xs {
		xs[i] = rng.NormFloat64()
	}
	if p := SignFlipPValue(rng, xs, 2000); p < 0.2 {
		t.Errorf("noise gave p = %v, expected no significance", p)
	}
}

// A strongly positive series must be significant.
func TestSignFlipPValue_Signal(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	xs := make([]float64, 500)
	for i := range xs {
		xs[i] = 1.0 + 0.1*rng.NormFloat64()
	}
	if p := SignFlipPValue(rng, xs, 2000); p > 0.01 {
		t.Errorf("strong signal gave p = %v, expected significance", p)
	}
}

// Half the return in one day out of eleven means the edge is one lucky day.
func TestTopDayShare(t *testing.T) {
	xs := []float64{10, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}
	got := TopDayShare(xs, 1)
	if math.Abs(got-0.5) > 1e-9 {
		t.Errorf("TopDayShare = %v, want 0.5", got)
	}
}

func TestBlockBootstrapCI_BracketsTheMean(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	xs := make([]float64, 500)
	for i := range xs {
		xs[i] = 0.001 + 0.0005*rng.NormFloat64()
	}
	lo, hi := BlockBootstrapCI(rng, xs, 20, 2000)
	annual := 252 * 0.001
	if lo > annual || hi < annual {
		t.Errorf("CI [%v, %v] does not bracket %v", lo, hi, annual)
	}
	// Bound the width too, or a nonsense interval like (-1e9, 1e9) would also
	// "bracket" the mean and pass. The series is 500 draws of mean 0.001 and
	// sd 0.0005, so the annualised standard error is roughly
	// 252*0.0005/sqrt(500) ~= 0.0056. 0.10 is far looser than that true width
	// but still tight enough to fail a nonsense interval.
	if width := hi - lo; width > 0.10 {
		t.Errorf("CI width = %v, want < 0.10", width)
	}
}
