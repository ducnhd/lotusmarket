package audit

import (
	"fmt"
	"math"
	"time"
)

// Status is one check's outcome. NoData never counts as a pass.
type Status string

const (
	Pass   Status = "PASS"
	Flag   Status = "FLAG"
	NoData Status = "NO_DATA"
)

// Group is the UI section a check belongs to (Vietnamese, shown as-is).
type Group string

const (
	GroupEarnings     Group = "Chất lượng lợi nhuận"
	GroupHealth       Group = "Sức khỏe"
	GroupManipulation Group = "Dấu hiệu làm đẹp số liệu"
)

// Textbook thresholds, fixed before any study. Do not tune them to
// make a backtest look better — that turns an audit into a curve fit.
const (
	minCFOtoNI        = 0.5
	maxAccruals       = 0.10
	maxGrowthGap      = 0.20
	maxFlagFScore     = 3
	minAltmanZ        = 1.1
	maxDebtToEquity   = 2.0
	minInterestCover  = 1.5
	maxBeneishM       = -1.78
	maxRevisionChange = 0.05
)

// Check is one auditor test as shown to the user.
type Check struct {
	ID      string   `json:"id"`
	Group   Group    `json:"group"`
	Label   string   `json:"label"`
	Tooltip string   `json:"tooltip"`
	Status  Status   `json:"status"`
	Value   *float64 `json:"value,omitempty"`
	Detail  string   `json:"detail"`
}

func newCheck(id string, g Group, label, tooltip string) Check {
	return Check{ID: id, Group: g, Label: label, Tooltip: tooltip, Status: NoData}
}

func (c Check) missing(detail string) Check {
	c.Status, c.Detail = NoData, detail
	return c
}

func (c Check) judged(flag bool, v float64, detail string) Check {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return c.missing(msgMissing)
	}
	c.Status = Pass
	if flag {
		c.Status = Flag
	}
	c.Value, c.Detail = &v, detail
	return c
}

const (
	msgMissing   = "Thiếu số liệu."
	msgNoHistory = "Chưa đủ số liệu cùng kỳ năm trước."
)

func checkCFOvsNI(qs []Quarter, i int) Check {
	c := newCheck("cfo_ni", GroupEarnings, "Tiền thật so với lãi",
		"Dòng tiền từ kinh doanh 4 quý gần nhất chia lãi ròng 4 quý. Dưới 0,5 nghĩa là lãi trên giấy nhiều hơn tiền thực thu về.")
	ni, ok1 := ttm(qs, i, NetIncome)
	cfo, ok2 := ttm(qs, i, CFO)
	if !ok1 || !ok2 {
		return c.missing("Thiếu số liệu 4 quý gần nhất.")
	}
	if ni <= 0 {
		return c.missing("Công ty đang lỗ — tỷ lệ này không có ý nghĩa.")
	}
	r := cfo / ni
	return c.judged(r < minCFOtoNI, r, "Mỗi 1 đồng lãi thu về "+vnNum(r, 2)+" đồng tiền mặt.")
}

func checkAccruals(qs []Quarter, i int) Check {
	c := newCheck("accruals", GroupEarnings, "Lãi dồn tích",
		"(Lãi ròng − dòng tiền kinh doanh) chia tổng tài sản bình quân (chỉ số Sloan). Trên 10% là lãi dựa nhiều vào bút toán kế toán hơn là tiền.")
	j := back(qs, i, 4)
	if j < 0 {
		return c.missing(msgNoHistory)
	}
	ni, ok1 := ttm(qs, i, NetIncome)
	cfo, ok2 := ttm(qs, i, CFO)
	ta, ok3 := qs[i].Get(TotalAssets)
	ta0, ok4 := qs[j].Get(TotalAssets)
	if !(ok1 && ok2 && ok3 && ok4) || ta+ta0 <= 0 {
		return c.missing(msgMissing)
	}
	a := (ni - cfo) / ((ta + ta0) / 2)
	return c.judged(a > maxAccruals, a, "Lãi dồn tích bằng "+vnNum(a*100, 1)+"% tổng tài sản.")
}

