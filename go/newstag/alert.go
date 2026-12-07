package newstag

import (
	"sort"
	"strings"
)

// Alert-level labels.
//
// The page label (Classify) only has to say what an article is about. An
// alert interrupts the reader, so it needs more: the trigger must be in the
// HEADLINE, in one of the constructions listed below, with the linked company
// as its target. Everyday words on their own (thanh tra, xử phạt, phá sản,
// vỡ nợ, arrest, bankrupt) never alert: "Khách vay BIDV vỡ nợ" is about the
// borrower, "Thanh tra thuế tại Hòa Phát không phát hiện sai phạm" is good
// news, "Vinamilk kiến nghị xử phạt hàng giả" has Vinamilk asking.
//
// alertRule is one construction. before = the company is named BEFORE the
// trigger ("<company> bị xử phạt"); otherwise it follows it ("khởi tố …
// <company>"), at most reach words away.
type alertRule struct {
	cat     string
	seq     string
	then    []string
	gap     int
	notNext []string
	before  bool
	reach   int // words allowed between company and trigger (default alertReach)
}

const alertReach = 6

var alertRulesVI = []alertRule{
	// legal: "<company> bị …"
	{cat: CatLegal, seq: "bị xử phạt", before: true},
	{cat: CatLegal, seq: "bị phạt", before: true},
	{cat: CatLegal, seq: "bị khởi tố", before: true},
	{cat: CatLegal, seq: "bị truy tố", before: true},
	{cat: CatLegal, seq: "bị bắt tạm giam", before: true},
	{cat: CatLegal, seq: "bị tạm giam", before: true},
	{cat: CatLegal, seq: "bị bắt", notNext: []string{"buộc", "chước", "kịp", "gặp", "nạt"}, before: true},
	{cat: CatLegal, seq: "bị truy thu thuế", before: true},
	{cat: CatLegal, seq: "bị truy thu", before: true},
	{cat: CatLegal, seq: "bị cưỡng chế thuế", before: true},
	{cat: CatLegal, seq: "bị thanh tra", before: true},
	{cat: CatLegal, seq: "bị cấm xuất cảnh", before: true},
	// legal: "khởi tố … <company>", "xử phạt <company>"
	{cat: CatLegal, seq: "khởi tố"},
	{cat: CatLegal, seq: "truy tố"},
	{cat: CatLegal, seq: "bắt tạm giam"},
	{cat: CatLegal, seq: "xử phạt", reach: 1},
	{cat: CatLegal, seq: "truy thu thuế", reach: 2},
	{cat: CatLegal, seq: "cưỡng chế thuế", reach: 2},
	// listing
	{cat: CatListing, seq: "bị đình chỉ giao dịch", before: true},
	{cat: CatListing, seq: "bị tạm ngừng giao dịch", before: true},
	{cat: CatListing, seq: "bị hạn chế giao dịch", before: true},
	{cat: CatListing, seq: "bị hủy niêm yết", before: true},
	{cat: CatListing, seq: "bị hủy bỏ niêm yết", before: true},
	{cat: CatListing, seq: "bị hủy đăng ký giao dịch", before: true},
	{cat: CatListing, seq: "vào diện kiểm soát", before: true},
	{cat: CatListing, seq: "vào diện cảnh báo", before: true},
	{cat: CatListing, seq: "vào diện hạn chế giao dịch", before: true},
	{cat: CatListing, seq: "duy trì diện", then: []string{"cảnh báo", "kiểm soát", "hạn chế giao dịch"}, before: true},
	{cat: CatListing, seq: "hủy niêm yết", reach: 4},
	{cat: CatListing, seq: "đình chỉ giao dịch", reach: 3},
	{cat: CatListing, seq: "hạn chế giao dịch", reach: 3},
	{cat: CatListing, seq: "tạm ngừng giao dịch", reach: 3},
	// audit
	{cat: CatAudit, seq: "bị từ chối đưa ra ý kiến", before: true},
	{cat: CatAudit, seq: "bị kiểm toán từ chối", before: true},
	{cat: CatAudit, seq: "chậm nộp báo cáo", before: true},
	{cat: CatAudit, seq: "chậm công bố báo cáo", before: true},
	{cat: CatAudit, seq: "chậm nộp bctc", before: true},
	{cat: CatAudit, seq: "chậm công bố bctc", before: true},
	{cat: CatAudit, seq: "ý kiến ngoại trừ", reach: 8},
	{cat: CatAudit, seq: "từ chối đưa ra ý kiến", reach: 8},
	// debt
	{cat: CatDebt, seq: "chậm trả", then: []string{"trái phiếu", "gốc", "lãi", "nợ"}, gap: 3, before: true},
	{cat: CatDebt, seq: "chậm thanh toán", then: []string{"trái phiếu", "gốc", "lãi", "nợ"}, gap: 3, before: true},
	{cat: CatDebt, seq: "mất khả năng thanh toán", before: true},
	{cat: CatDebt, seq: "nộp đơn phá sản", before: true},
	{cat: CatDebt, seq: "tuyên bố phá sản", before: true},
	{cat: CatDebt, seq: "bị mở thủ tục phá sản", before: true},
	{cat: CatDebt, seq: "mở thủ tục phá sản", reach: 5},
}

