package newstag

import (
	"strings"
	"testing"
)

func TestAlertFor(t *testing.T) {
	tg := NewDefault()
	const vi = "CafeF Chứng khoán"
	const en = "VnExpress International"
	cases := []struct {
		name    string
		source  string
		title   string
		cat     string // "" = must not alert
		tickers string
	}{
		// ---- must alert: one explicit construction each
		{"company fined", vi, "HHP Global bị xử phạt giữa lúc cổ phiếu liên tục giảm sàn", CatLegal, "HHP"},
		{"xử phạt + company", vi, "Xử phạt HHP Global", CatLegal, "HHP"},
		{"two companies fined", vi, "KSB và HHP bị xử phạt", CatLegal, "HHP,KSB"},
		{"fined, name in between", vi, "BIMICO (KSB) của Chủ tịch Phan Tấn Đạt bị phạt 177,5 triệu đồng vì loạt vi phạm công bố thông tin", CatLegal, "KSB"},
		{"prosecution of the chairman", vi, "Khởi tố, bắt tạm giam nguyên Chủ tịch Novaland", CatLegal, "NVL"},
		{"tax arrears", vi, "Hòa Phát bị truy thu thuế hơn 20 tỷ đồng", CatLegal, "HPG"},
		{"inspected", vi, "Vinaconex bị thanh tra toàn diện các dự án", CatLegal, "VCG"},
		{"trading suspended", vi, "Cổ phiếu HBC bị đình chỉ giao dịch từ ngày 25/11", CatListing, "HBC"},
		{"delisting", vi, "HOSE huỷ niêm yết bắt buộc cổ phiếu HAG", CatListing, "HAG"},
		{"under control", vi, "Cổ phiếu QCG bị đưa vào diện kiểm soát", CatListing, "QCG"},
		{"disclaimer of opinion", vi, "Kiểm toán từ chối đưa ra ý kiến về BCTC của Hoàng Anh Gia Lai", CatAudit, "HAG"},
		{"late statements", vi, "HBC chậm nộp báo cáo tài chính kiểm toán năm 2025", CatAudit, "HBC"},
		{"late bond payment", vi, "Novaland tiếp tục chậm trả lãi trái phiếu hơn 500 tỷ đồng", CatDebt, "NVL"},
		{"insolvent", vi, "Hoàng Anh Gia Lai mất khả năng thanh toán khoản nợ đến hạn", CatDebt, "HAG"},
		{"English arrest", en, "Former Novaland chairman arrested over bond fraud", CatLegal, "NVL"},
		{"English fine", en, "Vietjet fined $5,000 for flight delays", CatLegal, "VJC"},
		{"English default", en, "Novaland defaults on $300 mln convertible bond", CatDebt, "NVL"},
		{"English delisting", en, "Hoang Anh Gia Lai faces delisting after third straight loss", CatListing, "HAG"},

		{"the chairman prosecuted, company after the comma (real)", vi, "Chủ tịch Trịnh Văn Tuấn bị khởi tố, PC1 có thêm cổ đông lớn liên quan ngân hàng Big4", CatLegal, "PC1"},
		{"the CEO prosecuted, company after the comma (real)", vi, "Tổng Giám đốc Lưu Bách Đạt bị khởi tố, Hoá chất Đức Giang có động thái mới", CatLegal, "DGC"},
		{"shares into the control list (real)", vi, "Hóa chất Đức Giang vào diện kiểm soát", CatListing, "DGC"},

		// ---- archive review 2026-11-21: must NOT alert
		{"bond delisting (real)", "CafeF CII", "CII11709: Quyết định hủy niêm yết trái phiếu CII_BOND2017-03", "", ""},
		{"bond delisting by name (real)", "CafeF LPB", "LPB: Quyết định của Sở GDCK Hà Nội về việc hủy niêm yết trái phiếu LPB122010 của LPB", "", ""},
		{"move to HOSE (real)", "CafeF VIB", "VIB chuẩn bị hủy đăng ký giao dịch trên UPCoM để niêm yết trên HoSE", "", ""},
		{"another company delisted, the bank after the comma (real)", "CafeF BID", "KSS hủy niêm yết, BIDV có \"méo mặt\" với khoản nợ 1.000 tỷ?", "", ""},
		{"another company's chairman prosecuted (real)", "CafeF HPG", "Trí Việt (TVC) báo lỗ thêm 113 tỷ sau khi ông Phạm Thanh Tùng bị khởi tố, khoản đầu tư 900 tỷ vào HPG đang bốc hơi 30%", "", ""},

		// ---- reported by review 2026-11-20: must NOT alert
		{"the borrower defaulted, not the bank", vi, "Khách vay BIDV vỡ nợ, ngân hàng rao bán khách sạn", "", ""},
		{"a customer was arrested", vi, "Khách hàng Techcombank bị bắt vì rửa tiền", "", ""},
		{"inspection found nothing", vi, "Thanh tra thuế tại Hòa Phát không phát hiện sai phạm", "", ""},
		{"bond extension succeeded", vi, "Novaland gia hạn thành công lô trái phiếu", "", ""},
		{"the company asks for others to be fined", vi, "Vinamilk kiến nghị xử phạt hàng giả", "", ""},
		{"a rival went bankrupt", en, "KIDO Rival Files for Bankruptcy", "", ""},
		{"ABB is the Swiss group", vi, "ABB bị phạt 300 triệu USD vì hối lộ tại Nam Phi", "", ""},
		{"IDC is the research firm", vi, "Theo IDC, doanh số máy tính bị phạt nặng bởi thuế quan", "", ""},
		{"VNM ETF is a fund in New York", vi, "VNM ETF bị hủy niêm yết tại Mỹ", "", ""},
		{"CAT on a foreign-market feed is Caterpillar", "Investing.com VN", "Cổ phiếu CAT bị phạt sau báo cáo quý", "", ""},
		{"a symbol opening a headline needs the company after it", vi, "ABS: Thanh tra Chính phủ vào cuộc", "", ""},

		// ---- other traps
		{"negated", vi, "Vinamilk khẳng định không bị xử phạt trong đợt kiểm tra vừa qua", "", ""},
		{"denied", vi, "Novaland bác bỏ tin đồn lãnh đạo bị bắt", "", ""},
		{"bare 'thanh tra' never alerts", vi, "SJC, PNJ, Phú Quý... lọt 'tầm ngắm' của Thanh tra Chính phủ", "", ""},
		{"bare 'phá sản' never alerts", vi, "Novaland và nỗi lo phá sản của các nhà thầu", "", ""},
		{"another organisation between", vi, "Novaland: Công ty Xây dựng Đại Nam bị khởi tố", "", ""},
		{"another organisation is the target", vi, "Vietcombank thông tin về vụ khởi tố cựu giám đốc Công ty Xây dựng Đại Nam", "", ""},
		{"the bank is the creditor", vi, "BIDV yêu cầu mở thủ tục phá sản đối với Công ty Thép Miền Trung", "", ""},
		{"individuals fined in another clause", vi, "Dùng 61 tài khoản thao túng cổ phiếu Kido, 3 cá nhân bị phạt 4,5 tỷ đồng", "", ""},
		{"a partner was fined", vi, "Đối tác của Vinhomes bị xử phạt vì xây sai phép", "", ""},
		{"someone posing as the bank", vi, "Giả danh nhân viên Vietcombank bị bắt tại Hà Nội", "", ""},
		{"an ex-employee", vi, "Nhân viên cũ Sacombank bị khởi tố", "", ""},
		{"fine overturned", vi, "Hòa Phát bị xử phạt nhưng tòa bác bỏ quyết định", "", ""},
		{"left the warning list", vi, "Cổ phiếu HAG chính thức thoát diện cảnh báo", "", ""},
		{"leadership is not an alert category", vi, "Loạt lãnh đạo cấp cao của PNJ từ nhiệm", "", ""},
		{"results are not an alert category", vi, "HBC báo lỗ quý thứ tư liên tiếp", "", ""},
		{"round-up of five tickers", vi, "HPG, FPT, MWG, VCB, TCB bị xử phạt", "", ""},
		{"English: a customer", en, "Techcombank customer arrested in fraud case", "", ""},
		{"English: cleared", en, "Vietjet fined but later cleared on appeal", "", ""},
		{"English: not", en, "Novaland says shares will not be delisted", "", ""},
		{"unlinked article", vi, "Doanh nghiệp vàng bị xử phạt", "", ""},
	}
	for _, c := range cases {
		tickers := tg.Tag(c.source, c.title, "")
		m := tg.AlertFor(c.source, c.title, tickers)
		if c.cat == "" {
			if m != nil {
				t.Errorf("%s:\n  %q\n  alerts %s (%q) for %v, want none", c.name, c.title, m.Category, m.Phrase, m.Tickers)
			}
			continue
		}
		if m == nil {
			t.Errorf("%s:\n  %q\n  no alert (linked to %v), want %s for %s", c.name, c.title, tickers, c.cat, c.tickers)
			continue
		}
		if m.Category != c.cat || strings.Join(m.Tickers, ",") != c.tickers {
			t.Errorf("%s:\n  %q\n  got %s for %v, want %s for %s", c.name, c.title, m.Category, m.Tickers, c.cat, c.tickers)
		}
	}
}

