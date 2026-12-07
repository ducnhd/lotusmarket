package newstag

import (
	"reflect"
	"strings"
	"testing"
)

func TestTickerNamesEmbedded(t *testing.T) {
	names := TickerNames()
	if len(names) < 1500 {
		t.Fatalf("embedded ticker names: got %d, want at least 1500", len(names))
	}
	for _, a := range curatedAliases {
		if a.ticker != "" && names[a.ticker] == "" {
			t.Errorf("curated name %q points at unknown ticker %s", a.name, a.ticker)
		}
	}
}

// Headlines are real, taken from the feeds on 2026-11-20, unless marked
// (constructed).
func TestTag(t *testing.T) {
	tg := NewDefault()
	const vi = "CafeF Chứng khoán"
	cases := []struct {
		name    string
		source  string
		title   string
		summary string
		want    string // comma-separated, sorted; "" = no link
	}{
		// --- symbols of followed companies, written as symbols
		{"bare symbol", vi, "Loạt lãnh đạo cấp cao của PNJ từ nhiệm", "", "PNJ"},
		{"symbol list in headline", vi, "Cổ phiếu đáng chú ý ngày 20/11: NKG, HVN, CTD", "", "CTD,HVN,NKG"},
		{"symbol after cổ phiếu", vi, "Ông Đoàn Văn Hiểu Em muốn bán 2 triệu cổ phiếu MWG", "", "MWG"},
		{"lesser-known symbol opening a headline", vi, "SBG: Siba Group muốn phát hành 200 tỷ đồng trái phiếu chuyển đổi để làm gì?", "", "SBG"},
		{"symbol in parentheses after the name", vi, "ĐHĐCĐ Searefico (SRF): Lượng Backlog đạt kỷ lục 3.000 tỷ đồng", "", "SRF"},
		{"exchange and symbol in the summary", "Vietstock Tăng vốn M&A", "Global Tanker sắp tăng vốn lên 550 tỷ đồng",
			"CTCP Global Tanker (UPCoM: GTX) thông báo triển khai thực hiện phương án phát hành cổ phiếu để trả cổ tức năm 2025.", "GTX"},
		{"cue carried through a list (constructed)", vi, "Khối ngoại gom mạnh cổ phiếu HHP, KSB và BCE", "", "BCE,HHP,KSB"},

		// --- company names
		{"brand name", vi, "Novaland lại lùi thời hạn chào bán cổ phiếu, các chủ nợ phải tiếp tục chờ", "", "NVL"},
		{"brand name, bank", vi, "VietinBank miễn nhiệm một Phó Tổng Giám đốc", "", "CTG"},
		{"old tone placement", vi, "Hoà Phát đặt kế hoạch sản lượng thép kỷ lục", "", "HPG"},
		{"name with generic lead word", vi, "Chứng khoán Rồng Việt bị cơ quan thanh tra phạt hơn 712 triệu đồng", "", "VDS"},
		{"registered name behind a legal form", vi, "Công ty Cổ phần Tập đoàn Dầu khí An Pha (ASP) đính chính thông tin báo cáo tài chính (Kỳ 2)", "", "ASP"},
		{"registered name, short legal form (constructed)", vi, "CTCP Sữa Việt Nam chốt ngày trả cổ tức", "", "VNM"},
		{"subsidiary with its own ticker wins", vi, `Thế "tiến thoái lưỡng nan" của FPT Telecom`, "", "FOX"},
		{"subsidiary, not the parent", vi, "Viglacera Tiên Sơn báo lãi ròng quý 3 tụt dốc 57%", "", "VIT"},
		{"two companies", vi, "Chứng khoán VIX trở thành cổ đông lớn của Viglacera Tiên Sơn", "", "VIT,VIX"},

		// --- traps: no link
		{"currency, not the broker VND", vi, "Vàng thế giới giảm về gần mốc 3,500 USD, tỷ giá 26.300 VND", "", ""},
		{"job title, not C.E.O Group", vi, "CEO Braze Inc bán cổ phiếu trị giá hơn 2,19 triệu USD", "", ""},
		{"the city, not HSC", vi, "Du lịch TP.HCM ước vượt kế hoạch thu sau 11 tháng", "", ""},
		{"legal form MTV", vi, "Công ty TNHH MTV Lọc hóa dầu rao bán tài sản", "", ""},
		{"build-operate-transfer", vi, "Thu phí BOT trên cao tốc tăng 20%", "", ""},
		{"US Department of Commerce in parentheses", "VnBusiness Doanh nghiệp", "Hoa Kỳ công bố thuế chống bán phá giá cuối cùng với tôm Việt Nam",
			"Bộ Thương mại Hoa Kỳ (DOC) công bố kết luận cuối cùng đợt rà soát hành chính lần thứ 20 đối với tôm nước ấm đông lạnh.", ""},
		{"broker quoted as analyst", vi, "SSI Research: Mặt bằng lãi suất ổn định nhưng khó giảm mạnh?", "", ""},
		{"broker symbol without a cue", vi, "Chuyên gia VFS nhận diện 'điểm tụ' của dòng vốn trong chu kỳ đầu tư lớn", "", ""},
		{"broker only in the summary", vi, "Giá nguyên liệu hạ nhiệt doanh nghiệp thép nào sẽ hưởng lợi nhất",
			"Chứng khoán Kỹ Thương dự báo lợi nhuận ngành thép trong năm tới tăng mạnh.", ""},
		{"VNG the company trades as VNZ", vi, "Cổ phiếu VNG tăng trần sau tin lợi nhuận", "", ""},
		{"lowercase common words (constructed)", vi, "Giá gas tăng, người dân đổ xô mua bếp điện; hot girl bán hàng online", "", ""},
		{"symbol inside a longer token", vi, "SSIAM ra mắt quỹ mới, HPGX không phải mã chứng khoán", "", ""},
		{"all-capitals headline says nothing", vi, "TIN NHANH: CÁC MÃ FPT HPG VCB ĐỒNG LOẠT TĂNG MẠNH PHIÊN SÁNG NAY", "", ""},
		{"the bank's insurer is not the bank", vi, "Bảo hiểm BIDV giảm 30% phí bảo hiểm du lịch dịp cuối năm", "", "BIC"},
		{"the bank's broker is not the bank", vi, "Chứng khoán Vietcombank nâng dự báo VN-Index", "", ""},
		{"related headlines appended to the summary", "Vietnam Plus CK", "Phản ứng trái chiều về Trí tuệ Nhân tạo có thể đe dọa tiến độ IPO của Anthropic",
			"Anthropic dự kiến thực hiện IPO vào tuần bắt đầu từ ngày 16/11.<ul><li><a>PGBank sắp chào bán hơn 267 triệu cổ phiếu ra công chúng</a></li><li><a>ABBANK chào bán cổ phiếu ra công chúng</a></li></ul>", ""},
		{"market wrap-up summary lists many symbols", vi, "VN-Index giảm hơn 11 điểm, khối ngoại bán ròng gần 900 tỷ đồng",
			"Khối ngoại bán ròng mạnh nhất cổ phiếu HPG, TCB, VPB, FPT, trong khi mua ròng MWG.", ""},
		{"name does not cross a sentence end (constructed)", vi, "Doanh nghiệp thép lãi lớn nhờ giá Hòa. Phát biểu tại hội nghị, lãnh đạo cho biết", "", ""},
		{"a road, not the sugar company (constructed)", vi, "Thông xe đường Quảng Ngãi - Hoài Nhơn trước Tết", "", ""},
		{"unknown feed is never linked", "Some New Feed", "Hòa Phát báo lãi kỷ lục", "", ""},

		// --- English
		{"English name, Vietnam feed", "VnExpress International", "Vingroup to build 45,000 homes; Hoa Phat ships first rails", "", "HPG,VIC"},
		{"English symbol with exchange", "VnEconomy English", "FPT Corporation (HoSE: FPT) reports record overseas revenue", "", "FPT"},
		{"English symbol needs a cue", "VnExpress International", "FPT, MWG and HPG led gains on Friday", "", ""},
		{"English symbol with cue", "VnExpress International", "Foreign investors dump HPG shares for eighth session", "", "HPG"},
		{"world feed: name only", "Bloomberg Markets", "Vietcombank Plans $1 Billion Share Sale to Mizuho", "", "VCB"},
		{"world feed: three capitals are foreign tickers", "Bloomberg Markets", "RBC, ACB and SSI among lenders hit by new rule (HOSE: ACB)", "", ""},
		{"lowercase 'masan' is not the group (constructed)", "VnExpress International", "The masan dosa is popular in Hanoi", "", ""},
	}
	for _, c := range cases {
		got := strings.Join(tg.Tag(c.source, c.title, c.summary), ",")
		if got != c.want {
			t.Errorf("%s:\n  title   %q\n  summary %q\n  got  %q\n  want %q", c.name, c.title, c.summary, got, c.want)
		}
	}
}

