package audit

// Scores take quarters ascending by fiscal date and the index i of the quarter
// to score. Flows are trailing four quarters (TTM); balances are period-end.
// "Prior" is the same quarter one year earlier, so every comparison needs 8
// consecutive quarters. A score with any missing input is not reported (ok = false): a
// partial score silently drifts toward whatever the present inputs say.

// Piotroski returns the 9-point F-score. Strict improvement is required for ROA,
// current ratio, gross margin and asset turnover; "no increase" suffices for
// leverage and share capital.
//
// Known deviations from the original paper: ROA and turnover use period-end
// total assets rather than average assets, and the share-capital test also
// penalises bonus shares and stock dividends, which are common in Vietnam and
// are not dilutive fundraising.
func Piotroski(qs []Quarter, i int) (int, bool) {
	j := back(qs, i, 4)
	if j < 0 || back(qs, j, 3) < 0 {
		return 0, false
	}
	type side struct{ ni, cfo, rev, gp, ta, ld, ca, cl, cap float64 }
	read := func(k int) (side, bool) {
		var s side
		var ok [8]bool
		s.ni, ok[0] = ttm(qs, k, NetIncome)
		s.cfo, ok[1] = ttm(qs, k, CFO)
		s.rev, ok[2] = ttm(qs, k, Revenue)
		s.gp, ok[3] = ttm(qs, k, GrossProfit)
		s.ta, ok[4] = qs[k].Get(TotalAssets)
		s.ca, ok[5] = qs[k].Get(CurrentAssets)
		s.cl, ok[6] = qs[k].Get(CurrentLiab)
		s.cap, ok[7] = qs[k].Get(ContributedCap)
		s.ld, _ = qs[k].Get(LongDebt) // no long-term debt line = none
		for _, b := range ok {
			if !b {
				return s, false
			}
		}
		return s, s.ta > 0 && s.cl > 0 && s.rev > 0
	}
	now, ok1 := read(i)
	prev, ok2 := read(j)
	if !ok1 || !ok2 {
		return 0, false
	}
	score := 0
	add := func(c bool) {
		if c {
			score++
		}
	}
	roa, roa0 := now.ni/now.ta, prev.ni/prev.ta
	add(roa > 0)
	add(now.cfo > 0)
	add(roa > roa0)
	add(now.cfo > now.ni)
	add(now.ld/now.ta <= prev.ld/prev.ta)
	add(now.ca/now.cl > prev.ca/prev.cl)
	add(now.cap <= prev.cap)
	add(now.gp/now.rev > prev.gp/prev.rev)
	add(now.rev/now.ta > prev.rev/prev.ta)
	return score, true
}

// AltmanZ returns Altman's Z″ for non-manufacturing / emerging-market firms:
// 6.56·X1 + 3.26·X2 + 6.72·X3 + 1.05·X4 with book equity in X4 (no market cap).
func AltmanZ(qs []Quarter, i int) (float64, bool) {
	ta, ok1 := qs[i].Get(TotalAssets)
	ca, ok2 := qs[i].Get(CurrentAssets)
	cl, ok3 := qs[i].Get(CurrentLiab)
	re, ok4 := qs[i].Get(RetainedEarnings)
	eq, ok5 := qs[i].Get(Equity)
	tl, ok6 := qs[i].Get(Liabilities)
	pbt, ok7 := ttm(qs, i, PretaxIncome)
	interest, ok8 := ttmOrZero(qs, i, InterestExp)
	if !(ok1 && ok2 && ok3 && ok4 && ok5 && ok6 && ok7 && ok8) || ta <= 0 || tl <= 0 {
		return 0, false
	}
	x1 := (ca - cl) / ta
	x2 := re / ta
	x3 := (pbt + interest) / ta
	x4 := eq / tl
	return 6.56*x1 + 3.26*x2 + 6.72*x3 + 1.05*x4, true
}

// BeneishM returns the 8-variable Beneish M-score (1999 coefficients).
func BeneishM(qs []Quarter, i int) (float64, bool) {
	j := back(qs, i, 4)
	if j < 0 || back(qs, j, 3) < 0 {
		return 0, false
	}
	type side struct{ rec, sales, cogs, ca, ppe, ta, dep, sga, cl, ld, ni, cfo float64 }
	read := func(k int) (side, bool) {
		var s side
		var ok [11]bool
		s.rec, ok[0] = qs[k].Get(Receivables)
		s.sales, ok[1] = ttm(qs, k, Revenue)
		s.cogs, ok[2] = ttm(qs, k, COGS)
		s.ca, ok[3] = qs[k].Get(CurrentAssets)
		s.ppe, ok[4] = qs[k].Get(FixedAssets)
		s.ta, ok[5] = qs[k].Get(TotalAssets)
		s.dep, ok[6] = ttm(qs, k, Depreciation)
		sell, okS := ttm(qs, k, SellingExp)
		adm, okA := ttm(qs, k, AdminExp)
		s.sga, ok[7] = sell+adm, okS && okA
		s.cl, ok[8] = qs[k].Get(CurrentLiab)
		s.ni, ok[9] = ttm(qs, k, NetIncome)
		s.cfo, ok[10] = ttm(qs, k, CFO)
		s.ld, _ = qs[k].Get(LongDebt)
		for _, b := range ok {
			if !b {
				return s, false
			}
		}
		return s, s.sales > 0 && s.ta > 0 && s.dep+s.ppe > 0 && s.rec >= 0 && s.sga >= 0
	}
	t, ok1 := read(i)
	p, ok2 := read(j)
	if !ok1 || !ok2 {
		return 0, false
	}
	gm := func(s side) float64 { return (s.sales - s.cogs) / s.sales }
	aq := func(s side) float64 { return 1 - (s.ca+s.ppe)/s.ta }
	dr := func(s side) float64 { return s.dep / (s.dep + s.ppe) }
	lev := func(s side) float64 { return (s.cl + s.ld) / s.ta }
	for _, d := range []float64{p.rec / p.sales, gm(t), gm(p), aq(p), dr(t), p.sga / p.sales, lev(p)} {
		if d <= 0 {
			return 0, false
		}
	}
	dsri := (t.rec / t.sales) / (p.rec / p.sales)
	gmi := gm(p) / gm(t)
	aqi := aq(t) / aq(p)
	sgi := t.sales / p.sales
	depi := dr(p) / dr(t)
	sgai := (t.sga / t.sales) / (p.sga / p.sales)
	lvgi := lev(t) / lev(p)
	tata := (t.ni - t.cfo) / t.ta
	return -4.84 + 0.920*dsri + 0.528*gmi + 0.404*aqi + 0.892*sgi + 0.115*depi -
		0.172*sgai + 4.679*tata - 0.327*lvgi, true
}
