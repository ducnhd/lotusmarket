// Package newstag links a Vietnamese news article to the listed companies it
// is about and labels material company events, by rule (no model calls, no
// network, standard library only).
//
// Precision comes first: a wrong link puts another company's news on a
// stock's page, which is worse than a missing one. An article is linked to a
// ticker only when
//
//   - it names the company by a distinctive name (the curated names in
//     aliases.go, or the registered name behind a legal form such as "CTCP"), or
//   - it writes the ticker as a standalone uppercase token, and either the
//     ticker belongs to the liquid set and is not also an ordinary word, or
//     the text marks it as a ticker ("cổ phiếu X", "mã X", "(HOSE: X)",
//     "Tên công ty (X)", "X: ..." opening a headline).
//
// Typical use:
//
//	tg := newstag.NewDefault()
//	tickers := tg.Tag("CafeF Chứng khoán", title, summary)
//	label := tg.Classify("CafeF Chứng khoán", title, summary, tickers) // page label
//	alert := tg.AlertFor("CafeF Chứng khoán", title, tickers)          // stricter, headline only
package newstag

import (
	"sort"
	"strings"
)

// SourceKind says how an article from a feed may be linked.
type SourceKind int

const (
	// SourceUnknown feeds are never linked (fail closed).
	SourceUnknown SourceKind = iota
	// SourceDomestic is Vietnamese-language coverage of the Vietnamese market.
	SourceDomestic
	// SourceVietnamEnglish is English-language coverage of Vietnam: names, and
	// symbols only with an explicit cue.
	SourceVietnamEnglish
	// SourceForeignVietnamese is Vietnamese-language coverage of foreign
	// markets (Investing.com VN): Vietnamese company names only. A ticker-like
	// token there is a foreign ticker ("cổ phiếu CAT" is Caterpillar).
	SourceForeignVietnamese
	// SourceWorld is general international coverage: distinctive names only,
	// since three capitals there are foreign tickers and institutions.
	SourceWorld
)

var sourceKinds = map[string]SourceKind{
	// Vietnamese
	"VNExpress": SourceDomestic, "VNEconomy Stock": SourceDomestic, "VNEconomy Finance": SourceDomestic,
	"Thanh Nien": SourceDomestic, "Thanh Nien Chứng khoán": SourceDomestic, "Tuoi Tre": SourceDomestic,
	"VietnamNet": SourceDomestic, "Investing.com VN": SourceForeignVietnamese, "Nguoi Lao Dong": SourceDomestic,
	"Vietnam Plus CK": SourceDomestic, "Vietnam Plus Doanh nghiệp": SourceDomestic, "Dantri Fica CK": SourceDomestic,
	"Dan Tri Kinh doanh": SourceDomestic,
	"CafeF Chứng khoán":  SourceDomestic, "CafeF Doanh nghiệp": SourceDomestic, "CafeF Ngân hàng": SourceDomestic,
	"Vietstock Cổ phiếu": SourceDomestic, "Vietstock Phân tích": SourceDomestic, "Vietstock Tin DN": SourceDomestic,
	"Vietstock CBTT": SourceDomestic, "Vietstock CBTT bất thường": SourceDomestic, "Vietstock CBTT định kỳ": SourceDomestic,
	"Vietstock CĐ nội bộ": SourceDomestic, "Vietstock Chứng khoán": SourceDomestic, "Vietstock Doanh nghiệp": SourceDomestic,
	"Vietstock Cổ tức": SourceDomestic, "Vietstock Tăng vốn M&A": SourceDomestic, "Vietstock Nhân vật": SourceDomestic,
	"Vietstock Trái phiếu DN": SourceDomestic, "Vietstock Phân tích cơ bản": SourceDomestic, "Vietstock Ngân hàng": SourceDomestic,
	"VietnamBiz CK": SourceDomestic, "VnBusiness CK": SourceDomestic, "VnBusiness Doanh nghiệp": SourceDomestic,
	"VnBusiness Ngân hàng": SourceDomestic, "Bao Dau Tu": SourceDomestic, "CafeBiz CK": SourceDomestic,
	"KTCK SSC": SourceDomestic, "KTCK Doanh nghiệp": SourceDomestic, "VNExpress Doanh nghiệp": SourceDomestic,
	"Tin nhanh CK Chứng khoán": SourceDomestic, "Tin nhanh CK Doanh nghiệp": SourceDomestic,
	"Nguoi Quan Sat Chứng khoán": SourceDomestic, "Nguoi Quan Sat Doanh nghiệp": SourceDomestic,
	"Nguoi Quan Sat Ngân hàng": SourceDomestic,
	"Stockbiz Doanh nghiệp":    SourceDomestic, "Stockbiz Thị trường": SourceDomestic,
	"Markettimes Tài chính": SourceDomestic, "TTTC Tiền tệ Chứng khoán": SourceDomestic,
	"Mekong ASEAN Chứng khoán": SourceDomestic, "Mekong ASEAN Doanh nghiệp": SourceDomestic,
	"DDDN Chứng khoán": SourceDomestic, "Nhip song KD Tài chính": SourceDomestic,
	// English, about Vietnam
	"VnExpress International": SourceVietnamEnglish, "VnEconomy English": SourceVietnamEnglish,
	"VietnamPlus English": SourceVietnamEnglish, "Google News Vietnam Stocks": SourceVietnamEnglish,
	// English, general
	"Bloomberg Markets": SourceWorld, "CNBC Markets": SourceWorld, "CNBC World": SourceWorld,
	"MarketWatch Top": SourceWorld, "Google Finance News": SourceWorld, "Yahoo Finance": SourceWorld,
	"SCMP Business": SourceWorld, "FinanceAsia": SourceWorld, "Nikkei Asia": SourceWorld,
	"Business Times ASEAN": SourceWorld,
}

