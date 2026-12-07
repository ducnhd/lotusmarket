package audit

import (
	"math"
	"testing"
	"time"
)

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

// dailyCloses returns one close per day from `from` to `to`: v1 before the
// switch date, v2 from it on.
func dailyCloses(from, to, switchAt time.Time, v1, v2 float64) []Close {
	var out []Close
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		v := v1
		if !d.Before(switchAt) {
			v = v2
		}
		out = append(out, Close{Date: d, Value: v})
	}
	return out
}

func TestPriceVsReport(t *testing.T) {
	now := day(2026, 3, 1)
	from := day(2024, 1, 1)
	bench := dailyCloses(from, now, now, 1, 1) // flat benchmark
	mk := func(niLast float64) Company {
		return Company{Form: FormNonFinance, Quarters: series(8, func(k int, it map[ItemKey]float64) {
			if k == 7 {
				it[NetIncome] = niLast
			}
		})}
	}
	known := day(2026, 1, 30) // 2025-12-31 + 30 days
	cases := []struct {
		name       string
		niLast     float64
		priceAfter float64
		want       MoveLabel
	}{
		{"profit up, price up", 50, 110, MoveWith},
		{"profit down, price up", 20, 110, MoveAgainst},
		{"profit up, price flat", 50, 101, MoveNotYet},
	}
	for _, c := range cases {
		stock := dailyCloses(from, now, known.AddDate(0, 0, 1), 100, c.priceAfter)
		got := PriceVsReport(mk(c.niLast), stock, bench, now, 1)
		if len(got) != 1 {
			t.Fatalf("%s: %d moves, want 1", c.name, len(got))
		}
		if got[0].Label != c.want || got[0].QuarterLabel != "Q4/2025" || got[0].Text == "" {
			t.Errorf("%s: %+v, want label %s", c.name, got[0], c.want)
		}
	}
}

func TestPriceVsReportBenchmarkRisesToo(t *testing.T) {
	now := day(2026, 3, 1)
	from := day(2024, 1, 1)
	known := day(2026, 1, 30)
	c := Company{Form: FormNonFinance, Quarters: series(8, func(k int, it map[ItemKey]float64) {
		if k == 7 {
			it[NetIncome] = 50
		}
	})}
	stock := dailyCloses(from, now, known.AddDate(0, 0, 1), 100, 110)
	bench := dailyCloses(from, now, known.AddDate(0, 0, 1), 1, 1.2)
	got := PriceVsReport(c, stock, bench, now, 1)
	if len(got) != 1 || got[0].Label != MoveAgainst {
		t.Fatalf("rising benchmark: %+v, want AGAINST", got)
	}
	if !near(got[0].ExcessReturn, 0.10-0.20) {
		t.Fatalf("excess = %.4f, want -0.10", got[0].ExcessReturn)
	}
}

func TestPriceVsReportSkipsNaNProfit(t *testing.T) {
	now := day(2026, 3, 1)
	c := Company{Form: FormNonFinance, Quarters: series(8, func(k int, it map[ItemKey]float64) {
		if k == 7 {
			it[NetIncome] = math.NaN()
		}
	})}
	stock := dailyCloses(day(2024, 1, 1), now, now, 100, 100)
	for _, m := range PriceVsReport(c, stock, stock, now, 4) {
		if m.QuarterLabel == "Q4/2025" {
			t.Fatalf("NaN profit quarter produced a move: %+v", m)
		}
	}
}

func TestPriceVsReportEndsAtNextPublication(t *testing.T) {
	now := day(2026, 3, 1)
	c := Company{Form: FormNonFinance, Quarters: series(8, nil)}
	stock := dailyCloses(day(2024, 1, 1), now, now, 100, 100)
	bench := stock
	got := PriceVsReport(c, stock, bench, now, 2)
	if len(got) != 2 {
		t.Fatalf("got %d moves, want 2", len(got))
	}
	// The older report's window ends when the newer one became public.
	if !got[1].End.Equal(got[0].KnownAt) {
		t.Fatalf("older window ends %s, want %s", got[1].End, got[0].KnownAt)
	}
}

