package audit

import (
	"math"
	"testing"
	"time"
)

func TestChecksFlatAllPass(t *testing.T) {
	qs := series(8, nil)
	for _, c := range []Check{
		checkCFOvsNI(qs, 7), checkAccruals(qs, 7), checkReceivables(qs, 7),
		checkInventory(qs, 7), checkFScore(qs, 7), checkAltman(qs, 7),
		checkDebtToEquity(qs, 7), checkInterestCover(qs, 7), checkBeneish(qs, 7),
	} {
		if c.Status != Pass {
			t.Errorf("%s: status %s (%s), want PASS", c.ID, c.Status, c.Detail)
		}
	}
}

func TestChecksFlag(t *testing.T) {
	cases := []struct {
		name  string
		mod   func(k int, it map[ItemKey]float64)
		check func([]Quarter, int) Check
	}{
		{"cash far below profit", func(k int, it map[ItemKey]float64) {
			if k == 7 {
				it[CFO] = -100
			}
		}, checkCFOvsNI},
		{"accruals above 10%", func(k int, it map[ItemKey]float64) {
			if k == 7 {
				it[CFO] = -100
			}
		}, checkAccruals},
		{"receivables outgrow sales", func(k int, it map[ItemKey]float64) {
			if k == 7 {
				it[Receivables] = 80
			}
		}, checkReceivables},
		{"inventory outgrows COGS", func(k int, it map[ItemKey]float64) {
			if k == 7 {
				it[Inventory] = 130
			}
		}, checkInventory},
		{"debt 4x equity", func(k int, it map[ItemKey]float64) {
			if k == 7 {
				it[Equity] = 50
			}
		}, checkDebtToEquity},
		{"negative equity", func(k int, it map[ItemKey]float64) {
			if k == 7 {
				it[Equity] = -10
			}
		}, checkDebtToEquity},
		{"interest barely covered", func(k int, it map[ItemKey]float64) {
			it[InterestExp] = 30
			it[PretaxIncome] = 5
		}, checkInterestCover},
		{"distress zone", func(k int, it map[ItemKey]float64) {
			it[CurrentAssets] = 150
			it[RetainedEarnings] = -300
			it[PretaxIncome] = 0
			it[Equity] = 100
			it[Liabilities] = 900
		}, checkAltman},
		{"weak F-score", func(k int, it map[ItemKey]float64) {
			if k >= 4 {
				it[NetIncome] = -10
				it[CFO] = -20
				it[ContributedCap] = 400
			}
		}, checkFScore},
		{"manipulation pattern", func(k int, it map[ItemKey]float64) {
			if k == 7 {
				it[Receivables] = 150
			}
		}, checkBeneish},
	}
	for _, c := range cases {
		got := c.check(series(8, c.mod), 7)
		if got.Status != Flag {
			t.Errorf("%s: %s status %s (%s), want FLAG", c.name, got.ID, got.Status, got.Detail)
		}
	}
}

func TestChecksNoData(t *testing.T) {
	qs := series(4, nil) // no year-ago quarter
	for _, c := range []Check{checkAccruals(qs, 3), checkReceivables(qs, 3),
		checkInventory(qs, 3), checkFScore(qs, 3), checkBeneish(qs, 3)} {
		if c.Status != NoData {
			t.Errorf("%s: status %s, want NO_DATA", c.ID, c.Status)
		}
	}
	loss := series(4, func(k int, it map[ItemKey]float64) { it[NetIncome] = -5 })
	if c := checkCFOvsNI(loss, 3); c.Status != NoData {
		t.Errorf("loss-making cfo_ni: %s, want NO_DATA", c.Status)
	}
}

func TestInterestCoverNoDebtPasses(t *testing.T) {
	qs := series(4, func(k int, it map[ItemKey]float64) {
		delete(it, InterestExp)
		delete(it, ShortDebt)
		delete(it, LongDebt)
	})
	if c := checkInterestCover(qs, 3); c.Status != Pass {
		t.Fatalf("no interest expense and no debt: %s, want PASS", c.Status)
	}
}

func TestInterestCoverDebtButNoInterestLine(t *testing.T) {
	qs := series(4, func(k int, it map[ItemKey]float64) { delete(it, InterestExp) })
	if c := checkInterestCover(qs, 3); c.Status != NoData {
		t.Fatalf("debt but no interest line: %s, want NO_DATA", c.Status)
	}
}

func TestJudgedNaNIsNoData(t *testing.T) {
	c := newCheck("x", GroupHealth, "x", "x").judged(true, math.NaN(), "d")
	if c.Status != NoData || c.Value != nil {
		t.Fatalf("NaN judged: %s %v, want NO_DATA nil", c.Status, c.Value)
	}
	if c := newCheck("x", GroupHealth, "x", "x").judged(false, math.Inf(1), "d"); c.Status != NoData {
		t.Fatalf("Inf judged: %s, want NO_DATA", c.Status)
	}
}

func TestRevisionFromZeroFlags(t *testing.T) {
	qs := series(8, nil)
	c := Company{Ticker: "X", Form: FormNonFinance, Quarters: qs,
		RevisionsTrackedSince: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		Revisions:             []Revision{{FiscalDate: qs[6].FiscalDate, Key: CFO, Old: 0, New: 40}}}
	if got := checkRevisions(c, 7); got.Status != Flag {
		t.Fatalf("revision from zero: %s, want FLAG", got.Status)
	}
}

func TestRevisionCheck(t *testing.T) {
	qs := series(8, nil)
	c := Company{Ticker: "X", Form: FormNonFinance, Quarters: qs,
		RevisionsTrackedSince: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)}
	if got := checkRevisions(c, 7); got.Status != Pass {
		t.Fatalf("no revisions: %s, want PASS", got.Status)
	}
	c.Revisions = []Revision{{FiscalDate: qs[6].FiscalDate, Key: NetIncome, Old: 36, New: 30,
		SeenAt: time.Date(2025, 11, 20, 0, 0, 0, 0, time.UTC)}}
	if got := checkRevisions(c, 7); got.Status != Flag {
		t.Fatalf("NI cut 17%%: %s, want FLAG", got.Status)
	}
	c.Revisions = []Revision{{FiscalDate: qs[6].FiscalDate, Key: Inventory, Old: 100, New: 50}}
	if got := checkRevisions(c, 7); got.Status != Pass {
		t.Fatalf("non-core revision: %s, want PASS", got.Status)
	}
	c.Revisions = []Revision{{FiscalDate: qs[6].FiscalDate, Key: Revenue, Old: 250, New: 255}}
	if got := checkRevisions(c, 7); got.Status != Pass {
		t.Fatalf("2%% revenue revision: %s, want PASS", got.Status)
	}

	// Tracking that does not cover the latest publication is no evidence.
	c.Revisions = nil
	c.RevisionsTrackedSince = time.Time{}
	if got := checkRevisions(c, 7); got.Status != NoData {
		t.Fatalf("tracking never started: %s, want NO_DATA", got.Status)
	}
	c.RevisionsTrackedSince = time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC) // after 2026-01-30
	if got := checkRevisions(c, 7); got.Status != NoData {
		t.Fatalf("tracking began after publication: %s, want NO_DATA", got.Status)
	}
	// A real revision still flags regardless of tracking start.
	c.Revisions = []Revision{{FiscalDate: qs[6].FiscalDate, Key: NetIncome, Old: 36, New: 30,
		SeenAt: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)}}
	if got := checkRevisions(c, 7); got.Status != Flag {
		t.Fatalf("NI cut 17%% with late tracking: %s, want FLAG", got.Status)
	}
}