// KindOf returns how articles from the named feed may be linked.
func KindOf(source string) SourceKind {
	if k, ok := sourceKinds[source]; ok {
		return k
	}
	// Per-ticker CafeF feeds are named "CafeF <TICKER>".
	if strings.HasPrefix(source, "CafeF ") {
		return SourceDomestic
	}
	return SourceUnknown
}

// viText reports whether the feed is written in Vietnamese.
func viText(k SourceKind) bool { return k == SourceDomestic || k == SourceForeignVietnamese }

// IsEnglish reports whether the feed publishes in English.
func IsEnglish(source string) bool {
	k := KindOf(source)
	return k == SourceVietnamEnglish || k == SourceWorld
}

type nameEntry struct {
	keys   []string // normalised tokens
	caps   []bool   // whether the text must capitalise this token
	ticker string   // "" = a name to skip
}

// Tagger finds the listed companies an article names. It is immutable after
// construction and safe for concurrent use.
type Tagger struct {
	known map[string]bool
	bare  map[string]bool
	vi    map[string][]nameEntry     // curated names, keyed by first token
	en    map[string][]nameEntry     // curated names without diacritics
	legal map[string]string          // canonical registered name -> ticker
	words map[string]map[string]bool // ticker -> distinctive words of its registered name
}

// NewDefault builds a tagger from the data compiled into the package: the
// embedded registered company names (TickerNames) and DefaultLiquid.
func NewDefault() *Tagger {
	return New(TickerNames(), DefaultLiquid())
}