// checkGrowthGap flags a balance growing much faster than the flow it should
// track (receivables vs sales, inventory vs cost of goods sold).
func checkGrowthGap(qs []Quarter, i int, c Check, bal, flow ItemKey, balName, flowName string) Check {
	j := back(qs, i, 4)
	if j < 0 {
		return c.missing(msgNoHistory)
	}
	b1, ok1 := qs[i].Get(bal)
	b0, ok2 := qs[j].Get(bal)
	f1, ok3 := ttm(qs, i, flow)
	f0, ok4 := ttm(qs, j, flow)
	if !(ok1 && ok2 && ok3 && ok4) {
		return c.missing(msgMissing)
	}
	gb, okb := growth(b1, b0)
	gf, okf := growth(f1, f0)
	if !okb || !okf {
		return c.missing("Số liệu cùng kỳ năm trước bằng 0.")
	}
	gap := gb - gf
	return c.judged(gap > maxGrowthGap, gap,
		balName+" "+change(gb)+", "+flowName+" "+change(gf)+" so với cùng kỳ.")
}

func checkReceivables(qs []Quarter, i int) Check {
	c := newCheck("receivables", GroupEarnings, "Phải thu so với doanh thu",
		"Phải thu khách hàng tăng nhanh hơn doanh thu quá 20 điểm % có thể là bán chịu để đẩy doanh thu.")
	return checkGrowthGap(qs, i, c, Receivables, Revenue, "Phải thu", "doanh thu")
}

func checkInventory(qs []Quarter, i int) Check {
	c := newCheck("inventory", GroupEarnings, "Tồn kho so với giá vốn",
		"Tồn kho tăng nhanh hơn giá vốn hàng bán quá 20 điểm % có thể là hàng bán chậm.")
	return checkGrowthGap(qs, i, c, Inventory, COGS, "Tồn kho", "giá vốn")
}

func checkFScore(qs []Quarter, i int) Check {
	c := newCheck("fscore", GroupHealth, "Điểm sức khỏe (0-9)",
		"Piotroski F-score: 9 câu hỏi có/không về lãi, dòng tiền, nợ, thanh khoản và hiệu quả so với năm trước. 3 điểm trở xuống là yếu.")
	s, ok := Piotroski(qs, i)
	if !ok {
		return c.missing(msgNoHistory)
	}
	return c.judged(s <= maxFlagFScore, float64(s), fmt.Sprintf("%d/9 điểm.", s))
}

func checkAltman(qs []Quarter, i int) Check {
	c := newCheck("altman", GroupHealth, "Nguy cơ kiệt quệ tài chính",
		"Altman Z″: kết hợp vốn lưu động, lãi giữ lại, lợi nhuận và vốn chủ trên tổng tài sản. Dưới 1,1 là vùng nguy hiểm.")
	z, ok := AltmanZ(qs, i)
	if !ok {
		return c.missing(msgMissing)
	}
	zone := "an toàn"
	switch {
	case z < minAltmanZ:
		zone = "nguy hiểm"
	case z < 2.6:
		zone = "cần chú ý"
	}
	return c.judged(z < minAltmanZ, z, "Z″ = "+vnNum(z, 2)+" — vùng "+zone+".")
}

func checkDebtToEquity(qs []Quarter, i int) Check {
	c := newCheck("debt_equity", GroupHealth, "Nợ vay so với vốn chủ",
		"Tổng vay ngắn hạn và dài hạn chia vốn chủ sở hữu. Trên 2 lần là vay nhiều.")
	eq, ok := qs[i].Get(Equity)
	if !ok {
		return c.missing(msgMissing)
	}
	sd, _ := qs[i].Get(ShortDebt)
	ld, _ := qs[i].Get(LongDebt)
	if eq <= 0 {
		c.Status, c.Detail = Flag, "Vốn chủ sở hữu âm — lỗ đã ăn hết vốn."
		return c
	}
	r := (sd + ld) / eq
	return c.judged(r > maxDebtToEquity, r, "Nợ vay bằng "+vnNum(r, 2)+" lần vốn chủ.")
}

