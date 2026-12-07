package audit

import (
	"fmt"
	"time"
)

// Verdict is the one-line conclusion.
type Verdict string

const (
	VerdictHealthy     Verdict = "HEALTHY"
	VerdictWatch       Verdict = "WATCH"
	VerdictRisk        Verdict = "RISK"
	VerdictNotEnough   Verdict = "NOT_ENOUGH_DATA"
	VerdictUnsupported Verdict = "UNSUPPORTED"
)

const minChecksWithData = 7

// Scorecard is the full audit of one company as of its latest known quarter.
type Scorecard struct {
	Ticker       string    `json:"ticker"`
	Form         Form      `json:"form"`
	Quarter      time.Time `json:"quarter"`
	QuarterLabel string    `json:"quarter_label"`
	KnownAt      time.Time `json:"known_at"`
	Checks       []Check   `json:"checks"`
	FScore       *int      `json:"fscore,omitempty"`
	Flags        int       `json:"flags"`
	WithData     int       `json:"with_data"`
	Verdict      Verdict   `json:"verdict"`
	VerdictText  string    `json:"verdict_text"`
}

// decide applies the verdict ordering; the first match wins.
func decide(flags, withData int, severe bool) Verdict {
	switch {
	case flags >= 3 || severe:
		return VerdictRisk
	case withData < minChecksWithData:
		return VerdictNotEnough
	case flags >= 1:
		return VerdictWatch
	default:
		return VerdictHealthy
	}
}

// Run audits the latest quarter in c. Pass c.AsOf(t) to audit as of a past date.
func Run(c Company) Scorecard {
	sc := Scorecard{Ticker: c.Ticker, Form: c.Form, Checks: []Check{}}
	if c.Form != FormNonFinance {
		sc.Verdict = VerdictUnsupported
		sc.VerdictText = "Chưa đánh giá — mẫu báo cáo của ngân hàng, chứng khoán, bảo hiểm chưa được hỗ trợ."
		return sc
	}
	i := len(c.Quarters) - 1
	if i < 0 {
		sc.Verdict = VerdictNotEnough
		sc.VerdictText = "Chưa có báo cáo tài chính để đánh giá."
		return sc
	}
	qs := c.Quarters
	sc.Quarter, sc.QuarterLabel, sc.KnownAt = qs[i].FiscalDate, QuarterLabel(qs[i].FiscalDate), qs[i].KnownAt()
	sc.Checks = []Check{
		checkCFOvsNI(qs, i), checkAccruals(qs, i), checkReceivables(qs, i), checkInventory(qs, i),
		checkFScore(qs, i), checkAltman(qs, i), checkDebtToEquity(qs, i), checkInterestCover(qs, i),
		checkBeneish(qs, i), checkRevisions(c, i),
	}
	severe := false
	for _, ch := range sc.Checks {
		if ch.Status != NoData {
			sc.WithData++
		}
		if ch.Status == Flag {
			sc.Flags++
			if ch.ID == "beneish" || ch.ID == "revisions" {
				severe = true
			}
		}
		if ch.ID == "fscore" && ch.Value != nil {
			f := int(*ch.Value)
			sc.FScore = &f
		}
	}
	sc.Verdict = decide(sc.Flags, sc.WithData, severe)
	switch sc.Verdict {
	case VerdictRisk:
		sc.VerdictText = fmt.Sprintf("Báo cáo có dấu hiệu rủi ro (%d cờ đỏ) — đọc kỹ trước khi giữ dài hạn.", sc.Flags)
	case VerdictNotEnough:
		sc.VerdictText = fmt.Sprintf("Chưa đủ dữ liệu để kết luận (%d/%d bài kiểm tra có số liệu).", sc.WithData, len(sc.Checks))
	case VerdictWatch:
		sc.VerdictText = fmt.Sprintf("Báo cáo nhìn chung ổn, có %d điểm cần theo dõi.", sc.Flags)
	default:
		sc.VerdictText = "Báo cáo cho thấy công ty khỏe — đây chưa phải tín hiệu mua."
	}
	return sc
}
