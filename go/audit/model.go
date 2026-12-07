// Package audit judges a company's financial health from its own quarterly
// statements, the way an independent auditor reads them. It is pure: no I/O, no
// clock. Callers load statements (e.g. from VNDirect finfo) and pass them in.
//
// The checks are textbook (Sloan accruals, Piotroski, Altman Z″, Beneish) with
// thresholds fixed before any study. They EXPLAIN a company's state; a healthy
// verdict is not a buy signal — in our own study ROE, margin and profit growth
// carried no edge once momentum was controlled.
package audit

import (
	"sort"
	"time"
)

// ItemKey identifies one VNDirect finfo line item.
type ItemKey struct {
	Model int `json:"model"`
	Code  int `json:"code"`
}

// Non-finance line items (TT200/TT202 templates). Verified against HPG 2024-Q4:
// expenses are stored positive, capex negative.
var (
	TotalAssets      = ItemKey{1, 12700}
	CurrentAssets    = ItemKey{1, 11000}
	Receivables      = ItemKey{1, 11310} // phải thu khách hàng
	Inventory        = ItemKey{1, 11400}
	FixedAssets      = ItemKey{1, 12200}
	Liabilities      = ItemKey{1, 13000}
	CurrentLiab      = ItemKey{1, 13100}
	ShortDebt        = ItemKey{1, 13110}
	LongDebt         = ItemKey{1, 13340}
	Equity           = ItemKey{1, 14000}
	ContributedCap   = ItemKey{1, 14110}
	RetainedEarnings = ItemKey{1, 14200}
	Revenue          = ItemKey{2, 21001} // doanh thu thuần
	COGS             = ItemKey{2, 22100}
	GrossProfit      = ItemKey{2, 23100}
	SellingExp       = ItemKey{2, 22110}
	AdminExp         = ItemKey{2, 22200}
	InterestExp      = ItemKey{2, 22510}
	PretaxIncome     = ItemKey{2, 23800}
	NetIncome        = ItemKey{2, 23003} // LNST incl. minorities
	CFO              = ItemKey{3, 32000}
	Depreciation     = ItemKey{3, 22230}
)

// Form is the statement template family a company reports under.
type Form string

const (
	FormNonFinance Form = "NON_FINANCE"
	FormBank       Form = "BANK"
	FormSecurities Form = "SECURITIES"
	FormInsurance  Form = "INSURANCE"
	FormUnknown    Form = "UNKNOWN"
)

// FormOf maps a finfo modelType to its template family.
func FormOf(modelType int) Form {
	switch {
	case modelType >= 1 && modelType <= 3:
		return FormNonFinance
	case modelType == 89 || modelType == 90 || modelType == 91 || modelType == 92 || (modelType >= 201 && modelType <= 203) ||
		modelType == 211 || modelType == 221:
		return FormSecurities
	case modelType >= 101 && modelType <= 104:
		return FormBank
	case modelType >= 411 && modelType <= 414:
		return FormInsurance
	}
	return FormUnknown
}

// Quarter is one fiscal quarter's line items (all three statements merged).
type Quarter struct {
	FiscalDate   time.Time
	CreatedDate  time.Time
	ModifiedDate time.Time
	Items        map[ItemKey]float64
}

// Get returns a line item and whether it was reported.
func (q Quarter) Get(k ItemKey) (float64, bool) {
	v, ok := q.Items[k]
	return v, ok
}

// KnownAt is when this quarter became public.
func (q Quarter) KnownAt() time.Time { return KnownAt(q.FiscalDate, q.CreatedDate) }

// Revision is a value that changed after it was first stored.
type Revision struct {
	FiscalDate time.Time
	Key        ItemKey
	Old, New   float64
	SeenAt     time.Time
}

// Company is everything the audit reads for one ticker. Quarters ascend by
// FiscalDate. RevisionsTrackedSince is when revision tracking began for this
// ticker; earlier restatements are invisible.
type Company struct {
	Ticker                string
	Form                  Form
	Quarters              []Quarter
	Revisions             []Revision
	RevisionsTrackedSince time.Time
}

