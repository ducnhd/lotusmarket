package audit

import (
	"fmt"
	"math"
	"sort"
	"time"
)

// Close is one daily closing value (a price, or an index level).
type Close struct {
	Date  time.Time
	Value float64
}

// MoveLabel says whether the price followed a report. Explanation of what
// already happened — never a forecast.
type MoveLabel string

const (
	MoveWith    MoveLabel = "WITH"
	MoveAgainst MoveLabel = "AGAINST"
	MoveNotYet  MoveLabel = "NOT_YET"
)

// moveThreshold: an excess return inside ±2% is noise, not a reaction.
const moveThreshold = 0.02

// PriceMove compares one report's profit change with the price after it.
type PriceMove struct {
	Quarter      time.Time `json:"quarter"`
	QuarterLabel string    `json:"quarter_label"`
	KnownAt      time.Time `json:"known_at"`
	End          time.Time `json:"end"`
	ProfitChange float64   `json:"profit_change"`
	ProfitGrowth *float64  `json:"profit_growth,omitempty"`
	ExcessReturn float64   `json:"excess_return"`
	Label        MoveLabel `json:"label"`
	Text         string    `json:"text"`
}

// PriceVsReport returns up to n of the latest reports, newest first. bench must
// be the equal-weight VN100 index (the text says "rổ VN100"); stock and bench
// must be ascending by date. For each:
// quarterly net profit vs the same quarter a year earlier, against the stock's
// return minus the benchmark's from the day the report became public to the day
// the next one did (or now).
func PriceVsReport(c Company, stock, bench []Close, now time.Time, n int) []PriceMove {
	out := []PriceMove{}
	qs := c.Quarters
	for i := len(qs) - 1; i >= 0 && len(out) < n; i-- {
		j := back(qs, i, 4)
		if j < 0 {
			continue
		}
		ni, ok1 := qs[i].Get(NetIncome)
		ni0, ok2 := qs[j].Get(NetIncome)
		start := qs[i].KnownAt()
		if !ok1 || !ok2 || start.After(now) || bad(ni-ni0) {
			continue
		}
		end := now
		if i+1 < len(qs) {
			if k := qs[i+1].KnownAt(); !k.After(now) {
				end = k
			}
		}
		// Stock leg first; the benchmark is measured over the same two dates so a
		// suspended stock is not compared with a window of different length.
		a, b, ok3 := periodBounds(stock, start, end)
		if !ok3 {
			continue
		}
		sr := stock[b].Value/stock[a].Value - 1
		// The benchmark must have closes on exactly the stock's first and last
		// dates; a nearby day would compare windows of different length.
		ba, bb, ok4 := periodBounds(bench, stock[a].Date, stock[b].Date)
		if ok4 {
			ok4 = civil(bench[ba].Date).Equal(civil(stock[a].Date)) && civil(bench[bb].Date).Equal(civil(stock[b].Date))
		}
		br := 0.0
		if ok4 {
			br = bench[bb].Value/bench[ba].Value - 1
		}
		if !ok4 || bad(sr) || bad(br) || bad(sr-br) {
			continue
		}
		m := PriceMove{
			Quarter: qs[i].FiscalDate, QuarterLabel: QuarterLabel(qs[i].FiscalDate),
			KnownAt: start, End: end, ProfitChange: ni - ni0, ExcessReturn: sr - br,
		}
		if g, ok := growth(ni, ni0); ok && !bad(g) {
			m.ProfitGrowth = &g
		}
		m.Label = classifyMove(m.ProfitChange, m.ExcessReturn)
		m.Text = moveText(m)
		out = append(out, m)
	}
	return out
}

func classifyMove(profitChange, excess float64) MoveLabel {
	if profitChange == 0 || math.Abs(excess) <= moveThreshold {
		return MoveNotYet
	}
	if (profitChange > 0) == (excess > 0) {
		return MoveWith
	}
	return MoveAgainst
}

func moveText(m PriceMove) string {
	profit := "lãi tăng"
	if m.ProfitChange < 0 {
		profit = "lãi giảm"
	} else if m.ProfitChange == 0 {
		profit = "lãi đi ngang"
	}
	if m.ProfitGrowth != nil {
		profit += " " + vnNum(math.Abs(*m.ProfitGrowth)*100, 0) + "%"
	}
	pct := vnNum(math.Abs(m.ExcessReturn)*100, 1)
	price := "tốt hơn"
	if m.ExcessReturn < 0 {
		price = "kém hơn"
	}
	flat := math.Round(math.Abs(m.ExcessReturn)*1000) == 0 // rounds to 0,0%
	verdict := map[MoveLabel]string{
		MoveWith: "giá đi cùng báo cáo", MoveAgainst: "giá đi ngược báo cáo", MoveNotYet: "giá chưa phản ánh",
	}[m.Label]
	if flat {
		return fmt.Sprintf("%s: %s so với cùng kỳ; giá ngang rổ VN100 sau công bố — %s.", m.QuarterLabel, profit, verdict)
	}
	return fmt.Sprintf("%s: %s so với cùng kỳ; giá %s rổ VN100 %s%% sau công bố — %s.",
		m.QuarterLabel, profit, price, pct, verdict)
}

func bad(v float64) bool { return math.IsNaN(v) || math.IsInf(v, 0) }

// civil is t's own calendar date at UTC midnight, so closes stamped in
// different zones for the same day compare and key equal.
func civil(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// periodBounds returns the indexes of the first close on/after start and the
// last close on/before end (calendar dates). cs must be ascending by date.
func periodBounds(cs []Close, start, end time.Time) (int, int, bool) {
	s, e := civil(start), civil(end)
	a := sort.Search(len(cs), func(k int) bool { return !civil(cs[k].Date).Before(s) })
	b := sort.Search(len(cs), func(k int) bool { return civil(cs[k].Date).After(e) }) - 1
	if a >= len(cs) || b < 0 || b < a || cs[a].Value <= 0 {
		return 0, 0, false
	}
	return a, b, true
}

// EqualWeightIndex builds a daily equal-weight index (level 1 on the first
// emitted date): each day's change is the mean return of tickers with a close
// on both that day and the previous emitted day. A day averaged over fewer than
// minN tickers produces no point (the level carries on from the last emitted
// point), and the first day is emitted only when at least minN tickers have a
// close, so a thin day can never anchor a comparison.
func EqualWeightIndex(series map[string][]Close, minN int) []Close {
	byDate := map[time.Time]map[string]float64{}
	for t, cs := range series {
		for _, c := range cs {
			if c.Value <= 0 {
				continue
			}
			d := civil(c.Date)
			if byDate[d] == nil {
				byDate[d] = map[string]float64{}
			}
			byDate[d][t] = c.Value
		}
	}
	dates := make([]time.Time, 0, len(byDate))
	for d := range byDate {
		dates = append(dates, d)
	}
	sort.Slice(dates, func(i, j int) bool { return dates[i].Before(dates[j]) })
	out := []Close{}
	level := 1.0
	var prev map[string]float64
	for _, d := range dates {
		cur := byDate[d]
		if prev == nil {
			if len(cur) >= minN {
				out = append(out, Close{Date: d, Value: level})
				prev = cur
			}
			continue
		}
		sum, n := 0.0, 0
		for t, v := range cur {
			if p, ok := prev[t]; ok {
				sum += v/p - 1
				n++
			}
		}
		if n == 0 || n < minN {
			continue
		}
		level *= 1 + sum/float64(n)
		out = append(out, Close{Date: d, Value: level})
		prev = cur
	}
	return out
}
