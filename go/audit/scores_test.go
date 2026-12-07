package audit

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-4 }

func TestPiotroskiFlat(t *testing.T) {
	got, ok := Piotroski(series(8, nil), 7)
	if !ok || got != 5 {
		t.Fatalf("piotroski = %d,%v want 5,true", got, ok)
	}
}

func TestPiotroskiImproving(t *testing.T) {
	// Last four quarters: more profit, more cash, wider margin, more sales on
	// the same assets, higher current ratio → all nine tests pass.
	qs := series(8, func(k int, it map[ItemKey]float64) {
		if k >= 4 {
			it[NetIncome] = 50
			it[CFO] = 60
			it[Revenue] = 300
			it[GrossProfit] = 120
			it[CurrentAssets] = 450
		}
	})
	got, ok := Piotroski(qs, 7)
	if !ok || got != 9 {
		t.Fatalf("piotroski = %d,%v want 9,true", got, ok)
	}
}

func TestPiotroskiNeedsEightQuarters(t *testing.T) {
	if _, ok := Piotroski(series(7, nil), 6); ok {
		t.Fatal("7 quarters cannot give a YoY TTM comparison")
	}
}

func TestAltmanFlat(t *testing.T) {
	z, ok := AltmanZ(series(4, nil), 3)
	if !ok || !near(z, 4.883) {
		t.Fatalf("altmanZ = %.4f,%v want 4.883,true", z, ok)
	}
}

func TestBeneishFlatAndManipulated(t *testing.T) {
	m, ok := BeneishM(series(8, nil), 7)
	if !ok || !near(m, -2.554864) {
		t.Fatalf("flat beneishM = %.6f,%v want -2.554864", m, ok)
	}
	qs := series(8, func(k int, it map[ItemKey]float64) {
		if k == 7 {
			it[Receivables] = 150
		}
	})
	m, ok = BeneishM(qs, 7)
	if !ok || !near(m, -0.714864) {
		t.Fatalf("manipulated beneishM = %.6f,%v want -0.714864", m, ok)
	}
}

func TestBeneishNegativeGrossMargin(t *testing.T) {
	qs := series(8, func(k int, it map[ItemKey]float64) {
		if k >= 4 {
			it[COGS] = 260 // TTM COGS 1040 > sales 1000 → negative gross margin
		}
	})
	if _, ok := BeneishM(qs, 7); ok {
		t.Fatal("negative current gross margin must give no score")
	}
}

func TestBeneishNegativePriorGrossMargin(t *testing.T) {
	qs := series(8, func(k int, it map[ItemKey]float64) {
		if k <= 3 {
			it[COGS] = 260 // prior-year TTM COGS above sales → negative prior margin
		}
	})
	if _, ok := BeneishM(qs, 7); ok {
		t.Fatal("negative prior gross margin must give no score")
	}
}

func TestBeneishZeroDenominator(t *testing.T) {
	qs := series(8, func(k int, it map[ItemKey]float64) {
		if k == 3 {
			it[Receivables] = 0 // prior-year receivables 0 → DSRI undefined
		}
	})
	if _, ok := BeneishM(qs, 7); ok {
		t.Fatal("zero prior receivables must give no score, not a number")
	}
}
