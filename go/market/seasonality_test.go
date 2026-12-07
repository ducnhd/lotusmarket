package market

import "testing"

// Per-ticker calendar seasonality: does a stock reliably strengthen in the same
// month each year? A machine remembers this perfectly across hundreds of tickers; a
// person cannot. The rule must be built from PAST years only and then traded in
// the next one, or it is just curve-fitting a calendar.
func TestSeasonalMonths(t *testing.T) {
	// Month 3 is strongly positive every year, month 7 strongly negative.
	hist := map[int][]float64{
		3:  {0.08, 0.06, 0.09},
		5:  {0.01, -0.01, 0.02},
		7:  {-0.05, -0.07, -0.04},
		11: {0.03, 0.04, 0.02},
	}
	got := SeasonalMonths(hist, 2, 3)
	if len(got) != 2 {
		t.Fatalf("SeasonalMonths returned %v, want 2 months", got)
	}
	if got[0] != 3 || got[1] != 11 {
		t.Errorf("SeasonalMonths = %v, want [3 11] (strongest first)", got)
	}
}

func TestSeasonalMonthsNeedsEnoughYears(t *testing.T) {
	// Month 3 looks superb but rests on a single year — not a season yet.
	hist := map[int][]float64{
		3: {0.20},
		6: {0.02, 0.03, 0.01},
	}
	got := SeasonalMonths(hist, 2, 3)
	if len(got) != 1 || got[0] != 6 {
		t.Errorf("SeasonalMonths = %v, want only [6] (month 3 has too few years)", got)
	}
}

func TestSeasonalMonthsIgnoresLosers(t *testing.T) {
	// Every month is negative: there is no season worth trading, so take none
	// rather than the least-bad one.
	hist := map[int][]float64{
		2: {-0.01, -0.02, -0.03},
		9: {-0.04, -0.05, -0.06},
	}
	if got := SeasonalMonths(hist, 2, 3); len(got) != 0 {
		t.Errorf("SeasonalMonths = %v, want none", got)
	}
}