var alertRulesEN = []alertRule{
	{cat: CatLegal, seq: "fined", before: true},
	{cat: CatLegal, seq: "arrested", before: true},
	{cat: CatLegal, seq: "detained", before: true},
	{cat: CatLegal, seq: "prosecuted", before: true},
	{cat: CatLegal, seq: "indicted", before: true},
	{cat: CatLegal, seq: "under investigation", before: true},
	{cat: CatListing, seq: "delisted", before: true},
	{cat: CatListing, seq: "faces delisting", before: true},
	{cat: CatListing, seq: "suspended from trading", before: true},
	{cat: CatAudit, seq: "qualified opinion", reach: 6},
	{cat: CatAudit, seq: "disclaimer of opinion", reach: 6},
	{cat: CatDebt, seq: "defaults on", before: true},
	{cat: CatDebt, seq: "defaulted on", before: true},
	{cat: CatDebt, seq: "files for bankruptcy", before: true},
	{cat: CatDebt, seq: "filed for bankruptcy", before: true},
	{cat: CatDebt, seq: "declared bankrupt", before: true},
	{cat: CatDebt, seq: "declared insolvent", before: true},
}

// Words that make someone else the target ("khách hàng Techcombank bị bắt",
// "KIDO rival files for bankruptcy") or make the company the one asking
// ("Vinamilk kiến nghị xử phạt …").
var alertBlockersVI = [][]string{
	{"khách", "hàng"}, {"khách", "vay"}, {"hành", "khách"}, {"nhân", "viên", "cũ"}, {"cựu", "nhân", "viên"},
	{"giả", "danh"}, {"mạo", "danh"}, {"đối", "tác"}, {"đối", "thủ"},
	{"kiến", "nghị"}, {"đề", "nghị"}, {"yêu", "cầu"},
}
var alertBlockersEN = [][]string{
	{"rival"}, {"rivals"}, {"competitor"}, {"customer"}, {"customers"}, {"client"}, {"clients"},
	{"former", "employee"}, {"ex", "employee"}, {"borrower"}, {"supplier"},
}

// Words after the trigger that turn it into a non-event.
var alertUndoVI = [][]string{
	{"không", "phát", "hiện"}, {"không", "có", "sai", "phạm"}, {"thành", "công"}, {"chấp", "hành", "tốt"}, {"bác", "bỏ"},
}
var alertUndoEN = [][]string{{"cleared"}, {"dismissed"}, {"overturned"}}

var alertCounterparty = map[string]bool{"vào": true, "với": true, "cho": true, "từ": true, "into": true, "with": true, "from": true}

const (
	alertBlockerLookback = 4
	alertUndoLookahead   = 8
)

type compiledAlert struct {
	alertRule
	ct compiledTrigger
}

var compiledAlertVI, compiledAlertEN = compileAlerts(alertRulesVI), compileAlerts(alertRulesEN)

func compileAlerts(rules []alertRule) []compiledAlert {
	out := make([]compiledAlert, len(rules))
	for i, r := range rules {
		ct := compileTriggers([]trigger{{cat: r.cat, seq: r.seq, then: r.then, gap: r.gap, notNext: r.notNext}})[0]
		if r.reach == 0 {
			r.reach = alertReach
		}
		out[i] = compiledAlert{alertRule: r, ct: ct}
	}
	return out
}