// New builds a tagger. names maps every known ticker to its registered
// company name; liquid lists the tickers whose bare symbol may be trusted.
func New(names map[string]string, liquid []string) *Tagger {
	t := &Tagger{
		known: make(map[string]bool, len(names)),
		bare:  map[string]bool{},
		vi:    map[string][]nameEntry{},
		en:    map[string][]nameEntry{},
		legal: map[string]string{},
		words: make(map[string]map[string]bool, len(names)),
	}
	for tk, name := range names {
		t.known[tk] = true
		ws := map[string]bool{}
		for _, tok := range tokenizeNews(name) {
			if len(tok.fold) >= 3 && !genericNameWord[tok.fold] {
				ws[tok.fold] = true
			}
		}
		t.words[tk] = ws
	}
	for _, tk := range liquid {
		if t.known[tk] && !cueOnlySymbols[tk] && !brokerSymbols[tk] && !neverSymbols[tk] {
			t.bare[tk] = true
		}
	}
	for _, a := range curatedAliases {
		if a.ticker != "" && !t.known[a.ticker] {
			continue
		}
		toks := tokenizeNews(a.name)
		if len(toks) == 0 {
			continue
		}
		vi := nameEntry{ticker: a.ticker}
		en := nameEntry{ticker: a.ticker}
		lead := true
		for _, tok := range toks {
			if lead && !genericLead[tok.low] {
				lead = false
			}
			vi.keys = append(vi.keys, tok.low)
			vi.caps = append(vi.caps, tok.capitalised() && !lead)
			en.keys = append(en.keys, tok.fold)
			en.caps = append(en.caps, tok.capitalised())
		}
		t.vi[vi.keys[0]] = append(t.vi[vi.keys[0]], vi)
		if a.en {
			t.en[en.keys[0]] = append(t.en[en.keys[0]], en)
		}
	}
	for _, idx := range []map[string][]nameEntry{t.vi, t.en} {
		for k := range idx {
			sort.SliceStable(idx[k], func(i, j int) bool { return len(idx[k][i].keys) > len(idx[k][j].keys) })
		}
	}
	dup := map[string]bool{}
	for tk, name := range names {
		key := legalKey(name)
		if key == "" {
			continue
		}
		if prev, ok := t.legal[key]; ok && prev != tk {
			dup[key] = true
			continue
		}
		t.legal[key] = tk
	}
	for k := range dup {
		delete(t.legal, k)
	}
	return t
}

// genericLead are the descriptive words a curated name may start with. They
// are matched in any case ("thép Nam Kim", "Thép Nam Kim"); the words after
// them must be capitalised as in the name.
var genericLead = map[string]bool{
	"tập": true, "đoàn": true, "chứng": true, "khoán": true, "ngân": true, "hàng": true,
	"thép": true, "nhựa": true, "tôn": true, "đạm": true, "nhà": true, "đầu": true, "tư": true,
	"bất": true, "động": true, "sản": true, "hóa": true, "chất": true, "bảo": true, "hiểm": true,
	"đô": true, "thị": true, "thủy": true, "giao": true, "thông": true, "lọc": true, "dầu": true,
	"cơ": true, "điện": true, "lạnh": true, "vàng": true, "bạc": true, "đá": true, "quý": true,
}

// genericNameWord are words (without diacritics) too common in company names
// to show that a name and a symbol belong together.
var genericNameWord = map[string]bool{
	"cong": true, "phan": true, "tap": true, "doan": true, "tong": true, "ngan": true, "hang": true,
	"thuong": true, "mai": true, "dau": true, "phat": true, "trien": true, "xay": true, "dung": true,
	"viet": true, "nam": true, "dich": true, "san": true, "xuat": true, "kinh": true, "doanh": true,
	"quoc": true, "hop": true, "bao": true, "hiem": true, "chung": true, "khoan": true, "nhap": true,
	"khau": true, "van": true, "tai": true, "che": true, "bien": true, "nghiep": true, "nghe": true,
	"lieu": true, "vat": true, "khoang": true, "luong": true, "nang": true, "thanh": true, "pho": true,
	"mien": true, "bac": true, "trung": true, "group": true, "corp": true, "holdings": true,
	"tnhh": true, "mot": true, "vien": true, "tmcp": true, "ctcp": true, "the": true, "and": true,
	"khi": true, "dien": true, "luc": true, "hoa": true, "chat": true, "nha": true, "dat": true,
	"dong": true, "tay": true, "moi": true, "gioi": true, "chinh": true, "quan": true, "tin": true,
}

