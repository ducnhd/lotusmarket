package audit

import (
	"testing"
	"time"
)

func TestRunVerdicts(t *testing.T) {
	cfoCut := func(k int, it map[ItemKey]float64) {
		if k == 7 {
			it[CFO] = -100 // flags cfo_ni + accruals only (F-score 4, M −1.90)
		}
	}
	recJump := func(k int, it map[ItemKey]float64) {
		if k == 7 {
			it[Receivables] = 150 // Beneish flag → Rủi ro by itself
		}
	}
	cases := []struct {
		name  string
		c     Company
		want  Verdict
		flags int
	}{
		{"healthy", Company{Form: FormNonFinance, Quarters: series(8, nil)}, VerdictHealthy, 0},
		{"two flags", Company{Form: FormNonFinance, Quarters: series(8, cfoCut)}, VerdictWatch, 2},
		{"beneish forces risk", Company{Form: FormNonFinance, Quarters: series(8, recJump)}, VerdictRisk, 2},
		{"too little history", Company{Form: FormNonFinance, Quarters: series(4, nil)}, VerdictNotEnough, 0},
		{"no quarters", Company{Form: FormNonFinance}, VerdictNotEnough, 0},
		{"bank", Company{Form: FormBank, Quarters: series(8, nil)}, VerdictUnsupported, 0},
	}
	for _, c := range cases {
		c.c.RevisionsTrackedSince = time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
		sc := Run(c.c)
		if sc.Verdict != c.want || sc.Flags != c.flags {
			t.Errorf("%s: verdict %s flags %d, want %s flags %d (%+v)", c.name, sc.Verdict, sc.Flags, c.want, c.flags, sc.Checks)
		}
		if sc.VerdictText == "" {
			t.Errorf("%s: empty verdict text", c.name)
		}
	}
}

func TestRunHealthyCounts(t *testing.T) {
	sc := Run(Company{Form: FormNonFinance, Quarters: series(8, nil),
		RevisionsTrackedSince: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)})
	if len(sc.Checks) != 10 || sc.WithData != 10 {
		t.Fatalf("checks=%d withData=%d, want 10/10", len(sc.Checks), sc.WithData)
	}
	if sc.FScore == nil || *sc.FScore != 5 {
		t.Fatalf("FScore = %v, want 5", sc.FScore)
	}
}

func TestDecideOrder(t *testing.T) {
	// Rủi ro wins over Chưa đủ dữ liệu: a revision flag with little data is still risk.
	if v := decide(1, 3, true); v != VerdictRisk {
		t.Fatalf("severe with little data = %s, want RISK", v)
	}
	if v := decide(3, 10, false); v != VerdictRisk {
		t.Fatalf("3 flags = %s, want RISK", v)
	}
	if v := decide(1, 6, false); v != VerdictNotEnough {
		t.Fatalf("6 checks = %s, want NOT_ENOUGH", v)
	}
}
