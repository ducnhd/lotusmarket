package portfolio

import (
	"math"
	"sort"
)

// Kelly-style position sizing: same picks, bet size proportional to edge.
// Weights follow relative Kelly f_i = μ_i/σ_i² computed from each stock's own
// trailing daily log-returns. Deterministic, no fitted parameters, no
// lookahead. Normalized to fully invested, with a per-position cap so one hot
// stock cannot dominate.

const (
	// DefaultKellyWindow is the number of trailing closes used for μ and σ².
	DefaultKellyWindow = 90
	// DefaultKellyMaxWeight is the per-position cap after normalization.
	DefaultKellyMaxWeight = 0.35

	kellyMinReturns = 30   // fewer returns than this: no estimate for the ticker
	kellySigmaFloor = 1e-4 // stops a near-constant series from swallowing the book
)

// TopNByScore returns the n highest-scoring tickers, ties broken by ticker.
func TopNByScore(scores map[string]float64, n int) []string {
	keys := make([]string, 0, len(scores))
	for k := range scores {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if scores[keys[i]] == scores[keys[j]] {
			return keys[i] < keys[j]
		}
		return scores[keys[i]] > scores[keys[j]]
	})
	if n < 0 {
		n = 0
	}
	if n > len(keys) {
		n = len(keys)
	}
	return keys[:n]
}

// KellyWeights sizes picks by relative Kelly fraction from trailing closes.
//
// closes maps ticker to daily closes, oldest first. window is the number of
// trailing closes used (DefaultKellyWindow if <= 1); maxWeight is the
// per-position cap (DefaultKellyMaxWeight if <= 0). A ticker with too little
// history or a non-positive edge gets weight 0. If no pick has a positive
// edge, every pick gets equal weight. With few picks the cap relaxes to the
// equal share so weights can still sum to 1.
func KellyWeights(closes map[string][]float64, picks []string, window int, maxWeight float64) map[string]float64 {
	if len(picks) == 0 {
		return map[string]float64{}
	}
	if window <= 1 {
		window = DefaultKellyWindow
	}
	if maxWeight <= 0 {
		maxWeight = DefaultKellyMaxWeight
	}
	f := make(map[string]float64, len(picks))
	total := 0.0
	for _, t := range picks {
		c := closes[t]
		if len(c) < window {
			continue
		}
		rets := logReturns(c[len(c)-window:])
		if len(rets) < kellyMinReturns {
			continue
		}
		mu, sd := meanOf(rets), sampleStd(rets)
		if sd < kellySigmaFloor {
			sd = kellySigmaFloor
		}
		if k := mu / (sd * sd); k > 0 {
			f[t] = k
			total += k
		}
	}
	out := make(map[string]float64, len(picks))
	if total <= 0 {
		w := 1.0 / float64(len(picks))
		for _, t := range picks {
			out[t] = w
		}
		return out
	}
	for t, k := range f {
		out[t] = k / total
	}
	capW := maxWeight
	if eq := 1.0 / float64(len(picks)); eq > capW {
		capW = eq
	}
	// Cap and redistribute the excess pro-rata among names below the cap,
	// until stable.
	for iter := 0; iter < 8; iter++ {
		excess, below, belowN := 0.0, 0.0, 0
		for t, w := range out {
			if w > capW+1e-12 {
				excess += w - capW
				out[t] = capW
			} else if w < capW-1e-12 {
				below += w
				belowN++
			}
		}
		if excess <= 1e-12 {
			break
		}
		if belowN == 0 {
			add := excess / float64(len(out))
			for t := range out {
				out[t] += add
			}
			break
		}
		for t, w := range out {
			if w < capW-1e-12 {
				if below > 0 {
					out[t] = w + excess*(w/below)
				} else {
					out[t] = w + excess/float64(belowN)
				}
			}
		}
	}
	return out
}

func logReturns(closes []float64) []float64 {
	if len(closes) < 2 {
		return nil
	}
	rets := make([]float64, 0, len(closes)-1)
	for i := 1; i < len(closes); i++ {
		if closes[i-1] > 0 && closes[i] > 0 {
			rets = append(rets, math.Log(closes[i]/closes[i-1]))
		}
	}
	return rets
}

func meanOf(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := 0.0
	for _, x := range xs {
		s += x
	}
	return s / float64(len(xs))
}

func sampleStd(xs []float64) float64 {
	if len(xs) < 2 {
		return 0
	}
	m := meanOf(xs)
	v := 0.0
	for _, x := range xs {
		v += (x - m) * (x - m)
	}
	return math.Sqrt(v / float64(len(xs)-1))
}