// The tagger fixes that came with the alert review.
func TestTagReviewFixes(t *testing.T) {
	tg := NewDefault()
	const vi = "CafeF Chứng khoán"
	cases := []struct{ name, source, title, want string }{
		{"ABB bare", vi, "ABB bị phạt 300 triệu USD vì hối lộ tại Nam Phi", ""},
		{"ABBank by name", vi, "ABBank sắp phát hành gần 193 triệu cp thưởng", "ABB"},
		{"ABB with a cue", vi, "Cổ phiếu ABB tăng trần phiên thứ hai", "ABB"},
		{"IDC bare", vi, "Theo IDC, thị trường máy tính phục hồi", ""},
		{"IDICO by name", vi, "IDICO chốt ngày trả cổ tức", "IDC"},
		{"MSN bare", vi, "Trang MSN đưa tin về kinh tế Việt Nam", ""},
		{"Masan by name", vi, "Lợi nhuận Masan tăng hơn gấp đôi", "MSN"},
		{"CMG bare", vi, "CMG mở thêm 200 nhà hàng Chipotle", ""},
		{"symbol + ETF", vi, "VNM ETF bị hủy niêm yết tại Mỹ", ""},
		{"ETF + symbol", vi, "Quỹ ETF VNM bán ròng cổ phiếu Việt Nam", ""},
		{"a real fund ticker next to ETF stays", vi, "Chứng chỉ quỹ ETF FUEVN100 tăng 2%", "FUEVN100"},
		{"VNM without ETF stays", vi, "VNM chốt quyền trả cổ tức đợt 2", "VNM"},
		{"foreign-market feed: symbol with cue", "Investing.com VN", "Cổ phiếu CAT bị phạt sau báo cáo quý", ""},
		{"foreign-market feed: liquid symbol", "Investing.com VN", "FPT, HPG dẫn dắt thị trường", ""},
		{"foreign-market feed: Vietnamese name", "Investing.com VN", "Vinamilk báo lãi quý 3 tăng 12%", "VNM"},
		{"lead symbol without the name", vi, "ABS: Thanh tra Chính phủ vào cuộc", ""},
		{"lead symbol with the name", vi, "SBG: Siba Group muốn phát hành 200 tỷ đồng trái phiếu chuyển đổi để làm gì?", "SBG"},
		{"EIB bare", vi, "EIB cấp khoản vay xanh 500 triệu euro", ""},
		{"Eximbank by name", vi, "Eximbank công bố kết quả kinh doanh Quý III", "EIB"},
	}
	for _, c := range cases {
		if got := strings.Join(tg.Tag(c.source, c.title, ""), ","); got != c.want {
			t.Errorf("%s: %q -> %q, want %q", c.name, c.title, got, c.want)
		}
	}
}