func TestEqualWeightIndexMergesTimezones(t *testing.T) {
	ict := time.FixedZone("ICT", 7*3600)
	d0, d1, d2 := day(2026, 1, 1), day(2026, 1, 2), day(2026, 1, 3)
	at := func(d time.Time) time.Time { return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, ict) }
	idx := EqualWeightIndex(map[string][]Close{
		"A": {{d0, 100}, {d1, 110}, {d2, 121}},
		"B": {{at(d0), 100}, {at(d1), 90}},
	}, 1)
	want := []float64{1, 1, 1.1}
	if len(idx) != 3 {
		t.Fatalf("len = %d, want 3 (days must merge)", len(idx))
	}
	for k, w := range want {
		if !near(idx[k].Value, w) {
			t.Errorf("day %d level %.4f, want %.4f", k, idx[k].Value, w)
		}
	}
}

func TestEqualWeightIndex(t *testing.T) {
	d0, d1, d2 := day(2026, 1, 1), day(2026, 1, 2), day(2026, 1, 3)
	idx := EqualWeightIndex(map[string][]Close{
		"A": {{d0, 100}, {d1, 110}, {d2, 121}},
		"B": {{d0, 100}, {d1, 90}},
	}, 1)
	want := []float64{1, 1, 1.1}
	if len(idx) != 3 {
		t.Fatalf("len = %d, want 3", len(idx))
	}
	for k, w := range want {
		if !near(idx[k].Value, w) {
			t.Errorf("day %d level %.4f, want %.4f", k, idx[k].Value, w)
		}
	}
}

func TestEqualWeightIndexMinCoverage(t *testing.T) {
	d0, d1, d2, d3 := day(2026, 1, 1), day(2026, 1, 2), day(2026, 1, 3), day(2026, 1, 4)
	idx := EqualWeightIndex(map[string][]Close{
		"A": {{d0, 100}, {d1, 110}, {d2, 121}, {d3, 133.1}},
		"B": {{d0, 100}, {d2, 100}, {d3, 100}}, // missing d1
	}, 2)
	// d1: only A has closes on d0 and d1 -> dropped. d2 is compared with the last
	// emitted day (d0), where both have closes: A +21%, B 0% -> +10.5%.
	if len(idx) != 3 {
		t.Fatalf("got %+v, want points for d0, d2, d3", idx)
	}
	for _, p := range idx {
		if p.Date.Equal(d1) {
			t.Fatalf("thin day d1 must be absent: %+v", idx)
		}
	}
	if !near(idx[1].Value, 1.105) {
		t.Errorf("d2 level %.4f, want 1.105", idx[1].Value)
	}
	// Day 0 needs minN tickers too.
	thin := EqualWeightIndex(map[string][]Close{"A": {{d0, 100}, {d1, 110}}, "B": {{d2, 100}}}, 2)
	if len(thin) != 0 {
		t.Fatalf("first day with 1 ticker must not anchor: %+v", thin)
	}
}

func TestPriceVsReportSkipsWhenBenchmarkLacksStockEndDay(t *testing.T) {
	now := day(2026, 3, 1)
	from := day(2024, 1, 1)
	known := day(2026, 1, 30)
	c := Company{Form: FormNonFinance, Quarters: series(8, func(k int, it map[ItemKey]float64) {
		if k == 7 {
			it[NetIncome] = 50
		}
	})}
	stock := dailyCloses(from, now, known.AddDate(0, 0, 1), 100, 110)
	bench := dailyCloses(from, now.AddDate(0, 0, -1), now, 1, 1) // no close on the stock's last day
	for _, m := range PriceVsReport(c, stock, bench, now, 4) {
		if m.QuarterLabel == "Q4/2025" {
			t.Fatalf("benchmark lacks the stock's last day: publication not skipped: %+v", m)
		}
	}
	bench = dailyCloses(from, now, now, 1, 1)
	if got := PriceVsReport(c, stock, bench, now, 1); len(got) != 1 {
		t.Fatalf("control: got %d moves, want 1", len(got))
	}
}