func TestLegalKey(t *testing.T) {
	cases := map[string]string{
		"Công ty Cổ phần Tập đoàn Hòa Phát":           lfGroup + " " + normVN("hòa phát"),
		"Công ty Cổ phần Sữa Việt Nam":                "sữa việt nam",
		"Tập đoàn Vingroup - Công ty CP":              lfGroup + " vingroup",
		"Tổng Công ty Khí Việt Nam - Công ty Cổ phần": lfGeneral + " khí việt nam",
		"Công ty Cổ phần FPT":                         "", // one short word: the symbol rule covers it
		"Công ty Cổ phần 32":                          "",
		"Công ty Cổ phần Vinhomes":                    "vinhomes",
	}
	for name, want := range cases {
		if got := legalKey(name); got != want {
			t.Errorf("legalKey(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestSplitSentences(t *testing.T) {
	got := splitSentences("Lãi 1.000 tỷ tại TP.HCM. Cổ phiếu tăng 5,5%! Hết")
	want := []string{"Lãi 1.000 tỷ tại TP.HCM.", "Cổ phiếu tăng 5,5%!", "Hết"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("splitSentences = %q, want %q", got, want)
	}
}

func TestKindOfFallbacks(t *testing.T) {
	if KindOf("CafeF HPG") != SourceDomestic {
		t.Error("per-ticker CafeF pages must be domestic")
	}
	if KindOf("X: Bloomberg") != SourceUnknown {
		t.Error("an unlisted feed must be unknown")
	}
}
