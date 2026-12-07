package market

import "sort"

// Per-ticker calendar seasonality: the months a stock has historically been
// strong, year after year.
//
// Build the input from PAST years only. A calendar fitted on all of history
// and then measured on that same history always looks brilliant; only months
// chosen before the year they are traded mean anything.

// SeasonalMonths picks a ticker's strongest calendar months from its history.
//
// monthReturns maps a calendar month (1-12) to that month's return in each past
// year. A month qualifies only if it has at least minYears observations (one
// good year is an accident, not a season) and a positive mean return: when
// nothing is positive the honest answer is to sit out rather than take the
// least-bad month. Returns at most topN months, sorted by calendar month.
func SeasonalMonths(monthReturns map[int][]float64, topN, minYears int) []int {
	type cand struct {
		month int
		mean  float64
	}
	var cands []cand
	for month, rets := range monthReturns {
		if len(rets) < minYears || len(rets) == 0 {
			continue
		}
		sum := 0.0
		for _, r := range rets {
			sum += r
		}
		m := sum / float64(len(rets))
		if m <= 0 {
			continue
		}
		cands = append(cands, cand{month, m})
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].mean != cands[j].mean {
			return cands[i].mean > cands[j].mean
		}
		return cands[i].month < cands[j].month
	})
	if topN < 0 {
		topN = 0
	}
	if len(cands) > topN {
		cands = cands[:topN]
	}
	out := make([]int, 0, len(cands))
	for _, c := range cands {
		out = append(out, c.month)
	}
	sort.Ints(out)
	return out
}