const (
	// maxRealPublishLag: a createdDate further than this past quarter end is a
	// bulk-load date, not a publication date (VN rules allow 20-30 days, plus
	// the audited annual report later).
	maxRealPublishLag = 120 * 24 * time.Hour
	// fallbackLag is the measured publication lag for Vietnamese fundamentals.
	// A 20-day lag is look-ahead.
	fallbackLag = 45 * 24 * time.Hour
)

// KnownAt returns when a quarter ending `fiscal` became public: createdDate when
// it is a plausible publication date, otherwise fiscal + 45 days.
func KnownAt(fiscal, created time.Time) time.Time {
	if !created.IsZero() && !created.Before(fiscal) && created.Sub(fiscal) <= maxRealPublishLag {
		return created
	}
	return fiscal.Add(fallbackLag)
}

// AsOf returns the company as an investor could see it at t: quarters not yet
// public are removed, revisions not yet observed are removed, and the values
// they changed are put back to what was published before (chained revisions
// unwind to the earliest value). Item maps are copied; the receiver is unchanged.
func (c Company) AsOf(t time.Time) Company {
	out := c
	out.Quarters = nil
	for _, q := range c.Quarters {
		if q.KnownAt().After(t) {
			continue
		}
		items := make(map[ItemKey]float64, len(q.Items))
		for k, v := range q.Items {
			items[k] = v
		}
		q.Items = items
		out.Quarters = append(out.Quarters, q)
	}
	out.Revisions = nil
	var later []Revision
	for _, r := range c.Revisions {
		if r.SeenAt.After(t) {
			later = append(later, r)
		} else {
			out.Revisions = append(out.Revisions, r)
		}
	}
	// Newest first, so a chain A→B→C ends at A.
	sort.SliceStable(later, func(i, j int) bool { return later[i].SeenAt.After(later[j].SeenAt) })
	for _, r := range later {
		for k := range out.Quarters {
			if out.Quarters[k].FiscalDate.Equal(r.FiscalDate) {
				out.Quarters[k].Items[r.Key] = r.Old
			}
		}
	}
	return out
}

// SortQuarters orders quarters by fiscal date, oldest first.
func SortQuarters(qs []Quarter) {
	sort.Slice(qs, func(i, j int) bool { return qs[i].FiscalDate.Before(qs[j].FiscalDate) })
}

// consecutive reports whether b is the quarter end right after a.
func consecutive(a, b time.Time) bool {
	n := time.Date(a.Year(), a.Month()+4, 0, 0, 0, 0, 0, time.UTC)
	return n.Year() == b.Year() && n.Month() == b.Month()
}

// back returns the index n quarters before i when every quarter in between is
// present, or -1. A missing quarter must not silently shift a YoY comparison.
func back(qs []Quarter, i, n int) int {
	j := i - n
	if j < 0 || i >= len(qs) {
		return -1
	}
	for k := j; k < i; k++ {
		if !consecutive(qs[k].FiscalDate, qs[k+1].FiscalDate) {
			return -1
		}
	}
	return j
}

// ttm sums a flow item over the four consecutive quarters ending at i.
func ttm(qs []Quarter, i int, k ItemKey) (float64, bool) {
	if back(qs, i, 3) < 0 {
		return 0, false
	}
	s := 0.0
	for j := i - 3; j <= i; j++ {
		v, ok := qs[j].Get(k)
		if !ok {
			return 0, false
		}
		s += v
	}
	return s, true
}

// ttmOrZero is ttm for items a company omits when it has none (interest
// expense): a missing quarter value counts as zero, a missing quarter does not.
func ttmOrZero(qs []Quarter, i int, k ItemKey) (float64, bool) {
	if back(qs, i, 3) < 0 {
		return 0, false
	}
	s := 0.0
	for j := i - 3; j <= i; j++ {
		v, _ := qs[j].Get(k)
		s += v
	}
	return s, true
}

// growth is now/before − 1, undefined when before is not positive.
func growth(now, before float64) (float64, bool) {
	if before <= 0 {
		return 0, false
	}
	return now/before - 1, true
}
