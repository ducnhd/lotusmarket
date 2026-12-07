package newstag

import (
	"strings"
	"testing"
)

// Each category has Vietnamese and English headlines that must be labelled
// and traps that must not. Headlines marked (real) come from the feeds on
// 2026-11-20; the others are written in the style of the Vietnamese press.
func TestClassify(t *testing.T) {
	tg := NewDefault()
	const vi = "CafeF Chứng khoán"
	const en = "VnExpress International"
	type tc struct {
		name    string
		source  string
		title   string
		summary string
		cat     string // "" = must not be labelled
		tickers string // expected Material.Tickers when labelled
		phrase  string // substring expected in Material.Phrase (lowercase)
	}
	cases := []tc{
		// ---------- legal / enforcement
		{"legal: fined (real)", vi, "HHP Global bị xử phạt giữa lúc cổ phiếu liên tục giảm sàn", "", CatLegal, "HHP", "xử phạt"},
		{"legal: two companies fined (real)", vi, "KSB và HHP bị xử phạt", "", CatLegal, "HHP,KSB", "xử phạt"},
		{"legal: prosecution", vi, "Khởi tố, bắt tạm giam nguyên Chủ tịch Novaland", "", CatLegal, "NVL", "khởi tố"},
		{"legal: tax arrears", vi, "Hòa Phát bị truy thu thuế hơn 20 tỷ đồng", "", CatLegal, "HPG", "truy thu thuế"},
		{"legal: inspection (real)", vi, "Chứng khoán Rồng Việt bị cơ quan thanh tra phạt hơn 712 triệu đồng", "", CatLegal, "VDS", "thanh tra"},
		{"legal: trigger in the summary sentence that names the company", vi, "Biến động lớn tại PNJ",
			"Cơ quan điều tra vừa khởi tố một phó tổng giám đốc của PNJ. Cổ phiếu ngành bán lẻ giảm mạnh.", CatLegal, "PNJ", "khởi tố"},
		{"legal: English", en, "Former Novaland chairman arrested over bond fraud", "", CatLegal, "NVL", "arrested"},
		{"legal: English fine", en, "Vietjet fined $5,000 for flight delays", "", CatLegal, "VJC", "fined"},
		{"legal trap: negated", vi, "Vinamilk khẳng định không bị xử phạt trong đợt kiểm tra vừa qua", "", "", "", ""},
		{"legal trap: denial", vi, "Novaland bác bỏ tin đồn lãnh đạo bị bắt", "", "", "", ""},
		{"legal trap: 'bị bắt buộc' is not an arrest", vi, "Cổ đông FPT bị bắt buộc lưu ký trước khi nhận cổ tức", "", "", "", ""},
		{"legal trap: another company is the subject", vi, "Vietcombank thông tin về vụ khởi tố cựu giám đốc Công ty Xây dựng Đại Nam", "", "", "", ""},
		{"legal trap: market-wide article listing five tickers", vi, "Khởi tố vụ thao túng giá: HPG, FPT, MWG, VCB, TCB giảm mạnh", "", "", "", ""},
		{"legal trap: company named in another sentence", vi, "Thị trường chờ tin từ Vingroup",
			"Vingroup công bố dự án mới. Trong khi đó, cơ quan điều tra khởi tố một doanh nghiệp xăng dầu.", "", "", ""},
		{"legal trap: English negation", en, "Hoa Phat denies it was fined over emissions", "", "", "", ""},
		{"legal trap: article not linked to a ticker", vi, "Khởi tố giám đốc doanh nghiệp buôn lậu vàng", "", "", "", ""},

		// ---------- listing status
		{"listing: warning (real)", vi, "Lỗ lũy kế gần 284 tỷ đồng, UDCons tiếp tục đối mặt cảnh báo trên sàn chứng khoán",
			"Cổ phiếu UDC của CTCP Đầu tư Xây dựng UDCons (UPCoM: UDC) tiếp tục bị duy trì diện cảnh báo.", CatListing, "UDC", "diện cảnh báo"},
		{"listing: trading suspended", vi, "Cổ phiếu HBC bị đình chỉ giao dịch từ ngày 25/11", "", CatListing, "HBC", "đình chỉ giao dịch"},
		{"listing: delisting, old tone placement", vi, "HOSE huỷ niêm yết bắt buộc cổ phiếu HAG", "", CatListing, "HAG", "niêm yết"},
		{"listing: control", vi, "Cổ phiếu QCG bị đưa vào diện kiểm soát", "", CatListing, "QCG", "diện kiểm soát"},
		{"listing: English", en, "Hoang Anh Gia Lai faces delisting after third straight loss", "", CatListing, "HAG", "delisting"},
		{"listing: leaving the warning list is a status change of the shares", vi, "Cổ phiếu HAG chính thức thoát diện cảnh báo", "", CatListing, "HAG", "thoát diện"},
		{"listing trap: a product is suspended, not trading", vi, "Vinamilk bị đình chỉ lưu hành một lô sữa tại thị trường nước ngoài", "", "", "", ""},
		{"listing trap: a warning in the everyday sense", vi, "Vietcombank cảnh báo thủ đoạn lừa đảo mới qua tin nhắn", "", "", "", ""},
		{"listing trap: hypothetical", vi, "Chuyên gia: nếu bị hủy niêm yết, cổ đông HBC vẫn còn quyền lợi", "", "", "", ""},
		{"listing trap: English negation", en, "Novaland says shares will not be delisted", "", "", "", ""},

		// ---------- audit / accounts
		{"audit: qualified opinion", vi, "Kiểm toán đưa ý kiến ngoại trừ với báo cáo tài chính của Novaland", "", CatAudit, "NVL", "ý kiến ngoại trừ"},
		{"audit: disclaimer", vi, "Kiểm toán từ chối đưa ra ý kiến về BCTC của Hoàng Anh Gia Lai", "", CatAudit, "HAG", "từ chối đưa ra ý kiến"},
		{"audit: late filing", vi, "HBC chậm nộp báo cáo tài chính kiểm toán năm 2025", "", CatAudit, "HBC", "chậm nộp báo cáo"},
		{"audit trap: the routine profit-variance explanation", vi, "Quốc Cường Gia Lai giải trình chênh lệch lợi nhuận sau soát xét", "", "", "", ""},
		{"audit: English", en, "Auditor issues qualified opinion on Novaland accounts", "", CatAudit, "NVL", "qualified opinion"},
		{"audit trap: 'ngoại trừ' as an ordinary word", vi, "Cổ phiếu ngân hàng giảm đồng loạt, ngoại trừ VCB", "", "", "", ""},
		{"audit trap: negated", vi, "Hòa Phát không chậm nộp báo cáo tài chính quý nào trong năm", "", "", "", ""},
		{"audit trap: English, no trigger", en, "Hoa Phat opinion piece: steel demand to rebound", "", "", "", ""},

		// ---------- debt stress
		{"debt: late bond payment", vi, "Novaland tiếp tục chậm trả lãi trái phiếu hơn 500 tỷ đồng", "", CatDebt, "NVL", "chậm trả lãi"},
		{"debt: insolvency", vi, "Hoàng Anh Gia Lai mất khả năng thanh toán khoản nợ đến hạn", "", CatDebt, "HAG", "mất khả năng thanh toán"},
		{"debt trap: a subsidiary of the company", vi, "Công ty con của Hoàng Anh Gia Lai mất khả năng thanh toán", "", "", "", ""},
		{"debt: bond extension", vi, "HBC xin gia hạn lô trái phiếu 1.000 tỷ đồng thêm hai năm", "", CatDebt, "HBC", "gia hạn"},
		{"debt: English default", en, "Novaland defaults on $300 mln convertible bond", "", CatDebt, "NVL", "defaults on"},
		{"debt trap: the bank is the creditor of another firm", vi, "BIDV yêu cầu mở thủ tục phá sản đối với Công ty Thép Miền Trung", "", "", "", ""},
		{"debt trap: negated", vi, "Hòa Phát khẳng định chưa từng chậm trả nợ gốc, lãi trái phiếu", "", "", "", ""},
		{"debt trap: a country, no company", vi, "Mỹ có thể sớm chạm trần nợ công, đối mặt nguy cơ vỡ nợ", "", "", "", ""},
		{"debt trap: English hypothetical", en, "Analysts ask if Novaland could default on its bonds", "", "", "", ""},

		// ---------- leadership change
		{"leadership: resignation (real)", vi, "Loạt lãnh đạo cấp cao của PNJ từ nhiệm", "", CatLeadership, "PNJ", "từ nhiệm"},
		{"leadership: dismissal (real)", vi, "VietinBank miễn nhiệm một Phó Tổng Giám đốc", "", CatLeadership, "CTG", "miễn nhiệm"},
		{"leadership: new CEO (real)", vi, "Sacombank có quyền tổng giám đốc mới", "", CatLeadership, "STB", "tổng giám đốc mới"},
		{"leadership: appointment", vi, "FPT bổ nhiệm ông Nguyễn Văn Khoa làm Tổng Giám đốc", "", CatLeadership, "FPT", "bổ nhiệm"},
		{"leadership: elected chair (real)", vi, "YEG bầu Chủ tịch và CEO mới, sẵn sàng cho giai đoạn tăng trưởng mới", "", CatLeadership, "YEG", "bầu chủ tịch"},
		{"leadership: English", en, "Vinamilk chief executive resigns after two decades", "", CatLeadership, "VNM", "resigns"},
		{"leadership: English appointment", en, "Techcombank appoints Jens Lottner as chief executive", "", CatLeadership, "TCB", "appoints"},
		{"leadership trap: a branch manager", vi, "Vietcombank bổ nhiệm giám đốc chi nhánh Bắc Ninh", "", "", "", ""},
		{"leadership trap: 'bầu Đức' is a nickname (real)", vi, "Bầu Đức rót tiền vào một lĩnh vực hoàn toàn mới",
			"Hoàng Anh Gia Lai của bầu Đức vừa công bố kế hoạch trồng cà phê, ông Đức tiếp tục giữ ghế chủ tịch.", "", "", ""},
		{"leadership trap: rumour denied", vi, "Masan phủ nhận tin Chủ tịch từ nhiệm", "", "", "", ""},
		{"leadership trap: English negation", en, "Vingroup chairman says he will not step down", "", "", "", ""},

		// ---------- capital and ownership
		{"capital: share offering (real)", vi, "Novaland lại lùi thời hạn chào bán cổ phiếu, các chủ nợ phải tiếp tục chờ", "", CatCapital, "NVL", "chào bán cổ phiếu"},
		{"capital: bond issue (real)", vi, "SBT dự kiến chào bán 1,000 tỷ đồng trái phiếu ra công chúng để cơ cấu nợ vay", "", CatCapital, "SBT", "chào bán"},
		{"capital: divestment (real)", vi, "Cen Land thoái vốn công ty con thứ 4 trong năm, cổ phiếu mất giá trên 60%", "", CatCapital, "CRE", "thoái vốn"},
		{"capital: tender offer", vi, "Quỹ ngoại đăng ký chào mua công khai 20% cổ phần REE", "", CatCapital, "REE", "chào mua công khai"},
		{"capital: charter capital (real)", vi, "MSB được chấp thuận tăng vốn điều lệ lên tối đa 46.800 tỷ đồng", "", CatCapital, "MSB", "tăng vốn điều lệ"},
		{"capital: merger", vi, "Masan Consumer sáp nhập công ty nước giải khát", "", CatCapital, "MCH", "sáp nhập"},
		{"capital: English", en, "Masan Group to divest stake in Techcombank", "", CatCapital, "MSN,TCB", "divest"},
		{"capital trap: issuing cards, not securities", vi, "Vietcombank phát hành thẻ tín dụng mới cho khách hàng trẻ", "", "", "", ""},
		{"capital trap: provinces merging", vi, "Vinhomes mở bán dự án mới sau sáp nhập tỉnh", "", "", "", ""},
		{"capital trap: negated", vi, "Hòa Phát không phát hành cổ phiếu trong năm nay", "", "", "", ""},
		{"capital trap: English, no trigger", en, "Vinamilk issues statement on milk prices", "", "", "", ""},

		// ---------- results
		{"results: quarterly profit (real)", vi, "Viglacera Tiên Sơn báo lãi ròng quý 3 tụt dốc 57%", "", CatResults, "VIT", "báo lãi"},
		{"results: pre-tax profit (real)", vi, "TPBank lãi trước thuế gần 7.500 tỷ đồng sau 9 tháng", "", CatResults, "TPB", "lãi trước thuế"},
		{"results: plan beaten (real)", vi, "Lợi nhuận Masan tăng hơn gấp đôi, vượt kế hoạch cơ sở cả năm 2026", "", CatResults, "MSN", "vượt kế hoạch"},
		{"results: loss", vi, "HBC báo lỗ quý thứ tư liên tiếp", "", CatResults, "HBC", "báo lỗ"},
		{"results: English", en, "Hoa Phat posts record quarterly profit on steel exports", "", CatResults, "HPG", "quarterly profit"},
		{"results: English net loss", en, "Vietnam Airlines reports net loss of $40 mln", "", CatResults, "HVN", "net loss"},
		{"results trap: interest rates, not profit", vi, "Vietcombank giảm lãi suất kỳ hạn 6 tháng xuống 4,5%", "", "", "", ""},
		{"results trap: a security hole, not a loss", vi, "FPT cảnh báo lỗ hổng bảo mật trong quý cuối năm", "", "", "", ""},
		{"results trap: sector round-up", vi, "Lợi nhuận quý 3 ngành thép: HPG, HSG, NKG cùng tăng mạnh", "", "", "", ""},
		{"results trap: English, market profit-taking", en, "Vietnam stocks slip as investors take profits in FPT shares", "", "", "", ""},
	}

	perCat := map[string]int{}
	traps := map[string]int{}
	for _, c := range cases {
		tickers := tg.Tag(c.source, c.title, c.summary)
		m := tg.Classify(c.source, c.title, c.summary, tickers)
		group := strings.SplitN(c.name, ":", 2)[0]
		if c.cat == "" {
			traps[strings.TrimSuffix(group, " trap")]++
			if m != nil {
				t.Errorf("%s:\n  %q\n  labelled %s (%q) for %v, want no label", c.name, c.title, m.Category, m.Phrase, m.Tickers)
			}
			continue
		}
		perCat[c.cat]++
		if m == nil {
			t.Errorf("%s:\n  %q\n  no label (linked to %v), want %s", c.name, c.title, tickers, c.cat)
			continue
		}
		if m.Category != c.cat || strings.Join(m.Tickers, ",") != c.tickers {
			t.Errorf("%s:\n  %q\n  got %s for %v, want %s for %s", c.name, c.title, m.Category, m.Tickers, c.cat, c.tickers)
		}
		if !strings.Contains(strings.ToLower(m.Phrase), c.phrase) {
			t.Errorf("%s: phrase %q does not contain %q", c.name, m.Phrase, c.phrase)
		}
	}
	for _, cat := range categoryOrder {
		if perCat[cat] < 3 {
			t.Errorf("category %s has %d positive cases, want at least 3", cat, perCat[cat])
		}
		if traps[cat] < 2 {
			t.Errorf("category %s has %d traps, want at least 2", cat, traps[cat])
		}
		if CategoryLabelVI[cat] == "" {
			t.Errorf("category %s has no Vietnamese label", cat)
		}
	}
	t.Logf("positives per category: %v; traps per category: %v", perCat, traps)
}