// nameNearby reports whether one of the few words before position i belongs
// to the registered name of ticker. It is what separates "Bảo Minh (BMI)" from
// "Bộ Thương mại Hoa Kỳ (DOC)": DOC is a listed ticker, but nothing in front
// of the parenthesis is its company.
func (t *Tagger) nameNearby(toks []newsToken, i int, ticker string) bool {
	ws := t.words[ticker]
	for j := i - 1; j >= 0 && j >= i-6; j-- {
		if ws[toks[j].fold] {
			return true
		}
	}
	return false
}

// ownedBy reports whether the words before position i make what follows the
// name of a subsidiary: "Bảo hiểm BIDV", "Chứng khoán Vietcombank" are not the
// bank.
func ownedBy(toks []newsToken, i int) bool {
	if i < 2 || strings.TrimSpace(toks[i].sep) != "" {
		return false
	}
	a, b := toks[i-2].low, toks[i-1].low
	return (a == "chứng" && b == wKhoan) || (a == "bảo" && b == "hiểm") || (a == "lý" && b == wQuy)
}

func init() {
	// The tables are written in ordinary spelling; comparisons use normVN.
	for _, lf := range legalForms {
		for i, w := range lf.words {
			lf.words[i] = normVN(w)
		}
	}
	for k := range genericLead {
		if n := normVN(k); n != k {
			genericLead[n] = true
		}
	}
}

var (
	wKhoan = normVN("khoán")
	wPhieu = normVN("phiếu")
	wQuy   = normVN("quỹ")
)

// Canonical legal-form markers.
const (
	lfCompany = "\x00ctcp"
	lfGeneral = "\x00tct"
	lfBank    = "\x00nhtmcp"
	lfGroup   = "\x00td"
)

var legalForms = []struct {
	words []string
	canon string
}{
	{[]string{"ngân", "hàng", "thương", "mại", "cổ", "phần"}, lfBank},
	{[]string{"ngân", "hàng", "tmcp"}, lfBank},
	{[]string{"tổng", "công", "ty", "cổ", "phần"}, lfGeneral},
	{[]string{"tổng", "công", "ty"}, lfGeneral},
	{[]string{"tổng", "ctcp"}, lfGeneral},
	{[]string{"công", "ty", "cổ", "phần"}, lfCompany},
	{[]string{"công", "ty", "cp"}, lfCompany},
	{[]string{"ctcp"}, lfCompany},
	{[]string{"tập", "đoàn"}, lfGroup},
}

type canonTok struct {
	key  string
	last int // index of the last source token it covers
}

