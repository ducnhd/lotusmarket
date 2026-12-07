// Package stats holds significance tests for strategy claims: a sign-flip
// permutation p-value, a block-bootstrap confidence interval, a concentration
// check that asks whether the whole edge lives in a handful of days, and a
// small OLS solver. Pure, stdlib only.
package stats

import (
	"math"
	"math/rand"
	"sort"
)

// Mean returns 0 for an empty slice rather than NaN, so a caller that forgot
// to check emptiness gets a harmless number instead of poisoning every
// downstream calculation silently.
func Mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	var s float64
	for _, x := range xs {
		s += x
	}
	return s / float64(len(xs))
}

// Sum of a slice.
func Sum(xs []float64) float64 {
	var s float64
	for _, x := range xs {
		s += x
	}
	return s
}

// SignFlipPValue tests H0: mean(xs) = 0 by randomly flipping the sign of each
// observation. One-sided: P(permuted mean >= actual mean).
func SignFlipPValue(rng *rand.Rand, xs []float64, iters int) float64 {
	if len(xs) == 0 {
		return 1
	}
	actual := Mean(xs)
	hits := 0
	for i := 0; i < iters; i++ {
		var s float64
		for _, x := range xs {
			if rng.Intn(2) == 0 {
				s += x
			} else {
				s -= x
			}
		}
		if s/float64(len(xs)) >= actual {
			hits++
		}
	}
	return (float64(hits) + 1) / (float64(iters) + 1)
}

// BlockBootstrapCI returns the 95% interval of the annualised mean using a
// moving-block bootstrap, which preserves short-range autocorrelation that an
// i.i.d. bootstrap would destroy.
func BlockBootstrapCI(rng *rand.Rand, xs []float64, blockLen, iters int) (lo, hi float64) {
	n := len(xs)
	if n <= blockLen || iters <= 0 {
		return 0, 0
	}
	nBlocks := (n + blockLen - 1) / blockLen
	out := make([]float64, iters)
	for i := 0; i < iters; i++ {
		var s float64
		count := 0
		for j := 0; j < nBlocks && count < n; j++ {
			start := rng.Intn(n - blockLen + 1)
			// count always reaches n by construction: nBlocks = ceil(n/blockLen)
			// provides enough capacity, and the count < n guards just stop the
			// last block short so we don't overshoot past index n-1.
			for k := 0; k < blockLen && count < n; k++ {
				s += xs[start+k]
				count++
			}
		}
		out[i] = 252.0 * s / float64(count)
	}
	sort.Float64s(out)
	return out[int(0.025*float64(iters))], out[int(0.975*float64(iters))]
}

// TopDayShare is the fraction of total return contributed by the k best days.
// Above 0.5 the edge is a few lucky sessions, not a strategy.
//
// A non-positive total returns 1: there is no edge to attribute, and reporting
// a small share would read as "well diversified" when the truth is that the
// strategy lost money. A losing strategy therefore fails a `share < 0.5`
// concentration gate instead of passing it.
//
// A non-positive k also returns 1, for the same reason: there is no "top k"
// to measure, so the fail-safe answer must read as maximally concentrated
// (and thus fail a concentration gate) rather than as diversified.
func TopDayShare(xs []float64, k int) float64 {
	total := Sum(xs)
	if total <= 0 || len(xs) == 0 || k <= 0 {
		return 1
	}
	sorted := append([]float64(nil), xs...)
	sort.Sort(sort.Reverse(sort.Float64Slice(sorted)))
	if k > len(sorted) {
		k = len(sorted)
	}
	return Sum(sorted[:k]) / total
}

// OLS solves y = Xb by the normal equations, with partial pivoting.
//
// Intended for a handful of predictors — a market
// return, a sector return, momentum, beta. It is not a general least-squares
// routine and makes no attempt to detect near-collinearity beyond refusing a
// pivot that has collapsed.
func OLS(x [][]float64, y []float64) ([]float64, bool) {
	if len(x) == 0 || len(x) != len(y) {
		return nil, false
	}
	k := len(x[0])
	if len(x) <= k {
		return nil, false
	}
	a := make([][]float64, k)
	for i := range a {
		a[i] = make([]float64, k+1)
	}
	for r := range x {
		if len(x[r]) != k {
			return nil, false
		}
		for i := 0; i < k; i++ {
			for j := 0; j < k; j++ {
				a[i][j] += x[r][i] * x[r][j]
			}
			a[i][k] += x[r][i] * y[r]
		}
	}
	for c := 0; c < k; c++ {
		p := c
		for r := c + 1; r < k; r++ {
			if math.Abs(a[r][c]) > math.Abs(a[p][c]) {
				p = r
			}
		}
		if math.Abs(a[p][c]) < 1e-12 {
			return nil, false
		}
		a[c], a[p] = a[p], a[c]
		for r := 0; r < k; r++ {
			if r == c {
				continue
			}
			f := a[r][c] / a[c][c]
			for j := c; j <= k; j++ {
				a[r][j] -= f * a[c][j]
			}
		}
	}
	out := make([]float64, k)
	for i := 0; i < k; i++ {
		out[i] = a[i][k] / a[i][i]
	}
	return out, true
}

// StdDev is the sample standard deviation.
func StdDev(xs []float64) float64 {
	if len(xs) < 2 {
		return 0
	}
	m := Mean(xs)
	var s float64
	for _, x := range xs {
		s += (x - m) * (x - m)
	}
	return math.Sqrt(s / float64(len(xs)-1))
}
