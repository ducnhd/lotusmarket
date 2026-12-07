package market

import "testing"

// A sector rotation shows up as MANY members of one sector moving strongly on
// the same session — e.g. a brokerage board where
// SSI/CTS/SHS/VCI/VIX/VND/MBS/BSI all closed +6% or better. Breadth is what
// separates that from one stock running on its own news.
func TestBreadthFraction(t *testing.T) {
	cases := []struct {
		name      string
		returns   []float64
		threshold float64
		want      float64
	}{
		{"whole sector limit-up", []float64{0.069, 0.068, 0.061, 0.067, 0.066}, 0.05, 1.0},
		{"nobody moves", []float64{0.001, -0.004, 0.002}, 0.05, 0.0},
		{"one runner is not a rotation", []float64{0.069, 0.001, -0.002, 0.004}, 0.05, 0.25},
		{"exactly at the threshold counts", []float64{0.05, 0.049}, 0.05, 0.5},
		{"no members", nil, 0.05, 0.0},
	}
	for _, c := range cases {
		if got := BreadthFraction(c.returns, c.threshold); got != c.want {
			t.Errorf("%s: BreadthFraction = %.4f, want %.4f", c.name, got, c.want)
		}
	}
}

// A sector with two listed names hitting "100% breadth" is noise, not a
// rotation — require a minimum number of members before the day counts.
func TestBreadthSignal(t *testing.T) {
	cases := []struct {
		name        string
		upFraction  float64
		members     int
		minMembers  int
		minFraction float64
		want        bool
	}{
		{"broad and deep sector fires", 0.80, 10, 5, 0.60, true},
		{"too few members to trust", 1.00, 2, 5, 0.60, false},
		{"enough members but too narrow", 0.40, 10, 5, 0.60, false},
		{"exactly on both bounds fires", 0.60, 5, 5, 0.60, true},
	}
	for _, c := range cases {
		got := BreadthSignal(c.upFraction, c.members, c.minMembers, c.minFraction)
		if got != c.want {
			t.Errorf("%s: BreadthSignal = %v, want %v", c.name, got, c.want)
		}
	}
}