// A label is only ever given to a company the article is linked to.
func TestClassifyNeedsLinkedTicker(t *testing.T) {
	tg := NewDefault()
	if m := tg.Classify("CafeF Chứng khoán", "Novaland bị xử phạt", "", nil); m != nil {
		t.Errorf("no linked ticker, got %+v", m)
	}
	if m := tg.Classify("CafeF Chứng khoán", "Novaland bị xử phạt", "", []string{"HPG"}); m != nil {
		t.Errorf("linked to another ticker, got %+v", m)
	}
	if m := tg.Classify("Some New Feed", "Novaland bị xử phạt", "", []string{"NVL"}); m != nil {
		t.Errorf("unknown feed, got %+v", m)
	}
}

// Cases from a precision review of archived headlines, as the per-ticker CafeF
// feeds list them (source "CafeF <TICKER>"), title only.
func TestClassifyArchiveReview(t *testing.T) {
	tg := NewDefault()
	cases := []struct {
		name, source, title string
		cat, dir            string // cat "" = must not label; dir checked for results
	}{
		// ---- audit: routine filings get no audit label
		{"profit-variance explanation", "CafeF KDC", "KDC: Giải trình chênh lệch lợi nhuận quý 3/2016 so với quý 3/2015", "", ""},
		{"profit-variance explanation, KQKD", "CafeF NKG", "NKG: Giải trình chênh lệch KQKD quý 1 năm 2019 so với cùng kỳ năm trước", "", ""},
		{"profit-variance after audit", "CafeF VIC", "VIC: Giải trình chênh lệch lợi nhuận đã kiểm toán năm 2025 so với cùng kỳ năm trước", "", ""},
		{"explanation that says profit rose is a result", "CafeF VCB", "VCB: Giải trình lợi nhuận quý 3 tăng 25% so với cùng kỳ", CatResults, "gain"},
		{"variance explanation of the statements", "CafeF MWG", "MWG: Giải trình chênh lệch BCTC 9 tháng đầu năm 2021", "", ""},
		{"explanation of profit movement", "CafeF GMD", "GMD: Giải trình biến động lợi nhuận sau thuế 6 tháng đầu năm 2019 so với cùng kỳ năm trước", "", ""},
		{"quarterly statements", "CafeF FPT", "FPT: Báo cáo tài chính quý 3/2026", "", ""},
		{"late annual report is not an audit event", "CafeF DCM", "DCM: Nhắc nhở chậm công bố Báo cáo thường niên năm 2019", "", ""},
		{"auditor appointed at the AGM", "CafeF FPT", "FPT: Nghị quyết HĐQT về việc lựa chọn công ty kiểm toán năm 2026", "", ""},
		// ---- audit: real events
		{"qualified opinion (real)", "CafeF HAG", "HAGL: Kiểm toán có ý kiến ngoại trừ về khoản phải thu 7.800 tỷ của nhóm An Phú", CatAudit, ""},
		{"qualified opinion explained (real)", "CafeF PLX", "PLX: Giải trình ý kiến kiểm toán ngoại trừ BCTC 6 tháng năm 2019", CatAudit, ""},
		{"going concern (real)", "CafeF HAG", "Hoàng Anh Gia Lai 6 năm liên tiếp bị kiểm toán nghi ngờ khả năng hoạt động liên tục", CatAudit, ""},
		{"emphasis of matter (real)", "CafeF HAG", "Bị kiểm toán nhấn mạnh vi phạm cam kết vay vốn, HAGL nói gì?", CatAudit, ""},
		{"late financial statements (real)", "CafeF VHC", "Vĩnh Hoàn tiếp tục bị nhắc nhở vì chậm nộp Báo cáo tài chính", CatAudit, ""},
		{"disclaimer", "CafeF HAG", "Kiểm toán từ chối đưa ra ý kiến về BCTC năm 2025 của Hoàng Anh Gia Lai", CatAudit, ""},
		{"no opinion", "CafeF NVL", "Kiểm toán không đưa ra ý kiến với BCTC bán niên của Novaland", CatAudit, ""},
		{"audit contract changed (real)", "CafeF HHV", "HHV: CBTT thay đổi hợp đồng kiểm toán năm 2015", CatAudit, ""},
		{"profit wiped out by the audit", "CafeF HAG", "Lợi nhuận Hoàng Anh Gia Lai bốc hơi sau kiểm toán", "", ""},
		{"English going concern", "VnExpress International", "Auditor raises going concern doubt over Novaland", CatAudit, ""},
		{"English routine report", "VnExpress International", "Novaland explains profit variance in quarterly report", "", ""},

		// ---- listing: only the company's own shares
		{"bond delisting (real)", "CafeF KBC", "KBC12006: 28.1.2022, hủy niêm yết 4.000.000 Trái phiếu Tổng Công ty Phát triển Đô thị Kinh Bắc - CTCP", "", ""},
		{"bond delisting by code (real)", "CafeF CII", "CII11713: Quyết định hủy niêm yết trái phiếu CII_BOND2017-04", "", ""},
		{"possible bond delisting (real)", "CafeF HDB", "HDB: Thông báo của HNX về việc có khả năng hủy bỏ niêm yết trái phiếu HDB124018", "", ""},
		{"covered warrant", "CafeF HPG", "Hủy niêm yết chứng quyền CHPG2301 của cổ phiếu HPG", "", ""},
		{"treasury-share cancellation (real)", "CafeF DBC", "DBC: Ngày 18/07/2019, hủy niêm yết 91.099.828 cổ phiếu", "", ""},
		{"capital cut (real)", "CafeF SHB", "SHB hủy niêm yết hơn 4,8 triệu cổ phiếu, giảm vốn điều lệ", "", ""},
		{"move off UPCoM to HOSE (real)", "CafeF HHV", "HHV: Hủy đăng ký giao dịch trên sàn UPCOM tại HNX", "", ""},
		{"move to HOSE", "CafeF VIB", "VIB chuẩn bị hủy đăng ký giao dịch trên UPCoM để niêm yết trên HoSE", "", ""},
		{"voluntary delisting to switch exchange", "CafeF ACB", "ACB hủy niêm yết tự nguyện trên HNX để chuyển sàn", "", ""},
		{"additional listing", "CafeF FPT", "FPT: Niêm yết bổ sung 120 triệu cổ phiếu", "", ""},
		{"a bank's online service", "CafeF VCB", "Vietcombank tạm ngừng giao dịch trực tuyến để nâng cấp hệ thống", "", ""},
		{"warning list (real)", "CafeF HAG", "HAG: Quyết định đưa cổ phiếu vào diện cảnh báo", CatListing, ""},
		{"control list (real)", "CafeF HAG", "Hoàng Anh Gia Lai (HAG): Cổ phiếu bị đưa vào diện kiểm soát từ ngày 28/4, chỉ được giao dịch phiên chiều", CatListing, ""},
		{"restricted trading (real)", "CafeF DGC", "Cổ phiếu DGC của Hóa chất Đức Giang bị hạn chế giao dịch từ ngày 26/5", CatListing, ""},
		{"out of the warning list (real)", "CafeF DXG", "DXG: Quyết định đưa cổ phiếu ra khỏi diện cảnh báo từ 6.8.2021", CatListing, ""},
		{"trading suspended", "CafeF EVF", "Chậm nộp báo cáo soát xét, EVF, HPI và 6 mã chứng khoán khác bị tạm ngừng giao dịch", CatListing, ""},
		{"mandatory delisting", "CafeF HAG", "HOSE cảnh báo cổ phiếu HAG có thể bị hủy niêm yết bắt buộc", CatListing, ""},
		{"English bond delisting", "VnExpress International", "Novaland bonds delisted from HNX", "", ""},
		{"English share delisting", "VnExpress International", "Hoang Anh Gia Lai shares face delisting after third straight loss", CatListing, ""},

		// ---- debt: the company as the debtor only
		{"a client's bankruptcy (real)", "CafeF VHC", "Vĩnh Hoàn khẳng định Hanjin phá sản không ảnh hưởng đến công ty", "", ""},
		{"a US dairy's bankruptcy (real)", "CafeF VNM", "Công ty sữa bò lớn nhất Mỹ nộp đơn phá sản và bài toán tăng trưởng của Vinamilk", "", ""},
		{"a debtor of the company files (real)", "CafeF PVD", "Công ty liên quan đến khoản nợ 107 tỷ đồng của PV Drilling (PVD) nộp đơn xin phá sản", "", ""},
		{"partner bankrupt (real)", "CafeF PTB", "Phú Tài (PTB) có nguy cơ mất gần 80 tỷ đồng khi NOBLE HOUSE của Mỹ phá sản?", "", ""},
		{"court rejects the petition (real)", "CafeF CTD", "Tòa án bác yêu cầu mở thủ tục phá sản đối với Coteccons của Ricons", "", ""},
		{"court decides not to open (real)", "CafeF CTD", "CTD: Quyết định của Tòa án nhân dân TP.HCM về việc Quyết định không mở thủ tục phá sản đối với Coteccons", "", ""},
		{"another company's late bond payment (real)", "CafeF KDC", "Thái Tuấn chậm thanh toán trái phiếu, Kido thoái vốn ở công ty con", "", ""},
		{"a customer at risk owing the company (real)", "CafeF SAB", "'Huyền thoại' nước giải khát báo lỗ 20 quý liên tiếp, nguy cơ phá sản vì khoản nợ gần 490 tỷ đồng với Sabeco", "", ""},
		{"successful extension", "CafeF NVL", "Novaland gia hạn thành công lô trái phiếu 1.000 tỷ đồng", "", ""},
		{"repaid early", "CafeF NVL", "Novaland trả nợ trước hạn lô trái phiếu 500 tỷ đồng", "", ""},
		{"late bond interest", "CafeF NVL", "Novaland chậm trả lãi trái phiếu hơn 500 tỷ đồng", CatDebt, ""},
		{"petition against the company", "CafeF CTD", "Ricons yêu cầu mở thủ tục phá sản đối với Coteccons", CatDebt, ""},
		{"asks to extend", "CafeF HBC", "HBC xin gia hạn lô trái phiếu 1.000 tỷ đồng thêm hai năm", CatDebt, ""},
		{"English partner bankrupt", "VnExpress International", "Hanjin bankruptcy hits Vinh Hoan shipments", "", ""},
		{"English company defaults", "VnExpress International", "Novaland defaults on $300 mln convertible bond", CatDebt, ""},

		// ---- results: direction from direction words, plans excluded
		{"decline read as gain before (real)", "CafeF DXG", "Đất Xanh (DXG): Lãi ròng quý 1 giảm nhẹ xuống 307 tỷ đồng", CatResults, "loss"},
		{"sharp decline (real)", "CafeF VGC", "Viglacera (VGC) báo lãi quý 1/2018 đạt 119 tỷ đồng, giảm 40% so với cùng kỳ", CatResults, "loss"},
		{"growth (real)", "CafeF MSN", "Masan Group: Lãi ròng quý 3 tăng gấp 3 cùng kỳ lên 2.228 tỷ đồng nhờ thắng kiện với Jacobs Group", CatResults, "gain"},
		{"record (real)", "CafeF NLG", "Nam Long (NLG) báo lãi kỷ lục 756 tỷ đồng trong năm 2017", CatResults, "gain"},
		{"level only, no direction (real)", "CafeF CTG", "9 tháng, Vietinbank báo lãi 7.232 tỷ đồng", CatResults, ""},
		{"rising bad debt is not a profit gain (real)", "CafeF EIB", "Eximbank: Tỷ lệ nợ xấu tăng đột biến lên 5,3%, lợi nhuận 6 tháng chưa nổi 80 tỷ đồng", CatResults, ""},
		{"lowest cost ratio is not a loss (real)", "CafeF SHB", "SHB lãi trước thuế 6.860 tỷ đồng trong 6 tháng đầu năm, CIR thấp nhất toàn ngành", CatResults, ""},
		{"plan for next year (real)", "CafeF DPM", "Đạm Phú Mỹ (DPM) đặt mục tiêu lãi sau thuế năm 2022 đạt gần 1.000 tỷ đồng", "", ""},
		{"plan with growth (real)", "CafeF OCB", "OCB đặt mục tiêu lợi nhuận tăng 39% trong năm 2026", "", ""},
		{"plan to fall (real)", "CafeF SAB", "ĐHĐCĐ Sabeco (SAB): Đặt kế hoạch lợi nhuận giảm mạnh về 3.252 tỷ đồng", "", ""},
		{"estimate (real)", "CafeF GVR", "Tập đoàn Cao su (GVR) ước lãi trước thuế quý 2 tăng 27%", "", ""},
		{"expected (real)", "CafeF CII", "Lợi nhuận 2026 dự kiến giảm 34%, CII dồn lực cho danh mục hạ tầng 21 tỷ USD", "", ""},
		{"forecast (real)", "CafeF PVD", "Giá cho thuê giàn khoan neo cao kỷ lục, PVD được dự báo lãi nghìn tỷ trong năm 2024", "", ""},
		{"plan beaten is a result (real)", "CafeF MWG", "MWG lãi kỷ lục quý 3, vượt kế hoạch cả năm sau 9 tháng", CatResults, "gain"},
		{"accumulated losses cleared", "CafeF HAG", "Hoàng Anh Gia Lai xóa lỗ lũy kế sau quý 3", CatResults, "gain"},
		{"back to profit", "CafeF VIT", "Sau hai quý liên tiếp lỗ, Viglacera Tiên Sơn đã có lãi trở lại", CatResults, "gain"},
		{"the company's profit, named after 'của' (real)", "CafeF SAB", "Bất chấp mùa Worldcup, lợi nhuận quý 2 của Sabeco vẫn sụt giảm 7% so với cùng kỳ năm trước", CatResults, "loss"},
		{"plan, then the comparison (real)", "CafeF DPM", "Năm 2017 Đạm Phú Mỹ đặt mục tiêu lãi ròng 823 tỷ đồng, giảm 29% so với lợi nhuận đạt được năm 2016", "", ""},
		{"a broker's 'may fall' (real)", "CafeF HPG", "Lo ngại dự án chậm bàn giao khiến lợi nhuận Hòa Phát có thể giảm 200 tỷ đồng", "", ""},
		{"English decline", "VnExpress International", "Hoa Phat quarterly profit falls 40% on weak steel demand", CatResults, "loss"},
		{"English plan", "VnExpress International", "Vinamilk targets net profit growth of 5% in 2027", "", ""},
	}
	for _, c := range cases {
		tickers := tg.Tag(c.source, c.title, "")
		m := tg.Classify(c.source, c.title, "", tickers)
		switch {
		case c.cat == "" && m != nil && (m.Category == CatAudit || m.Category == CatListing || m.Category == CatDebt || m.Category == CatResults):
			t.Errorf("%s:\n  %q\n  labelled %s (%q, %q) for %v, want none of audit/listing/debt/results", c.name, c.title, m.Category, m.Phrase, m.Direction, m.Tickers)
		case c.cat != "" && m == nil:
			t.Errorf("%s:\n  %q\n  no label (linked to %v), want %s", c.name, c.title, tickers, c.cat)
		case c.cat != "" && m.Category != c.cat:
			t.Errorf("%s:\n  %q\n  got %s (%q), want %s", c.name, c.title, m.Category, m.Phrase, c.cat)
		case c.cat == CatResults && m.Direction != c.dir:
			t.Errorf("%s:\n  %q\n  direction %q, want %q", c.name, c.title, m.Direction, c.dir)
		}
	}
}
