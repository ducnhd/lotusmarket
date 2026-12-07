package portfolio

import (
	"math"
	"reflect"
	"testing"
)

// genNoisy: deterministic zig-zag noise of amplitude noise around drift.
func genNoisy(n int, drift, noise float64) []float64 {
	out := make([]float64, n)
	px := 100.0
	for i := range out {
		out[i] = px
		if i%2 == 0 {
			px *= 1 + drift + noise
		} else {
			px *= (1 + drift) / (1 + noise)
		}
	}
	return out
}

func genSeries(n int, drift float64) []float64 {
	out := make([]float64, n)
	px := 100.0
	for i := range out {
		out[i] = px
		px *= 1 + drift
	}
	return out
}

func TestKellyWeightsFavorHighEdge(t *testing.T) {
	hist := map[string][]float64{
		"CALM": genNoisy(200, 0.004, 0.005), // strong drift, low noise → high μ/σ²
		"WILD": genNoisy(200, 0.004, 0.030), // same drift, 6x noise → lower μ/σ²
		"FLAT": genNoisy(200, 0.0002, 0.010),
	}
	w := KellyWeights(hist, []string{"CALM", "WILD", "FLAT"}, 0, 0)
	if !(w["CALM"] >= w["WILD"]) {
		t.Errorf("expected CALM >= WILD, got CALM=%.3f WILD=%.3f", w["CALM"], w["WILD"])
	}
	sum := 0.0
	for tk, v := range w {
		if v > DefaultKellyMaxWeight+1e-9 && v > 1.0/3+1e-9 {
			t.Errorf("%s weight %.3f exceeds cap", tk, v)
		}
		sum += v
	}
	if math.Abs(sum-1) > 1e-6 {
		t.Errorf("weights sum %.4f, want 1", sum)
	}
}

func TestKellyWeightsCapHolds(t *testing.T) {
	hist := map[string][]float64{}
	picks := []string{"A", "B", "C", "D", "E"}
	for i, p := range picks {
		hist[p] = genNoisy(200, 0.001*float64(i+1), 0.01)
	}
	w := KellyWeights(hist, picks, 90, 0.35)
	sum := 0.0
	for tk, v := range w {
		if v > 0.35+1e-9 {
			t.Errorf("%s weight %.4f exceeds 0.35", tk, v)
		}
		sum += v
	}
	if math.Abs(sum-1) > 1e-6 {
		t.Errorf("weights sum %.4f, want 1", sum)
	}
}

func TestKellyWeightsFallbackEqualWhenNoEdge(t *testing.T) {
	hist := map[string][]float64{
		"DOWNA": genSeries(200, -0.005),
		"DOWNB": genSeries(200, -0.003),
	}
	w := KellyWeights(hist, []string{"DOWNA", "DOWNB"}, 0, 0)
	if math.Abs(w["DOWNA"]-0.5) > 1e-9 || math.Abs(w["DOWNB"]-0.5) > 1e-9 {
		t.Errorf("expected equal-weight fallback, got %v", w)
	}
}

func TestKellyWeightsEmpty(t *testing.T) {
	if w := KellyWeights(nil, nil, 0, 0); len(w) != 0 {
		t.Errorf("got %v, want empty", w)
	}
}

func TestTopNByScore(t *testing.T) {
	scores := map[string]float64{"AAA": 1, "BBB": 3, "CCC": 3, "DDD": 2}
	cases := []struct {
		n    int
		want []string
	}{
		{2, []string{"BBB", "CCC"}},
		{3, []string{"BBB", "CCC", "DDD"}},
		{10, []string{"BBB", "CCC", "DDD", "AAA"}},
		{0, []string{}},
	}
	for _, c := range cases {
		if got := TopNByScore(scores, c.n); !reflect.DeepEqual(got, c.want) {
			t.Errorf("n=%d: got %v, want %v", c.n, got, c.want)
		}
	}
}