func checkInterestCover(qs []Quarter, i int) Check {
	c := newCheck("interest_cover", GroupHealth, "Khả năng trả lãi vay",
		"Lợi nhuận trước lãi vay và thuế 4 quý chia tiền lãi vay 4 quý. Dưới 1,5 lần là trả lãi khó khăn.")
	pbt, ok1 := ttm(qs, i, PretaxIncome)
	interest, ok2 := ttmOrZero(qs, i, InterestExp)
	if !ok1 || !ok2 {
		return c.missing(msgMissing)
	}
	if interest <= 0 {
		// No interest line is only "no debt" when the balance sheet agrees.
		sd, _ := qs[i].Get(ShortDebt)
		ld, _ := qs[i].Get(LongDebt)
		if sd+ld > 0 {
			return c.missing(msgMissing)
		}
		c.Status, c.Detail = Pass, "Không có chi phí lãi vay."
		return c
	}
	cover := (pbt + interest) / interest
	return c.judged(cover < minInterestCover, cover, "Lợi nhuận trước lãi vay gấp "+vnNum(cover, 1)+" lần tiền lãi.")
}

func checkBeneish(qs []Quarter, i int) Check {
	c := newCheck("beneish", GroupManipulation, "Dấu hiệu xào nấu số liệu",
		"Beneish M-score: 8 chỉ số về phải thu, biên lãi, tài sản, tăng trưởng, khấu hao, chi phí, nợ và lãi dồn tích. Trên −1,78 là giống mẫu các công ty từng làm đẹp báo cáo.")
	m, ok := BeneishM(qs, i)
	if !ok {
		return c.missing(msgNoHistory)
	}
	detail := "Không giống mẫu làm đẹp báo cáo."
	if m > maxBeneishM {
		detail = "Giống mẫu các công ty từng làm đẹp báo cáo — cần đọc kỹ thuyết minh."
	}
	return c.judged(m > maxBeneishM, m, "M = "+vnNum(m, 2)+". "+detail)
}

var coreItems = map[ItemKey]string{
	Revenue: "Doanh thu", NetIncome: "Lãi ròng", CFO: "Dòng tiền kinh doanh", Equity: "Vốn chủ sở hữu",
}

// QuarterLabel renders a fiscal date as "Q3/2025".
func QuarterLabel(t time.Time) string {
	return fmt.Sprintf("Q%d/%d", (int(t.Month())-1)/3+1, t.Year())
}

func checkRevisions(c Company, i int) Check {
	ch := newCheck("revisions", GroupManipulation, "Số liệu bị sửa sau khi công bố",
		"Doanh thu, lãi, dòng tiền hay vốn chủ của 2 năm gần nhất bị thay đổi hơn 5% sau lần công bố đầu tiên.")
	if i < 0 || i >= len(c.Quarters) {
		return ch.missing(msgMissing)
	}
	cutoff := c.Quarters[i].FiscalDate.AddDate(-2, 0, 0)
	var worst *Revision
	worstChange := 0.0
	for k := range c.Revisions {
		r := c.Revisions[k]
		if _, core := coreItems[r.Key]; !core || r.FiscalDate.Before(cutoff) {
			continue
		}
		var chg float64
		switch {
		case r.Old == 0 && r.New == 0:
			continue
		case r.Old == 0:
			chg = 1 // a value appearing from nothing counts as a 100% change
		default:
			chg = math.Abs(r.New-r.Old) / math.Abs(r.Old)
		}
		if chg > worstChange {
			worst, worstChange = &c.Revisions[k], chg
		}
	}
	if worst != nil && worstChange > maxRevisionChange {
		return ch.judged(true, worstChange, fmt.Sprintf("%s %s bị sửa %s%% (ghi nhận %s).",
			coreItems[worst.Key], QuarterLabel(worst.FiscalDate), vnNum(worstChange*100, 0), worst.SeenAt.Format("02/01/2006")))
	}
	// VNDirect keeps no history: "no revisions seen" is evidence only if we were
	// already watching when the latest quarter was published.
	if c.RevisionsTrackedSince.IsZero() || c.RevisionsTrackedSince.After(c.Quarters[i].KnownAt()) {
		since := "gần đây"
		if !c.RevisionsTrackedSince.IsZero() {
			since = c.RevisionsTrackedSince.Format("02/01/2006")
		}
		return ch.missing("Mới theo dõi từ " + since + " — chưa đủ thời gian để biết số liệu có bị sửa hay không.")
	}
	since := c.RevisionsTrackedSince.Format("02/01/2006")
	return ch.judged(false, worstChange, "Không thấy số liệu chính bị sửa đáng kể từ "+since+".")
}