// canonicalise replaces legal forms with single markers so that "Công ty Cổ
// phần", "Công ty CP" and "CTCP" compare equal.
func canonicalise(toks []newsToken) []canonTok {
	out := make([]canonTok, 0, len(toks))
	for i := 0; i < len(toks); {
		matched := false
		for _, lf := range legalForms {
			if i+len(lf.words) > len(toks) {
				continue
			}
			ok := true
			for j, w := range lf.words {
				if toks[i+j].low != w {
					ok = false
					break
				}
			}
			if ok {
				out = append(out, canonTok{key: lf.canon, last: i + len(lf.words) - 1})
				i += len(lf.words)
				matched = true
				break
			}
		}
		if !matched {
			out = append(out, canonTok{key: toks[i].low, last: i})
			i++
		}
	}
	return out
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// legalKey turns a registered company name into the key matched after a legal
// form in text, or "" when the name is too short to be distinctive.
//
// "Công ty Cổ phần Tập đoàn Hòa Phát" -> "<td> hòa phát" (matches "CTCP Tập
// đoàn Hòa Phát" and "Tập đoàn Hòa Phát"); "Công ty Cổ phần Sữa Việt Nam" ->
// "sữa việt nam", which matches only behind "CTCP"/"Công ty Cổ phần", never
// the bare phrase.
func legalKey(name string) string {
	var keys []string
	for _, c := range canonicalise(tokenizeNews(name)) {
		if c.key == lfCompany {
			continue
		}
		keys = append(keys, c.key)
	}
	plain := 0
	single := ""
	for _, k := range keys {
		if !strings.HasPrefix(k, "\x00") {
			plain++
			single = k
		}
	}
	if plain >= 2 || (plain == 1 && isASCII(single) && len(single) >= 5) {
		return strings.Join(keys, " ")
	}
	return ""
}

const maxLegalNameTokens = 16

var exchangeWords = map[string]bool{"hose": true, "hsx": true, "hnx": true, "upcom": true}

// mentions returns the tickers named in one piece of text. title enables the
// "X: ..." headline form.
func (t *Tagger) mentions(kind SourceKind, text string, title bool) []string {
	return t.find(kind, text, title, false)
}

// span is one place where a company is named: tokens [from, to).
type span struct {
	ticker   string
	from, to int
}

// find is mentions with a switch: explicitOnly drops bare symbols, keeping
// company names and symbols the text itself marks as tickers.
func (t *Tagger) find(kind SourceKind, text string, title, explicitOnly bool) []string {
	_, spans := t.locate(kind, text, title, explicitOnly)
	if len(spans) == 0 {
		return nil
	}
	set := map[string]bool{}
	for _, sp := range spans {
		set[sp.ticker] = true
	}
	out := make([]string, 0, len(set))
	for tk := range set {
		out = append(out, tk)
	}
	sort.Strings(out)
	return out
}

// locate returns the tokens of text and every place a company is named.
func (t *Tagger) locate(kind SourceKind, text string, title, explicitOnly bool) ([]newsToken, []span) {
	if kind == SourceUnknown || text == "" {
		return nil, nil
	}
	toks := tokenizeNews(text)
	if len(toks) == 0 {
		return nil, nil
	}
	used := make([]bool, len(toks))
	var spans []span

	// 1. Curated names, longest first.
	idx := t.vi
	if !viText(kind) {
		idx = t.en
	}
	for i := 0; i < len(toks); i++ {
		if used[i] {
			continue
		}
		first := toks[i].low
		if !viText(kind) {
			first = toks[i].fold
		}
		for _, e := range idx[first] {
			if i+len(e.keys) > len(toks) {
				continue
			}
			ok := true
			for j, k := range e.keys {
				tok := toks[i+j]
				have := tok.low
				if !viText(kind) {
					have = tok.fold
				}
				if have != k || used[i+j] || (e.caps[j] && !tok.capitalised()) {
					ok = false
					break
				}
				// A name does not run across a sentence or clause boundary.
				if j > 0 && strings.ContainsAny(tok.sep, ".,;:!?()\n") {
					ok = false
					break
				}
			}
			if !ok {
				continue
			}
			for j := range e.keys {
				used[i+j] = true
			}
			if e.ticker != "" && (brokerSymbols[e.ticker] || !(viText(kind) && ownedBy(toks, i))) {
				spans = append(spans, span{e.ticker, i, i + len(e.keys)})
			}
			break
		}
	}

	// 2. Registered names behind a legal form (Vietnamese text only).
	if viText(kind) {
		canon := canonicalise(toks)
		for i := 0; i < len(canon); i++ {
			start := i
			switch canon[i].key {
			case lfCompany:
				start = i + 1
			case lfGeneral, lfBank, lfGroup:
			default:
				continue
			}
			maxLen := len(canon) - start
			if maxLen > maxLegalNameTokens {
				maxLen = maxLegalNameTokens
			}
			for l := maxLen; l >= 1; l-- {
				keys := make([]string, l)
				for j := 0; j < l; j++ {
					keys[j] = canon[start+j].key
				}
				tk, ok := t.legal[strings.Join(keys, " ")]
				if !ok {
					continue
				}
				// The name must end here: a capitalised word right after it
				// means a longer, different company name.
				if next := canon[start+l-1].last + 1; next < len(toks) &&
					strings.TrimSpace(toks[next].sep) == "" && toks[next].capitalised() {
					break
				}
				// "Bảo hiểm Ngân hàng TMCP ..." is the bank's insurer, not the bank.
				first := canon[i].last
				if i > 0 {
					first = canon[i-1].last + 1
				}
				if !ownedBy(toks, first) {
					spans = append(spans, span{tk, canon[i].last, canon[start+l-1].last + 1})
				}
				for j := canon[i].last; j <= canon[start+l-1].last; j++ {
					used[j] = true
				}
				break
			}
		}
	}

	// 3. Symbols.
	if kind == SourceDomestic || kind == SourceVietnamEnglish {
		shouty := isShouty(toks)
		paren := parenGroups(toks)
		cued := make([]bool, len(toks))
		for i, tok := range toks {
			if used[i] || !tok.isSymbolShape() || !t.known[tok.raw] || neverSymbols[tok.raw] || ownedBy(toks, i) {
				continue
			}
			// "VNM ETF" is a fund that carries the letters, not the company.
			if !isFundTicker(tok.raw) && ((i+1 < len(toks) && toks[i+1].low == "etf") || (i > 0 && toks[i-1].low == "etf")) {
				continue
			}
			word := wordCue(toks, i, kind)
			// A cue carries through a list: "cổ phiếu HPG, NKG và HSG".
			if !word && i >= 1 && cued[i-1] && strings.TrimSpace(tok.sep) == "," {
				word = true
			}
			if !word && i >= 2 && cued[i-2] && toks[i-1].low == "và" {
				word = true
			}
			// "SBG: Siba Group muốn…" opens with the symbol and then names the
			// company; "ABS: Thanh tra Chính phủ vào cuộc" does not.
			lead := title && i == 0 && len(toks) > 1 && leadSep(toks[1].sep) && t.nameFollows(toks, i, tok.raw)
			accept := false
			switch {
			case paren[i] == parenExchange:
				accept = true
			case shouty:
				// In a line of capitals neither the symbol nor "MÃ" means anything.
			case word:
				accept = true
			case isFundTicker(tok.raw):
				// FUEVN100, E1VFVN30: no word or foreign ticker looks like these.
				accept = kind == SourceDomestic
			case cueOnlySymbols[tok.raw] || brokerSymbols[tok.raw]:
			case kind == SourceVietnamEnglish:
				accept = t.bare[tok.raw] && paren[i] == parenSymbols
			case t.bare[tok.raw]:
				accept = !explicitOnly || paren[i] == parenSymbols
			default:
				accept = lead || (paren[i] == parenSymbols && t.nameNearby(toks, i, tok.raw))
			}
			if accept {
				spans = append(spans, span{tok.raw, i, i + 1})
				cued[i] = word || paren[i] != parenNone
			}
		}
	}
	return toks, spans
}

func isFundTicker(s string) bool {
	return strings.HasPrefix(s, "FUE") || strings.HasPrefix(s, "E1VF")
}

// nameFollows reports whether one of the few words after position i belongs
// to the registered name of ticker.
func (t *Tagger) nameFollows(toks []newsToken, i int, ticker string) bool {
	ws := t.words[ticker]
	for j := i + 1; j < len(toks) && j <= i+8; j++ {
		if ws[toks[j].fold] {
			return true
		}
	}
	return false
}

func leadSep(sep string) bool {
	s := strings.TrimSpace(sep)
	return s == ":" || s == "-" || s == "–" || s == "—"
}

// wordCue reports whether the words around token i mark it as a ticker.
func wordCue(toks []newsToken, i int, kind SourceKind) bool {
	prev := func(n int) string {
		if i-n < 0 {
			return ""
		}
		return toks[i-n].low
	}
	// The cue must be directly attached: no punctuation in between.
	if i > 0 && strings.TrimSpace(toks[i].sep) == "" {
		switch {
		case prev(1) == "mã", prev(1) == "cp":
			return true
		case prev(1) == wPhieu && prev(2) == "cổ":
			return true
		case prev(1) == "ck" && prev(2) == "mã":
			return true
		case prev(1) == wKhoan && prev(2) == "chứng" && prev(3) == "mã":
			return true
		}
		if kind == SourceVietnamEnglish {
			if prev(1) == "ticker" || (prev(1) == "of" && prev(2) == "shares") {
				return true
			}
		}
	}
	if kind == SourceVietnamEnglish && i+1 < len(toks) && strings.TrimSpace(toks[i+1].sep) == "" {
		switch toks[i+1].low {
		case "shares", "stock", "stocks":
			return true
		}
	}
	return false
}

const (
	parenNone = iota
	// parenSymbols: the parentheses hold nothing but symbols, "(BMI)", "(HPG, NKG)".
	parenSymbols
	// parenExchange: they also name the exchange or say "mã": "(HOSE: GAS)".
	parenExchange
)

// parenGroups classifies each token by the parenthesised group it sits in.
// Only short groups made entirely of symbols (and exchange words) count, which
// is how the Vietnamese press writes a ticker after a company name.
func parenGroups(toks []newsToken) []int {
	out := make([]int, len(toks))
	for i := 0; i < len(toks); i++ {
		if !strings.HasSuffix(strings.TrimSpace(toks[i].sep), "(") {
			continue
		}
		end, closed := i, false
		for j := i; j < len(toks) && j < i+6; j++ {
			if j > i && strings.ContainsAny(toks[j].sep, "()") {
				closed = strings.HasPrefix(strings.TrimSpace(toks[j].sep), ")")
				break
			}
			end = j
			if j+1 == len(toks) {
				closed = true // text ends inside or right after the group
			}
		}
		if !closed {
			continue
		}
		kind, symbols, ok := parenSymbols, 0, true
		for j := i; j <= end; j++ {
			switch {
			case exchangeWords[toks[j].low] || toks[j].low == "mã" || toks[j].low == "ck":
				kind = parenExchange
			case toks[j].isSymbolShape():
				symbols++
			default:
				ok = false
			}
		}
		if !ok || symbols == 0 || symbols > 4 {
			continue
		}
		for j := i; j <= end; j++ {
			out[j] = kind
		}
		i = end
	}
	return out
}

// isShouty reports whether the text is mostly capitals, where an uppercase
// token says nothing about being a ticker.
func isShouty(toks []newsToken) bool {
	total, upper := 0, 0
	for _, tok := range toks {
		up, lo := strings.ToUpper(tok.raw), strings.ToLower(tok.raw)
		if up == lo || len([]rune(tok.raw)) < 2 {
			continue // digits, single letters
		}
		total++
		if tok.raw == up {
			upper++
		}
	}
	return total >= 6 && upper*2 > total
}

// maxSummaryTickers is the most distinct companies a summary may name and
// still add links: a market wrap-up lists a dozen symbols and is about none.
const maxSummaryTickers = 2

// Tag returns the tickers an article is about, sorted.
//
// The headline decides. The summary adds a company only when it names it
// explicitly (by name, or as a marked ticker such as "(HOSE: GAS)"; a bare
// symbol in running text is not enough there) and names at most two. A
// securities company is never added from the summary: there it is usually the
// analyst being quoted.
func (t *Tagger) Tag(source, title, summary string) []string {
	kind := KindOf(source)
	if kind == SourceUnknown {
		return nil
	}
	set := map[string]bool{}
	for _, tk := range t.find(kind, plainNewsText(title), true, false) {
		set[tk] = true
	}
	extra := map[string]bool{}
	for _, s := range splitSentences(leadBlock(summary)) {
		for _, tk := range t.find(kind, s, false, true) {
			extra[tk] = true
		}
	}
	if len(extra) <= maxSummaryTickers {
		for tk := range extra {
			if !brokerSymbols[tk] {
				set[tk] = true
			}
		}
	}
	if len(set) == 0 {
		return nil
	}
	out := make([]string, 0, len(set))
	for tk := range set {
		out = append(out, tk)
	}
	sort.Strings(out)
	return out
}
