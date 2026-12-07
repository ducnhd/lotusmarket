package audit

import (
	"testing"
	"time"
)

// qend returns the last day of month m in year y (m may overflow; Go normalises).
func qend(y int, m time.Month) time.Time {
	return time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC)
}

// flatItems is a healthy, unchanging non-finance company (one quarter's numbers).
func flatItems() map[ItemKey]float64 {
	return map[ItemKey]float64{
		TotalAssets: 1000, CurrentAssets: 400, Receivables: 50, Inventory: 100,
		FixedAssets: 400, Liabilities: 400, CurrentLiab: 200, ShortDebt: 100,
		LongDebt: 100, Equity: 600, ContributedCap: 300, RetainedEarnings: 200,
		Revenue: 250, COGS: 175, GrossProfit: 75, SellingExp: 10, AdminExp: 15,
		InterestExp: 5, PretaxIncome: 45, NetIncome: 36, CFO: 40, Depreciation: 10,
	}
}

// series builds n consecutive quarters ending 2025-12-31. mod may edit the
// items of quarter k (0 = oldest) after they are copied from flatItems.
func series(n int, mod func(k int, it map[ItemKey]float64)) []Quarter {
	qs := make([]Quarter, n)
	for k := 0; k < n; k++ {
		fd := qend(2025, time.Month(12-3*(n-1-k)))
		it := flatItems()
		if mod != nil {
			mod(k, it)
		}
		qs[k] = Quarter{FiscalDate: fd, CreatedDate: fd.AddDate(0, 0, 30), Items: it}
	}
	return qs
}

func TestKnownAt(t *testing.T) {
	fiscal := qend(2025, 6)
	cases := []struct {
		name    string
		created time.Time
		want    time.Time
	}{
		{"real publication date", fiscal.AddDate(0, 0, 28), fiscal.AddDate(0, 0, 28)},
		{"backfill date years later", time.Date(2019, 12, 1, 0, 0, 0, 0, time.UTC), fiscal.AddDate(0, 0, 45)},
		{"missing", time.Time{}, fiscal.AddDate(0, 0, 45)},
		{"before quarter end", fiscal.AddDate(0, 0, -1), fiscal.AddDate(0, 0, 45)},
		{"exactly 120 days", fiscal.AddDate(0, 0, 120), fiscal.AddDate(0, 0, 120)},
	}
	for _, c := range cases {
		if got := KnownAt(fiscal, c.created); !got.Equal(c.want) {
			t.Errorf("%s: KnownAt = %s, want %s", c.name, got.Format("2006-01-02"), c.want.Format("2006-01-02"))
		}
	}
}

func TestFormOf(t *testing.T) {
	cases := map[int]Form{1: FormNonFinance, 3: FormNonFinance, 91: FormSecurities, 101: FormBank,
		104: FormBank, 411: FormInsurance, 7: FormUnknown, 1100: FormUnknown,
		89: FormSecurities, 90: FormSecurities, 92: FormSecurities, 201: FormSecurities, 202: FormSecurities, 203: FormSecurities, 211: FormSecurities, 221: FormSecurities,
		200: FormUnknown, 204: FormUnknown}
	for mt, want := range cases {
		if got := FormOf(mt); got != want {
			t.Errorf("FormOf(%d) = %s, want %s", mt, got, want)
		}
	}
}

func TestTTMAndBack(t *testing.T) {
	qs := series(8, nil)
	if v, ok := ttm(qs, 7, NetIncome); !ok || v != 144 {
		t.Fatalf("ttm NI = %v,%v want 144,true", v, ok)
	}
	if _, ok := ttm(qs, 2, NetIncome); ok {
		t.Fatal("ttm with only 3 quarters must fail")
	}
	if j := back(qs, 7, 4); j != 3 {
		t.Fatalf("back(7,4) = %d want 3", j)
	}
	// A missing quarter breaks the chain: drop qs[6] (2025-09-30).
	gap := append(append([]Quarter{}, qs[:6]...), qs[7])
	if _, ok := ttm(gap, 6, NetIncome); ok {
		t.Fatal("ttm across a gap must fail")
	}
	if j := back(gap, 6, 4); j != -1 {
		t.Fatalf("back across a gap = %d want -1", j)
	}
}

func TestAsOf(t *testing.T) {
	c := Company{Ticker: "X", Form: FormNonFinance, Quarters: series(4, nil)}
	// Quarter 3 (2025-12-31) is known 2026-01-30; asking on 2026-01-29 must hide it.
	got := c.AsOf(time.Date(2026, 1, 29, 0, 0, 0, 0, time.UTC))
	if len(got.Quarters) != 3 {
		t.Fatalf("AsOf kept %d quarters, want 3", len(got.Quarters))
	}
	if len(c.Quarters) != 4 {
		t.Fatal("AsOf must not mutate the receiver")
	}
}

func TestAsOfUnwindsLaterRestatements(t *testing.T) {
	qs := series(4, nil) // quarter index 2 = 2025-09-30, NI 36 (restated value)
	c := Company{Ticker: "X", Form: FormNonFinance, Quarters: qs,
		Revisions: []Revision{{FiscalDate: qs[2].FiscalDate, Key: NetIncome, Old: 30, New: 36,
			SeenAt: time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC)}}}
	before := c.AsOf(time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC))
	if v, _ := before.Quarters[2].Get(NetIncome); v != 30 {
		t.Fatalf("AsOf before restatement NI = %v, want 30", v)
	}
	if v, _ := c.Quarters[2].Get(NetIncome); v != 36 {
		t.Fatalf("receiver mutated: NI = %v, want 36", v)
	}
	after := c.AsOf(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC))
	if v, _ := after.Quarters[2].Get(NetIncome); v != 36 {
		t.Fatalf("AsOf after restatement NI = %v, want 36", v)
	}
	// Chained revisions unwind to the earliest value.
	c.Revisions = []Revision{
		{FiscalDate: qs[2].FiscalDate, Key: NetIncome, Old: 30, New: 33, SeenAt: time.Date(2026, 2, 5, 0, 0, 0, 0, time.UTC)},
		{FiscalDate: qs[2].FiscalDate, Key: NetIncome, Old: 33, New: 36, SeenAt: time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC)},
	}
	if v, _ := c.AsOf(time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)).Quarters[2].Get(NetIncome); v != 30 {
		t.Fatalf("chained unwind NI = %v, want 30", v)
	}
}