func init() {
	for _, table := range [][][]string{alertBlockersVI, alertUndoVI} {
		for _, seq := range table {
			for i, w := range seq {
				seq[i] = normVN(w)
			}
		}
	}
}

func anySeqIn(toks []newsToken, from, to int, table [][]string) bool {
	if from < 0 {
		from = 0
	}
	if to > len(toks) {
		to = len(toks)
	}
	for i := from; i < to; i++ {
		for _, seq := range table {
			if i+len(seq) <= to && seqAt(toks, i, seq) {
				return true
			}
		}
	}
	return false
}

func clauseBreak(toks []newsToken, from, to int) bool {
	for i := from; i < to && i < len(toks); i++ {
		if i > 0 && strings.ContainsAny(toks[i].sep, ",;:") {
			return true
		}
	}
	return false
}

// AlertFor returns the alert-level label of a headline for the linked
// tickers, or nil. Only the legal, listing, audit and debt categories alert.
func (t *Tagger) AlertFor(source, title string, tickers []string) *Material {
	kind := KindOf(source)
	if kind == SourceUnknown || len(tickers) == 0 {
		return nil
	}
	linked := map[string]bool{}
	for _, tk := range tickers {
		linked[tk] = true
	}
	english := !viText(kind)
	rules, blockers, undo := compiledAlertVI, alertBlockersVI, alertUndoVI
	if english {
		rules, blockers, undo = compiledAlertEN, alertBlockersEN, alertUndoEN
	}

	toks, spans := t.locate(kind, plainNewsText(title), true, false)
	named := map[string]bool{}
	for _, sp := range spans {
		named[sp.ticker] = true
	}
	if len(named) == 0 || len(named) > maxSentenceCos {
		return nil
	}

	type hit struct {
		phrase  string
		tickers map[string]bool
	}
	hits := map[string]*hit{}
	for _, r := range rules {
		for at := range toks {
			end := r.ct.matchAt(toks, at)
			if end < 0 || negated(toks, at, english) || anySeqIn(toks, end, end+alertUndoLookahead, undo) {
				continue
			}
			// Listing alerts are about the company's own shares, as the page
			// label is (bond and warrant delistings, moves to HOSE excluded).
			if r.cat == CatListing && (!listingAbout(toks) || quantityAt(toks, end)) {
				continue
			}
			for _, sp := range spans {
				if !linked[sp.ticker] {
					continue
				}
				var from, to int // the words between the company and the trigger
				if r.before {
					from, to = sp.to, at
				} else {
					from, to = end, sp.from
				}
				if to < from || to-from > r.reach {
					continue
				}
				// The words between must not start a new clause, name another
				// organisation, or shift the target.
				// A company after a comma is the target of "khởi tố" ("Chủ tịch
				// … bị khởi tố, PC1 …" is PC1's chairman), but not of a
				// delisting ("KSS hủy niêm yết, BIDV có méo mặt …").
				if (r.before || r.cat == CatListing) && clauseBreak(toks, from, to+1) {
					continue
				}
				if t.foreignSubject(kind, toks, from, to, linked) {
					continue
				}
				// "… bị khởi tố, khoản đầu tư 900 tỷ vào HPG": the company is
				// only where the money went.
				if !r.before && possessed(toks, spans, sp, alertCounterparty) {
					continue
				}
				first := from
				if r.before {
					first = sp.from
				}
				if anySeqIn(toks, first-alertBlockerLookback, to, blockers) {
					continue
				}
				h := hits[r.cat]
				if h == nil {
					h = &hit{phrase: joinRaw(toks, at, end), tickers: map[string]bool{}}
					hits[r.cat] = h
				}
				h.tickers[sp.ticker] = true
			}
		}
	}
	for _, cat := range categoryOrder {
		h := hits[cat]
		if h == nil || !AlertCategories[cat] {
			continue
		}
		m := &Material{Category: cat, Phrase: h.phrase}
		for tk := range h.tickers {
			m.Tickers = append(m.Tickers, tk)
		}
		sort.Strings(m.Tickers)
		return m
	}
	return nil
}
