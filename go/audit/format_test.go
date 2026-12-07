package audit

import (
	"strings"
	"testing"
)

func TestVnNum(t *testing.T) {
	cases := []struct {
		v    float64
		dec  int
		want string
	}{
		{1.0675, 2, "1,07"},
		{-0.007 * 100, 1, "−0,7"},
		{3.05, 2, "3,05"},
		{0, 0, "0"},
		{-5, 0, "−5"},
		{-2.26, 2, "−2,26"},
	}
	for _, c := range cases {
		if got := vnNum(c.v, c.dec); got != c.want {
			t.Errorf("vnNum(%v,%d) = %q, want %q", c.v, c.dec, got, c.want)
		}
	}
}

func TestChange(t *testing.T) {
	if got := change(0.12); got != "tăng 12%" {
		t.Errorf("got %q", got)
	}
	if got := change(-0.05); got != "giảm 5%" {
		t.Errorf("got %q", got)
	}
	if got := change(0); got != "đi ngang" {
		t.Errorf("got %q", got)
	}
}

func TestGrowthGapDetailSaysGiam(t *testing.T) {
	// Receivables were 200 a year ago and are 50 now (the flat-series default),
	// while revenue is flat: receivables fell, revenue did not move.
	qs := series(8, func(k int, it map[ItemKey]float64) {
		if k < 4 {
			it[Receivables] = 200
		}
	})
	got := checkReceivables(qs, 7)
	want := "Phải thu giảm 75%, doanh thu đi ngang so với cùng kỳ."
	if got.Detail != want {
		t.Errorf("detail %q, want %q", got.Detail, want)
	}
}

func TestChangeRoundsToFlat(t *testing.T) {
	if got := change(-0.004); got != "đi ngang" {
		t.Errorf("got %q", got)
	}
}

func TestMoveTextTinyExcessReturn(t *testing.T) {
	g := 0.2
	m := PriceMove{QuarterLabel: "Q4/2025", ProfitChange: 10, ProfitGrowth: &g, ExcessReturn: 0.0004, Label: MoveNotYet}
	got := moveText(m)
	if !strings.Contains(got, "giá ngang rổ VN100") || strings.Contains(got, "0,0%") {
		t.Errorf("got %q", got)
	}
	m.ExcessReturn = -0.05
	if got := moveText(m); !strings.Contains(got, "kém hơn rổ VN100 5,0%") {
		t.Errorf("got %q", got)
	}
}
