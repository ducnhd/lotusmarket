import os

os.environ["LOTUSMARKET_QUIET"] = "1"

from collections import Counter

import pytest

from lotusmarket.newstag import (
    ALERT_CATEGORIES,
    CAT_AUDIT,
    CAT_CAPITAL,
    CAT_DEBT,
    CAT_LEADERSHIP,
    CAT_LEGAL,
    CAT_LISTING,
    CAT_RESULTS,
    CATEGORY_LABEL_VI,
    CATEGORY_ORDER,
    SourceKind,
    default_tagger,
    is_english,
    kind_of,
    ticker_names,
)
from lotusmarket.newstag._aliases import CURATED_ALIASES
from lotusmarket.newstag._text import fold_ascii, norm_vn, split_sentences
from lotusmarket.newstag.tagger import LF_GENERAL, LF_GROUP, legal_key

VI = "CafeF Chứng khoán"
EN = "VnExpress International"

# Case tables mirror the Go tests in go/newstag. Headlines marked (real) were
# taken from the feeds; the others are written in the style of the press.

TAG_CASES = [
    ("bare symbol", VI, "Loạt lãnh đạo cấp cao của PNJ từ nhiệm", "", "PNJ"),
    ("symbol list in headline", VI, "Cổ phiếu đáng chú ý ngày 20/11: NKG, HVN, CTD", "", "CTD,HVN,NKG"),
    ("symbol after cổ phiếu", VI, "Ông Đoàn Văn Hiểu Em muốn bán 2 triệu cổ phiếu MWG", "", "MWG"),
    ("lesser-known symbol opening a headline", VI, "SBG: Siba Group muốn phát hành 200 tỷ đồng trái phiếu chuyển đổi để làm gì?", "", "SBG"),
    ("symbol in parentheses after the name", VI, "ĐHĐCĐ Searefico (SRF): Lượng Backlog đạt kỷ lục 3.000 tỷ đồng", "", "SRF"),
    ("exchange and symbol in the summary", "Vietstock Tăng vốn M&A", "Global Tanker sắp tăng vốn lên 550 tỷ đồng", "CTCP Global Tanker (UPCoM: GTX) thông báo triển khai thực hiện phương án phát hành cổ phiếu để trả cổ tức năm 2025.", "GTX"),
    ("cue carried through a list (constructed)", VI, "Khối ngoại gom mạnh cổ phiếu HHP, KSB và BCE", "", "BCE,HHP,KSB"),
    ("brand name", VI, "Novaland lại lùi thời hạn chào bán cổ phiếu, các chủ nợ phải tiếp tục chờ", "", "NVL"),
    ("brand name, bank", VI, "VietinBank miễn nhiệm một Phó Tổng Giám đốc", "", "CTG"),
    ("old tone placement", VI, "Hoà Phát đặt kế hoạch sản lượng thép kỷ lục", "", "HPG"),
    ("name with generic lead word", VI, "Chứng khoán Rồng Việt bị cơ quan thanh tra phạt hơn 712 triệu đồng", "", "VDS"),
    ("registered name behind a legal form", VI, "Công ty Cổ phần Tập đoàn Dầu khí An Pha (ASP) đính chính thông tin báo cáo tài chính (Kỳ 2)", "", "ASP"),
    ("registered name, short legal form (constructed)", VI, "CTCP Sữa Việt Nam chốt ngày trả cổ tức", "", "VNM"),
    ("subsidiary with its own ticker wins", VI, "Thế \"tiến thoái lưỡng nan\" của FPT Telecom", "", "FOX"),
    ("subsidiary, not the parent", VI, "Viglacera Tiên Sơn báo lãi ròng quý 3 tụt dốc 57%", "", "VIT"),
    ("two companies", VI, "Chứng khoán VIX trở thành cổ đông lớn của Viglacera Tiên Sơn", "", "VIT,VIX"),
    ("currency, not the broker VND", VI, "Vàng thế giới giảm về gần mốc 3,500 USD, tỷ giá 26.300 VND", "", ""),
    ("job title, not C.E.O Group", VI, "CEO Braze Inc bán cổ phiếu trị giá hơn 2,19 triệu USD", "", ""),
    ("the city, not HSC", VI, "Du lịch TP.HCM ước vượt kế hoạch thu sau 11 tháng", "", ""),
    ("legal form MTV", VI, "Công ty TNHH MTV Lọc hóa dầu rao bán tài sản", "", ""),
    ("build-operate-transfer", VI, "Thu phí BOT trên cao tốc tăng 20%", "", ""),
    ("US Department of Commerce in parentheses", "VnBusiness Doanh nghiệp", "Hoa Kỳ công bố thuế chống bán phá giá cuối cùng với tôm Việt Nam", "Bộ Thương mại Hoa Kỳ (DOC) công bố kết luận cuối cùng đợt rà soát hành chính lần thứ 20 đối với tôm nước ấm đông lạnh.", ""),
    ("broker quoted as analyst", VI, "SSI Research: Mặt bằng lãi suất ổn định nhưng khó giảm mạnh?", "", ""),
    ("broker symbol without a cue", VI, "Chuyên gia VFS nhận diện 'điểm tụ' của dòng vốn trong chu kỳ đầu tư lớn", "", ""),
    ("broker only in the summary", VI, "Giá nguyên liệu hạ nhiệt doanh nghiệp thép nào sẽ hưởng lợi nhất", "Chứng khoán Kỹ Thương dự báo lợi nhuận ngành thép trong năm tới tăng mạnh.", ""),
    ("VNG the company trades as VNZ", VI, "Cổ phiếu VNG tăng trần sau tin lợi nhuận", "", ""),
    ("lowercase common words (constructed)", VI, "Giá gas tăng, người dân đổ xô mua bếp điện; hot girl bán hàng online", "", ""),
    ("symbol inside a longer token", VI, "SSIAM ra mắt quỹ mới, HPGX không phải mã chứng khoán", "", ""),
    ("all-capitals headline says nothing", VI, "TIN NHANH: CÁC MÃ FPT HPG VCB ĐỒNG LOẠT TĂNG MẠNH PHIÊN SÁNG NAY", "", ""),
    ("the bank's insurer is not the bank", VI, "Bảo hiểm BIDV giảm 30% phí bảo hiểm du lịch dịp cuối năm", "", "BIC"),
    ("the bank's broker is not the bank", VI, "Chứng khoán Vietcombank nâng dự báo VN-Index", "", ""),
    ("related headlines appended to the summary", "Vietnam Plus CK", "Phản ứng trái chiều về Trí tuệ Nhân tạo có thể đe dọa tiến độ IPO của Anthropic", "Anthropic dự kiến thực hiện IPO vào tuần bắt đầu từ ngày 16/11.<ul><li><a>PGBank sắp chào bán hơn 267 triệu cổ phiếu ra công chúng</a></li><li><a>ABBANK chào bán cổ phiếu ra công chúng</a></li></ul>", ""),
    ("market wrap-up summary lists many symbols", VI, "VN-Index giảm hơn 11 điểm, khối ngoại bán ròng gần 900 tỷ đồng", "Khối ngoại bán ròng mạnh nhất cổ phiếu HPG, TCB, VPB, FPT, trong khi mua ròng MWG.", ""),
    ("name does not cross a sentence end (constructed)", VI, "Doanh nghiệp thép lãi lớn nhờ giá Hòa. Phát biểu tại hội nghị, lãnh đạo cho biết", "", ""),
    ("a road, not the sugar company (constructed)", VI, "Thông xe đường Quảng Ngãi - Hoài Nhơn trước Tết", "", ""),
    ("unknown feed is never linked", "Some New Feed", "Hòa Phát báo lãi kỷ lục", "", ""),
    ("English name, Vietnam feed", "VnExpress International", "Vingroup to build 45,000 homes; Hoa Phat ships first rails", "", "HPG,VIC"),
    ("English symbol with exchange", "VnEconomy English", "FPT Corporation (HoSE: FPT) reports record overseas revenue", "", "FPT"),
    ("English symbol needs a cue", "VnExpress International", "FPT, MWG and HPG led gains on Friday", "", ""),
    ("English symbol with cue", "VnExpress International", "Foreign investors dump HPG shares for eighth session", "", "HPG"),
    ("world feed: name only", "Bloomberg Markets", "Vietcombank Plans $1 Billion Share Sale to Mizuho", "", "VCB"),
    ("world feed: three capitals are foreign tickers", "Bloomberg Markets", "RBC, ACB and SSI among lenders hit by new rule (HOSE: ACB)", "", ""),
    ("lowercase 'masan' is not the group (constructed)", "VnExpress International", "The masan dosa is popular in Hanoi", "", ""),
]


TAG_REVIEW_CASES = [
    ("ABB bare", VI, "ABB bị phạt 300 triệu USD vì hối lộ tại Nam Phi", ""),
    ("ABBank by name", VI, "ABBank sắp phát hành gần 193 triệu cp thưởng", "ABB"),
    ("ABB with a cue", VI, "Cổ phiếu ABB tăng trần phiên thứ hai", "ABB"),
    ("IDC bare", VI, "Theo IDC, thị trường máy tính phục hồi", ""),
    ("IDICO by name", VI, "IDICO chốt ngày trả cổ tức", "IDC"),
    ("MSN bare", VI, "Trang MSN đưa tin về kinh tế Việt Nam", ""),
    ("Masan by name", VI, "Lợi nhuận Masan tăng hơn gấp đôi", "MSN"),
    ("CMG bare", VI, "CMG mở thêm 200 nhà hàng Chipotle", ""),
    ("symbol + ETF", VI, "VNM ETF bị hủy niêm yết tại Mỹ", ""),
    ("ETF + symbol", VI, "Quỹ ETF VNM bán ròng cổ phiếu Việt Nam", ""),
    ("a real fund ticker next to ETF stays", VI, "Chứng chỉ quỹ ETF FUEVN100 tăng 2%", "FUEVN100"),
    ("VNM without ETF stays", VI, "VNM chốt quyền trả cổ tức đợt 2", "VNM"),
    ("foreign-market feed: symbol with cue", "Investing.com VN", "Cổ phiếu CAT bị phạt sau báo cáo quý", ""),
    ("foreign-market feed: liquid symbol", "Investing.com VN", "FPT, HPG dẫn dắt thị trường", ""),
    ("foreign-market feed: Vietnamese name", "Investing.com VN", "Vinamilk báo lãi quý 3 tăng 12%", "VNM"),
    ("lead symbol without the name", VI, "ABS: Thanh tra Chính phủ vào cuộc", ""),
    ("lead symbol with the name", VI, "SBG: Siba Group muốn phát hành 200 tỷ đồng trái phiếu chuyển đổi để làm gì?", "SBG"),
    ("EIB bare", VI, "EIB cấp khoản vay xanh 500 triệu euro", ""),
    ("Eximbank by name", VI, "Eximbank công bố kết quả kinh doanh Quý III", "EIB"),
]


ALERT_CASES = [
    ("company fined", VI, "HHP Global bị xử phạt giữa lúc cổ phiếu liên tục giảm sàn", CAT_LEGAL, "HHP"),
    ("xử phạt + company", VI, "Xử phạt HHP Global", CAT_LEGAL, "HHP"),
    ("two companies fined", VI, "KSB và HHP bị xử phạt", CAT_LEGAL, "HHP,KSB"),
    ("fined, name in between", VI, "BIMICO (KSB) của Chủ tịch Phan Tấn Đạt bị phạt 177,5 triệu đồng vì loạt vi phạm công bố thông tin", CAT_LEGAL, "KSB"),
    ("prosecution of the chairman", VI, "Khởi tố, bắt tạm giam nguyên Chủ tịch Novaland", CAT_LEGAL, "NVL"),
    ("tax arrears", VI, "Hòa Phát bị truy thu thuế hơn 20 tỷ đồng", CAT_LEGAL, "HPG"),
    ("inspected", VI, "Vinaconex bị thanh tra toàn diện các dự án", CAT_LEGAL, "VCG"),
    ("trading suspended", VI, "Cổ phiếu HBC bị đình chỉ giao dịch từ ngày 25/11", CAT_LISTING, "HBC"),
    ("delisting", VI, "HOSE huỷ niêm yết bắt buộc cổ phiếu HAG", CAT_LISTING, "HAG"),
    ("under control", VI, "Cổ phiếu QCG bị đưa vào diện kiểm soát", CAT_LISTING, "QCG"),
    ("disclaimer of opinion", VI, "Kiểm toán từ chối đưa ra ý kiến về BCTC của Hoàng Anh Gia Lai", CAT_AUDIT, "HAG"),
    ("late statements", VI, "HBC chậm nộp báo cáo tài chính kiểm toán năm 2025", CAT_AUDIT, "HBC"),
    ("late bond payment", VI, "Novaland tiếp tục chậm trả lãi trái phiếu hơn 500 tỷ đồng", CAT_DEBT, "NVL"),
    ("insolvent", VI, "Hoàng Anh Gia Lai mất khả năng thanh toán khoản nợ đến hạn", CAT_DEBT, "HAG"),
    ("English arrest", EN, "Former Novaland chairman arrested over bond fraud", CAT_LEGAL, "NVL"),
    ("English fine", EN, "Vietjet fined $5,000 for flight delays", CAT_LEGAL, "VJC"),
    ("English default", EN, "Novaland defaults on $300 mln convertible bond", CAT_DEBT, "NVL"),
    ("English delisting", EN, "Hoang Anh Gia Lai faces delisting after third straight loss", CAT_LISTING, "HAG"),
    ("the chairman prosecuted, company after the comma (real)", VI, "Chủ tịch Trịnh Văn Tuấn bị khởi tố, PC1 có thêm cổ đông lớn liên quan ngân hàng Big4", CAT_LEGAL, "PC1"),
    ("the CEO prosecuted, company after the comma (real)", VI, "Tổng Giám đốc Lưu Bách Đạt bị khởi tố, Hoá chất Đức Giang có động thái mới", CAT_LEGAL, "DGC"),
    ("shares into the control list (real)", VI, "Hóa chất Đức Giang vào diện kiểm soát", CAT_LISTING, "DGC"),
    ("bond delisting (real)", "CafeF CII", "CII11709: Quyết định hủy niêm yết trái phiếu CII_BOND2017-03", "", ""),
    ("bond delisting by name (real)", "CafeF LPB", "LPB: Quyết định của Sở GDCK Hà Nội về việc hủy niêm yết trái phiếu LPB122010 của LPB", "", ""),
    ("move to HOSE (real)", "CafeF VIB", "VIB chuẩn bị hủy đăng ký giao dịch trên UPCoM để niêm yết trên HoSE", "", ""),
    ("another company delisted, the bank after the comma (real)", "CafeF BID", "KSS hủy niêm yết, BIDV có \"méo mặt\" với khoản nợ 1.000 tỷ?", "", ""),
    ("another company's chairman prosecuted (real)", "CafeF HPG", "Trí Việt (TVC) báo lỗ thêm 113 tỷ sau khi ông Phạm Thanh Tùng bị khởi tố, khoản đầu tư 900 tỷ vào HPG đang bốc hơi 30%", "", ""),
    ("the borrower defaulted, not the bank", VI, "Khách vay BIDV vỡ nợ, ngân hàng rao bán khách sạn", "", ""),
    ("a customer was arrested", VI, "Khách hàng Techcombank bị bắt vì rửa tiền", "", ""),
    ("inspection found nothing", VI, "Thanh tra thuế tại Hòa Phát không phát hiện sai phạm", "", ""),
    ("bond extension succeeded", VI, "Novaland gia hạn thành công lô trái phiếu", "", ""),
    ("the company asks for others to be fined", VI, "Vinamilk kiến nghị xử phạt hàng giả", "", ""),
    ("a rival went bankrupt", EN, "KIDO Rival Files for Bankruptcy", "", ""),
    ("ABB is the Swiss group", VI, "ABB bị phạt 300 triệu USD vì hối lộ tại Nam Phi", "", ""),
    ("IDC is the research firm", VI, "Theo IDC, doanh số máy tính bị phạt nặng bởi thuế quan", "", ""),
    ("VNM ETF is a fund in New York", VI, "VNM ETF bị hủy niêm yết tại Mỹ", "", ""),
    ("CAT on a foreign-market feed is Caterpillar", "Investing.com VN", "Cổ phiếu CAT bị phạt sau báo cáo quý", "", ""),
    ("a symbol opening a headline needs the company after it", VI, "ABS: Thanh tra Chính phủ vào cuộc", "", ""),
    ("negated", VI, "Vinamilk khẳng định không bị xử phạt trong đợt kiểm tra vừa qua", "", ""),
    ("denied", VI, "Novaland bác bỏ tin đồn lãnh đạo bị bắt", "", ""),
    ("bare 'thanh tra' never alerts", VI, "SJC, PNJ, Phú Quý... lọt 'tầm ngắm' của Thanh tra Chính phủ", "", ""),
    ("bare 'phá sản' never alerts", VI, "Novaland và nỗi lo phá sản của các nhà thầu", "", ""),
    ("another organisation between", VI, "Novaland: Công ty Xây dựng Đại Nam bị khởi tố", "", ""),
    ("another organisation is the target", VI, "Vietcombank thông tin về vụ khởi tố cựu giám đốc Công ty Xây dựng Đại Nam", "", ""),
    ("the bank is the creditor", VI, "BIDV yêu cầu mở thủ tục phá sản đối với Công ty Thép Miền Trung", "", ""),
    ("individuals fined in another clause", VI, "Dùng 61 tài khoản thao túng cổ phiếu Kido, 3 cá nhân bị phạt 4,5 tỷ đồng", "", ""),
    ("a partner was fined", VI, "Đối tác của Vinhomes bị xử phạt vì xây sai phép", "", ""),
    ("someone posing as the bank", VI, "Giả danh nhân viên Vietcombank bị bắt tại Hà Nội", "", ""),
    ("an ex-employee", VI, "Nhân viên cũ Sacombank bị khởi tố", "", ""),
    ("fine overturned", VI, "Hòa Phát bị xử phạt nhưng tòa bác bỏ quyết định", "", ""),
    ("left the warning list", VI, "Cổ phiếu HAG chính thức thoát diện cảnh báo", "", ""),
    ("leadership is not an alert category", VI, "Loạt lãnh đạo cấp cao của PNJ từ nhiệm", "", ""),
    ("results are not an alert category", VI, "HBC báo lỗ quý thứ tư liên tiếp", "", ""),
    ("round-up of five tickers", VI, "HPG, FPT, MWG, VCB, TCB bị xử phạt", "", ""),
    ("English: a customer", EN, "Techcombank customer arrested in fraud case", "", ""),
    ("English: cleared", EN, "Vietjet fined but later cleared on appeal", "", ""),
    ("English: not", EN, "Novaland says shares will not be delisted", "", ""),
    ("unlinked article", VI, "Doanh nghiệp vàng bị xử phạt", "", ""),
]


CLASSIFY_CASES = [
    ("legal: fined (real)", VI, "HHP Global bị xử phạt giữa lúc cổ phiếu liên tục giảm sàn", "", CAT_LEGAL, "HHP", "xử phạt"),
    ("legal: two companies fined (real)", VI, "KSB và HHP bị xử phạt", "", CAT_LEGAL, "HHP,KSB", "xử phạt"),
    ("legal: prosecution", VI, "Khởi tố, bắt tạm giam nguyên Chủ tịch Novaland", "", CAT_LEGAL, "NVL", "khởi tố"),
    ("legal: tax arrears", VI, "Hòa Phát bị truy thu thuế hơn 20 tỷ đồng", "", CAT_LEGAL, "HPG", "truy thu thuế"),
    ("legal: inspection (real)", VI, "Chứng khoán Rồng Việt bị cơ quan thanh tra phạt hơn 712 triệu đồng", "", CAT_LEGAL, "VDS", "thanh tra"),
    ("legal: trigger in the summary sentence that names the company", VI, "Biến động lớn tại PNJ", "Cơ quan điều tra vừa khởi tố một phó tổng giám đốc của PNJ. Cổ phiếu ngành bán lẻ giảm mạnh.", CAT_LEGAL, "PNJ", "khởi tố"),
    ("legal: English", EN, "Former Novaland chairman arrested over bond fraud", "", CAT_LEGAL, "NVL", "arrested"),
    ("legal: English fine", EN, "Vietjet fined $5,000 for flight delays", "", CAT_LEGAL, "VJC", "fined"),
    ("legal trap: negated", VI, "Vinamilk khẳng định không bị xử phạt trong đợt kiểm tra vừa qua", "", "", "", ""),
    ("legal trap: denial", VI, "Novaland bác bỏ tin đồn lãnh đạo bị bắt", "", "", "", ""),
    ("legal trap: 'bị bắt buộc' is not an arrest", VI, "Cổ đông FPT bị bắt buộc lưu ký trước khi nhận cổ tức", "", "", "", ""),
    ("legal trap: another company is the subject", VI, "Vietcombank thông tin về vụ khởi tố cựu giám đốc Công ty Xây dựng Đại Nam", "", "", "", ""),
    ("legal trap: market-wide article listing five tickers", VI, "Khởi tố vụ thao túng giá: HPG, FPT, MWG, VCB, TCB giảm mạnh", "", "", "", ""),
    ("legal trap: company named in another sentence", VI, "Thị trường chờ tin từ Vingroup", "Vingroup công bố dự án mới. Trong khi đó, cơ quan điều tra khởi tố một doanh nghiệp xăng dầu.", "", "", ""),
    ("legal trap: English negation", EN, "Hoa Phat denies it was fined over emissions", "", "", "", ""),
    ("legal trap: article not linked to a ticker", VI, "Khởi tố giám đốc doanh nghiệp buôn lậu vàng", "", "", "", ""),
    ("listing: warning (real)", VI, "Lỗ lũy kế gần 284 tỷ đồng, UDCons tiếp tục đối mặt cảnh báo trên sàn chứng khoán", "Cổ phiếu UDC của CTCP Đầu tư Xây dựng UDCons (UPCoM: UDC) tiếp tục bị duy trì diện cảnh báo.", CAT_LISTING, "UDC", "diện cảnh báo"),
    ("listing: trading suspended", VI, "Cổ phiếu HBC bị đình chỉ giao dịch từ ngày 25/11", "", CAT_LISTING, "HBC", "đình chỉ giao dịch"),
    ("listing: delisting, old tone placement", VI, "HOSE huỷ niêm yết bắt buộc cổ phiếu HAG", "", CAT_LISTING, "HAG", "niêm yết"),
    ("listing: control", VI, "Cổ phiếu QCG bị đưa vào diện kiểm soát", "", CAT_LISTING, "QCG", "diện kiểm soát"),
    ("listing: English", EN, "Hoang Anh Gia Lai faces delisting after third straight loss", "", CAT_LISTING, "HAG", "delisting"),
    ("listing: leaving the warning list is a status change of the shares", VI, "Cổ phiếu HAG chính thức thoát diện cảnh báo", "", CAT_LISTING, "HAG", "thoát diện"),
    ("listing trap: a product is suspended, not trading", VI, "Vinamilk bị đình chỉ lưu hành một lô sữa tại thị trường nước ngoài", "", "", "", ""),
    ("listing trap: a warning in the everyday sense", VI, "Vietcombank cảnh báo thủ đoạn lừa đảo mới qua tin nhắn", "", "", "", ""),
    ("listing trap: hypothetical", VI, "Chuyên gia: nếu bị hủy niêm yết, cổ đông HBC vẫn còn quyền lợi", "", "", "", ""),
    ("listing trap: English negation", EN, "Novaland says shares will not be delisted", "", "", "", ""),
    ("audit: qualified opinion", VI, "Kiểm toán đưa ý kiến ngoại trừ với báo cáo tài chính của Novaland", "", CAT_AUDIT, "NVL", "ý kiến ngoại trừ"),
    ("audit: disclaimer", VI, "Kiểm toán từ chối đưa ra ý kiến về BCTC của Hoàng Anh Gia Lai", "", CAT_AUDIT, "HAG", "từ chối đưa ra ý kiến"),
    ("audit: late filing", VI, "HBC chậm nộp báo cáo tài chính kiểm toán năm 2025", "", CAT_AUDIT, "HBC", "chậm nộp báo cáo"),
    ("audit trap: the routine profit-variance explanation", VI, "Quốc Cường Gia Lai giải trình chênh lệch lợi nhuận sau soát xét", "", "", "", ""),
    ("audit: English", EN, "Auditor issues qualified opinion on Novaland accounts", "", CAT_AUDIT, "NVL", "qualified opinion"),
    ("audit trap: 'ngoại trừ' as an ordinary word", VI, "Cổ phiếu ngân hàng giảm đồng loạt, ngoại trừ VCB", "", "", "", ""),
    ("audit trap: negated", VI, "Hòa Phát không chậm nộp báo cáo tài chính quý nào trong năm", "", "", "", ""),
    ("audit trap: English, no trigger", EN, "Hoa Phat opinion piece: steel demand to rebound", "", "", "", ""),
    ("debt: late bond payment", VI, "Novaland tiếp tục chậm trả lãi trái phiếu hơn 500 tỷ đồng", "", CAT_DEBT, "NVL", "chậm trả lãi"),
    ("debt: insolvency", VI, "Hoàng Anh Gia Lai mất khả năng thanh toán khoản nợ đến hạn", "", CAT_DEBT, "HAG", "mất khả năng thanh toán"),
    ("debt trap: a subsidiary of the company", VI, "Công ty con của Hoàng Anh Gia Lai mất khả năng thanh toán", "", "", "", ""),
    ("debt: bond extension", VI, "HBC xin gia hạn lô trái phiếu 1.000 tỷ đồng thêm hai năm", "", CAT_DEBT, "HBC", "gia hạn"),
    ("debt: English default", EN, "Novaland defaults on $300 mln convertible bond", "", CAT_DEBT, "NVL", "defaults on"),
    ("debt trap: the bank is the creditor of another firm", VI, "BIDV yêu cầu mở thủ tục phá sản đối với Công ty Thép Miền Trung", "", "", "", ""),
    ("debt trap: negated", VI, "Hòa Phát khẳng định chưa từng chậm trả nợ gốc, lãi trái phiếu", "", "", "", ""),
    ("debt trap: a country, no company", VI, "Mỹ có thể sớm chạm trần nợ công, đối mặt nguy cơ vỡ nợ", "", "", "", ""),
    ("debt trap: English hypothetical", EN, "Analysts ask if Novaland could default on its bonds", "", "", "", ""),
    ("leadership: resignation (real)", VI, "Loạt lãnh đạo cấp cao của PNJ từ nhiệm", "", CAT_LEADERSHIP, "PNJ", "từ nhiệm"),
    ("leadership: dismissal (real)", VI, "VietinBank miễn nhiệm một Phó Tổng Giám đốc", "", CAT_LEADERSHIP, "CTG", "miễn nhiệm"),
    ("leadership: new CEO (real)", VI, "Sacombank có quyền tổng giám đốc mới", "", CAT_LEADERSHIP, "STB", "tổng giám đốc mới"),
    ("leadership: appointment", VI, "FPT bổ nhiệm ông Nguyễn Văn Khoa làm Tổng Giám đốc", "", CAT_LEADERSHIP, "FPT", "bổ nhiệm"),
    ("leadership: elected chair (real)", VI, "YEG bầu Chủ tịch và CEO mới, sẵn sàng cho giai đoạn tăng trưởng mới", "", CAT_LEADERSHIP, "YEG", "bầu chủ tịch"),
    ("leadership: English", EN, "Vinamilk chief executive resigns after two decades", "", CAT_LEADERSHIP, "VNM", "resigns"),
    ("leadership: English appointment", EN, "Techcombank appoints Jens Lottner as chief executive", "", CAT_LEADERSHIP, "TCB", "appoints"),
    ("leadership trap: a branch manager", VI, "Vietcombank bổ nhiệm giám đốc chi nhánh Bắc Ninh", "", "", "", ""),
    ("leadership trap: 'bầu Đức' is a nickname (real)", VI, "Bầu Đức rót tiền vào một lĩnh vực hoàn toàn mới", "Hoàng Anh Gia Lai của bầu Đức vừa công bố kế hoạch trồng cà phê, ông Đức tiếp tục giữ ghế chủ tịch.", "", "", ""),
    ("leadership trap: rumour denied", VI, "Masan phủ nhận tin Chủ tịch từ nhiệm", "", "", "", ""),
    ("leadership trap: English negation", EN, "Vingroup chairman says he will not step down", "", "", "", ""),
    ("capital: share offering (real)", VI, "Novaland lại lùi thời hạn chào bán cổ phiếu, các chủ nợ phải tiếp tục chờ", "", CAT_CAPITAL, "NVL", "chào bán cổ phiếu"),
    ("capital: bond issue (real)", VI, "SBT dự kiến chào bán 1,000 tỷ đồng trái phiếu ra công chúng để cơ cấu nợ vay", "", CAT_CAPITAL, "SBT", "chào bán"),
    ("capital: divestment (real)", VI, "Cen Land thoái vốn công ty con thứ 4 trong năm, cổ phiếu mất giá trên 60%", "", CAT_CAPITAL, "CRE", "thoái vốn"),
    ("capital: tender offer", VI, "Quỹ ngoại đăng ký chào mua công khai 20% cổ phần REE", "", CAT_CAPITAL, "REE", "chào mua công khai"),
    ("capital: charter capital (real)", VI, "MSB được chấp thuận tăng vốn điều lệ lên tối đa 46.800 tỷ đồng", "", CAT_CAPITAL, "MSB", "tăng vốn điều lệ"),
    ("capital: merger", VI, "Masan Consumer sáp nhập công ty nước giải khát", "", CAT_CAPITAL, "MCH", "sáp nhập"),
    ("capital: English", EN, "Masan Group to divest stake in Techcombank", "", CAT_CAPITAL, "MSN,TCB", "divest"),
    ("capital trap: issuing cards, not securities", VI, "Vietcombank phát hành thẻ tín dụng mới cho khách hàng trẻ", "", "", "", ""),
    ("capital trap: provinces merging", VI, "Vinhomes mở bán dự án mới sau sáp nhập tỉnh", "", "", "", ""),
    ("capital trap: negated", VI, "Hòa Phát không phát hành cổ phiếu trong năm nay", "", "", "", ""),
    ("capital trap: English, no trigger", EN, "Vinamilk issues statement on milk prices", "", "", "", ""),
    ("results: quarterly profit (real)", VI, "Viglacera Tiên Sơn báo lãi ròng quý 3 tụt dốc 57%", "", CAT_RESULTS, "VIT", "báo lãi"),
    ("results: pre-tax profit (real)", VI, "TPBank lãi trước thuế gần 7.500 tỷ đồng sau 9 tháng", "", CAT_RESULTS, "TPB", "lãi trước thuế"),
    ("results: plan beaten (real)", VI, "Lợi nhuận Masan tăng hơn gấp đôi, vượt kế hoạch cơ sở cả năm 2026", "", CAT_RESULTS, "MSN", "vượt kế hoạch"),
    ("results: loss", VI, "HBC báo lỗ quý thứ tư liên tiếp", "", CAT_RESULTS, "HBC", "báo lỗ"),
    ("results: English", EN, "Hoa Phat posts record quarterly profit on steel exports", "", CAT_RESULTS, "HPG", "quarterly profit"),
    ("results: English net loss", EN, "Vietnam Airlines reports net loss of $40 mln", "", CAT_RESULTS, "HVN", "net loss"),
    ("results trap: interest rates, not profit", VI, "Vietcombank giảm lãi suất kỳ hạn 6 tháng xuống 4,5%", "", "", "", ""),
    ("results trap: a security hole, not a loss", VI, "FPT cảnh báo lỗ hổng bảo mật trong quý cuối năm", "", "", "", ""),
    ("results trap: sector round-up", VI, "Lợi nhuận quý 3 ngành thép: HPG, HSG, NKG cùng tăng mạnh", "", "", "", ""),
    ("results trap: English, market profit-taking", EN, "Vietnam stocks slip as investors take profits in FPT shares", "", "", "", ""),
]


CLASSIFY_ARCHIVE_CASES = [
    ("profit-variance explanation", "CafeF KDC", "KDC: Giải trình chênh lệch lợi nhuận quý 3/2016 so với quý 3/2015", "", ""),
    ("profit-variance explanation, KQKD", "CafeF NKG", "NKG: Giải trình chênh lệch KQKD quý 1 năm 2019 so với cùng kỳ năm trước", "", ""),
    ("profit-variance after audit", "CafeF VIC", "VIC: Giải trình chênh lệch lợi nhuận đã kiểm toán năm 2025 so với cùng kỳ năm trước", "", ""),
    ("explanation that says profit rose is a result", "CafeF VCB", "VCB: Giải trình lợi nhuận quý 3 tăng 25% so với cùng kỳ", CAT_RESULTS, "gain"),
    ("variance explanation of the statements", "CafeF MWG", "MWG: Giải trình chênh lệch BCTC 9 tháng đầu năm 2021", "", ""),
    ("explanation of profit movement", "CafeF GMD", "GMD: Giải trình biến động lợi nhuận sau thuế 6 tháng đầu năm 2019 so với cùng kỳ năm trước", "", ""),
    ("quarterly statements", "CafeF FPT", "FPT: Báo cáo tài chính quý 3/2026", "", ""),
    ("late annual report is not an audit event", "CafeF DCM", "DCM: Nhắc nhở chậm công bố Báo cáo thường niên năm 2019", "", ""),
    ("auditor appointed at the AGM", "CafeF FPT", "FPT: Nghị quyết HĐQT về việc lựa chọn công ty kiểm toán năm 2026", "", ""),
    ("qualified opinion (real)", "CafeF HAG", "HAGL: Kiểm toán có ý kiến ngoại trừ về khoản phải thu 7.800 tỷ của nhóm An Phú", CAT_AUDIT, ""),
    ("qualified opinion explained (real)", "CafeF PLX", "PLX: Giải trình ý kiến kiểm toán ngoại trừ BCTC 6 tháng năm 2019", CAT_AUDIT, ""),
    ("going concern (real)", "CafeF HAG", "Hoàng Anh Gia Lai 6 năm liên tiếp bị kiểm toán nghi ngờ khả năng hoạt động liên tục", CAT_AUDIT, ""),
    ("emphasis of matter (real)", "CafeF HAG", "Bị kiểm toán nhấn mạnh vi phạm cam kết vay vốn, HAGL nói gì?", CAT_AUDIT, ""),
    ("late financial statements (real)", "CafeF VHC", "Vĩnh Hoàn tiếp tục bị nhắc nhở vì chậm nộp Báo cáo tài chính", CAT_AUDIT, ""),
    ("disclaimer", "CafeF HAG", "Kiểm toán từ chối đưa ra ý kiến về BCTC năm 2025 của Hoàng Anh Gia Lai", CAT_AUDIT, ""),
    ("no opinion", "CafeF NVL", "Kiểm toán không đưa ra ý kiến với BCTC bán niên của Novaland", CAT_AUDIT, ""),
    ("audit contract changed (real)", "CafeF HHV", "HHV: CBTT thay đổi hợp đồng kiểm toán năm 2015", CAT_AUDIT, ""),
    ("profit wiped out by the audit", "CafeF HAG", "Lợi nhuận Hoàng Anh Gia Lai bốc hơi sau kiểm toán", "", ""),
    ("English going concern", "VnExpress International", "Auditor raises going concern doubt over Novaland", CAT_AUDIT, ""),
    ("English routine report", "VnExpress International", "Novaland explains profit variance in quarterly report", "", ""),
    ("bond delisting (real)", "CafeF KBC", "KBC12006: 28.1.2022, hủy niêm yết 4.000.000 Trái phiếu Tổng Công ty Phát triển Đô thị Kinh Bắc - CTCP", "", ""),
    ("bond delisting by code (real)", "CafeF CII", "CII11713: Quyết định hủy niêm yết trái phiếu CII_BOND2017-04", "", ""),
    ("possible bond delisting (real)", "CafeF HDB", "HDB: Thông báo của HNX về việc có khả năng hủy bỏ niêm yết trái phiếu HDB124018", "", ""),
    ("covered warrant", "CafeF HPG", "Hủy niêm yết chứng quyền CHPG2301 của cổ phiếu HPG", "", ""),
    ("treasury-share cancellation (real)", "CafeF DBC", "DBC: Ngày 18/07/2019, hủy niêm yết 91.099.828 cổ phiếu", "", ""),
    ("capital cut (real)", "CafeF SHB", "SHB hủy niêm yết hơn 4,8 triệu cổ phiếu, giảm vốn điều lệ", "", ""),
    ("move off UPCoM to HOSE (real)", "CafeF HHV", "HHV: Hủy đăng ký giao dịch trên sàn UPCOM tại HNX", "", ""),
    ("move to HOSE", "CafeF VIB", "VIB chuẩn bị hủy đăng ký giao dịch trên UPCoM để niêm yết trên HoSE", "", ""),
    ("voluntary delisting to switch exchange", "CafeF ACB", "ACB hủy niêm yết tự nguyện trên HNX để chuyển sàn", "", ""),
    ("additional listing", "CafeF FPT", "FPT: Niêm yết bổ sung 120 triệu cổ phiếu", "", ""),
    ("a bank's online service", "CafeF VCB", "Vietcombank tạm ngừng giao dịch trực tuyến để nâng cấp hệ thống", "", ""),
    ("warning list (real)", "CafeF HAG", "HAG: Quyết định đưa cổ phiếu vào diện cảnh báo", CAT_LISTING, ""),
    ("control list (real)", "CafeF HAG", "Hoàng Anh Gia Lai (HAG): Cổ phiếu bị đưa vào diện kiểm soát từ ngày 28/4, chỉ được giao dịch phiên chiều", CAT_LISTING, ""),
    ("restricted trading (real)", "CafeF DGC", "Cổ phiếu DGC của Hóa chất Đức Giang bị hạn chế giao dịch từ ngày 26/5", CAT_LISTING, ""),
    ("out of the warning list (real)", "CafeF DXG", "DXG: Quyết định đưa cổ phiếu ra khỏi diện cảnh báo từ 6.8.2021", CAT_LISTING, ""),
    ("trading suspended", "CafeF EVF", "Chậm nộp báo cáo soát xét, EVF, HPI và 6 mã chứng khoán khác bị tạm ngừng giao dịch", CAT_LISTING, ""),
    ("mandatory delisting", "CafeF HAG", "HOSE cảnh báo cổ phiếu HAG có thể bị hủy niêm yết bắt buộc", CAT_LISTING, ""),
    ("English bond delisting", "VnExpress International", "Novaland bonds delisted from HNX", "", ""),
    ("English share delisting", "VnExpress International", "Hoang Anh Gia Lai shares face delisting after third straight loss", CAT_LISTING, ""),
    ("a client's bankruptcy (real)", "CafeF VHC", "Vĩnh Hoàn khẳng định Hanjin phá sản không ảnh hưởng đến công ty", "", ""),
    ("a US dairy's bankruptcy (real)", "CafeF VNM", "Công ty sữa bò lớn nhất Mỹ nộp đơn phá sản và bài toán tăng trưởng của Vinamilk", "", ""),
    ("a debtor of the company files (real)", "CafeF PVD", "Công ty liên quan đến khoản nợ 107 tỷ đồng của PV Drilling (PVD) nộp đơn xin phá sản", "", ""),
    ("partner bankrupt (real)", "CafeF PTB", "Phú Tài (PTB) có nguy cơ mất gần 80 tỷ đồng khi NOBLE HOUSE của Mỹ phá sản?", "", ""),
    ("court rejects the petition (real)", "CafeF CTD", "Tòa án bác yêu cầu mở thủ tục phá sản đối với Coteccons của Ricons", "", ""),
    ("court decides not to open (real)", "CafeF CTD", "CTD: Quyết định của Tòa án nhân dân TP.HCM về việc Quyết định không mở thủ tục phá sản đối với Coteccons", "", ""),
    ("another company's late bond payment (real)", "CafeF KDC", "Thái Tuấn chậm thanh toán trái phiếu, Kido thoái vốn ở công ty con", "", ""),
    ("a customer at risk owing the company (real)", "CafeF SAB", "'Huyền thoại' nước giải khát báo lỗ 20 quý liên tiếp, nguy cơ phá sản vì khoản nợ gần 490 tỷ đồng với Sabeco", "", ""),
    ("successful extension", "CafeF NVL", "Novaland gia hạn thành công lô trái phiếu 1.000 tỷ đồng", "", ""),
    ("repaid early", "CafeF NVL", "Novaland trả nợ trước hạn lô trái phiếu 500 tỷ đồng", "", ""),
    ("late bond interest", "CafeF NVL", "Novaland chậm trả lãi trái phiếu hơn 500 tỷ đồng", CAT_DEBT, ""),
    ("petition against the company", "CafeF CTD", "Ricons yêu cầu mở thủ tục phá sản đối với Coteccons", CAT_DEBT, ""),
    ("asks to extend", "CafeF HBC", "HBC xin gia hạn lô trái phiếu 1.000 tỷ đồng thêm hai năm", CAT_DEBT, ""),
    ("English partner bankrupt", "VnExpress International", "Hanjin bankruptcy hits Vinh Hoan shipments", "", ""),
    ("English company defaults", "VnExpress International", "Novaland defaults on $300 mln convertible bond", CAT_DEBT, ""),
    ("decline read as gain before (real)", "CafeF DXG", "Đất Xanh (DXG): Lãi ròng quý 1 giảm nhẹ xuống 307 tỷ đồng", CAT_RESULTS, "loss"),
    ("sharp decline (real)", "CafeF VGC", "Viglacera (VGC) báo lãi quý 1/2018 đạt 119 tỷ đồng, giảm 40% so với cùng kỳ", CAT_RESULTS, "loss"),
    ("growth (real)", "CafeF MSN", "Masan Group: Lãi ròng quý 3 tăng gấp 3 cùng kỳ lên 2.228 tỷ đồng nhờ thắng kiện với Jacobs Group", CAT_RESULTS, "gain"),
    ("record (real)", "CafeF NLG", "Nam Long (NLG) báo lãi kỷ lục 756 tỷ đồng trong năm 2017", CAT_RESULTS, "gain"),
    ("level only, no direction (real)", "CafeF CTG", "9 tháng, Vietinbank báo lãi 7.232 tỷ đồng", CAT_RESULTS, ""),
    ("rising bad debt is not a profit gain (real)", "CafeF EIB", "Eximbank: Tỷ lệ nợ xấu tăng đột biến lên 5,3%, lợi nhuận 6 tháng chưa nổi 80 tỷ đồng", CAT_RESULTS, ""),
    ("lowest cost ratio is not a loss (real)", "CafeF SHB", "SHB lãi trước thuế 6.860 tỷ đồng trong 6 tháng đầu năm, CIR thấp nhất toàn ngành", CAT_RESULTS, ""),
    ("plan for next year (real)", "CafeF DPM", "Đạm Phú Mỹ (DPM) đặt mục tiêu lãi sau thuế năm 2022 đạt gần 1.000 tỷ đồng", "", ""),
    ("plan with growth (real)", "CafeF OCB", "OCB đặt mục tiêu lợi nhuận tăng 39% trong năm 2026", "", ""),
    ("plan to fall (real)", "CafeF SAB", "ĐHĐCĐ Sabeco (SAB): Đặt kế hoạch lợi nhuận giảm mạnh về 3.252 tỷ đồng", "", ""),
    ("estimate (real)", "CafeF GVR", "Tập đoàn Cao su (GVR) ước lãi trước thuế quý 2 tăng 27%", "", ""),
    ("expected (real)", "CafeF CII", "Lợi nhuận 2026 dự kiến giảm 34%, CII dồn lực cho danh mục hạ tầng 21 tỷ USD", "", ""),
    ("forecast (real)", "CafeF PVD", "Giá cho thuê giàn khoan neo cao kỷ lục, PVD được dự báo lãi nghìn tỷ trong năm 2024", "", ""),
    ("plan beaten is a result (real)", "CafeF MWG", "MWG lãi kỷ lục quý 3, vượt kế hoạch cả năm sau 9 tháng", CAT_RESULTS, "gain"),
    ("accumulated losses cleared", "CafeF HAG", "Hoàng Anh Gia Lai xóa lỗ lũy kế sau quý 3", CAT_RESULTS, "gain"),
    ("back to profit", "CafeF VIT", "Sau hai quý liên tiếp lỗ, Viglacera Tiên Sơn đã có lãi trở lại", CAT_RESULTS, "gain"),
    ("the company's profit, named after 'của' (real)", "CafeF SAB", "Bất chấp mùa Worldcup, lợi nhuận quý 2 của Sabeco vẫn sụt giảm 7% so với cùng kỳ năm trước", CAT_RESULTS, "loss"),
    ("plan, then the comparison (real)", "CafeF DPM", "Năm 2017 Đạm Phú Mỹ đặt mục tiêu lãi ròng 823 tỷ đồng, giảm 29% so với lợi nhuận đạt được năm 2016", "", ""),
    ("a broker's 'may fall' (real)", "CafeF HPG", "Lo ngại dự án chậm bàn giao khiến lợi nhuận Hòa Phát có thể giảm 200 tỷ đồng", "", ""),
    ("English decline", "VnExpress International", "Hoa Phat quarterly profit falls 40% on weak steel demand", CAT_RESULTS, "loss"),
    ("English plan", "VnExpress International", "Vinamilk targets net profit growth of 5% in 2027", "", ""),
]


@pytest.fixture(scope="module")
def tg():
    return default_tagger()


def _ids(rows):
    return [r[0] for r in rows]


def test_ticker_names_embedded():
    names = ticker_names()
    assert len(names) >= 1500
    for ticker, name, _ in CURATED_ALIASES:
        if ticker:
            assert names.get(ticker), f"curated name {name!r} points at unknown ticker {ticker}"


@pytest.mark.parametrize("name,source,title,summary,want", TAG_CASES, ids=_ids(TAG_CASES))
def test_tag(tg, name, source, title, summary, want):
    assert ",".join(tg.tag(source, title, summary)) == want


@pytest.mark.parametrize("name,source,title,want", TAG_REVIEW_CASES, ids=_ids(TAG_REVIEW_CASES))
def test_tag_review_fixes(tg, name, source, title, want):
    assert ",".join(tg.tag(source, title, "")) == want


def test_legal_key():
    cases = {
        "Công ty Cổ phần Tập đoàn Hòa Phát": LF_GROUP + " " + norm_vn("hòa phát"),
        "Công ty Cổ phần Sữa Việt Nam": "sữa việt nam",
        "Tập đoàn Vingroup - Công ty CP": LF_GROUP + " vingroup",
        "Tổng Công ty Khí Việt Nam - Công ty Cổ phần": LF_GENERAL + " khí việt nam",
        "Công ty Cổ phần FPT": "",  # one short word: the symbol rule covers it
        "Công ty Cổ phần 32": "",
        "Công ty Cổ phần Vinhomes": "vinhomes",
    }
    for name, want in cases.items():
        assert legal_key(name) == want, name


def test_split_sentences():
    got = split_sentences("Lãi 1.000 tỷ tại TP.HCM. Cổ phiếu tăng 5,5%! Hết")
    assert got == ["Lãi 1.000 tỷ tại TP.HCM.", "Cổ phiếu tăng 5,5%!", "Hết"]


def test_kind_of_fallbacks():
    assert kind_of("CafeF HPG") == SourceKind.DOMESTIC
    assert kind_of("X: Bloomberg") == SourceKind.UNKNOWN
    assert is_english("Bloomberg Markets")
    assert not is_english(VI)


def test_norm_vn_and_fold():
    cases = [
        ("Hoà Phát", "hòa phát", "hoa phat"),
        ("Hòa Phát", "hòa phát", "hoa phat"),
        ("HUỶ NIÊM YẾT", "hủy niêm yết", "huy niem yet"),
        ("Đạm Cà Mau", "đạm cà mau", "dam ca mau"),
    ]
    for raw, norm, fold in cases:
        assert norm_vn(raw) == norm
        assert fold_ascii(norm_vn(raw)) == fold


@pytest.mark.parametrize("name,source,title,cat,tickers", ALERT_CASES, ids=_ids(ALERT_CASES))
def test_alert_for(tg, name, source, title, cat, tickers):
    linked = tg.tag(source, title, "")
    m = tg.alert_for(source, title, linked)
    if not cat:
        assert m is None, f"alerts {m}"
        return
    assert m is not None, f"no alert (linked to {linked})"
    assert m.category == cat
    assert ",".join(m.tickers) == tickers


@pytest.mark.parametrize("name,source,title,summary,cat,tickers,phrase", CLASSIFY_CASES, ids=_ids(CLASSIFY_CASES))
def test_classify(tg, name, source, title, summary, cat, tickers, phrase):
    linked = tg.tag(source, title, summary)
    m = tg.classify(source, title, summary, linked)
    if not cat:
        assert m is None, f"labelled {m}"
        return
    assert m is not None, f"no label (linked to {linked})"
    assert m.category == cat
    assert ",".join(m.tickers) == tickers
    assert phrase in m.phrase.lower()


def test_classify_cases_cover_every_category():
    positives = Counter(c[4] for c in CLASSIFY_CASES if c[4])
    traps = Counter(c[0].split(":", 1)[0].removesuffix(" trap") for c in CLASSIFY_CASES if not c[4])
    for cat in CATEGORY_ORDER:
        assert positives[cat] >= 3, cat
        assert traps[cat] >= 2, cat
        assert CATEGORY_LABEL_VI[cat]
    assert ALERT_CATEGORIES == {CAT_LEGAL, CAT_LISTING, CAT_AUDIT, CAT_DEBT}


def test_classify_needs_linked_ticker(tg):
    assert tg.classify(VI, "Novaland bị xử phạt", "", []) is None
    assert tg.classify(VI, "Novaland bị xử phạt", "", ["HPG"]) is None
    assert tg.classify("Some New Feed", "Novaland bị xử phạt", "", ["NVL"]) is None


@pytest.mark.parametrize("name,source,title,cat,direction", CLASSIFY_ARCHIVE_CASES, ids=_ids(CLASSIFY_ARCHIVE_CASES))
def test_classify_archive_review(tg, name, source, title, cat, direction):
    linked = tg.tag(source, title, "")
    m = tg.classify(source, title, "", linked)
    if not cat:
        # Only these categories are judged on the negative cases.
        assert m is None or m.category not in (CAT_AUDIT, CAT_LISTING, CAT_DEBT, CAT_RESULTS), f"labelled {m}"
        return
    assert m is not None, f"no label (linked to {linked})"
    assert m.category == cat
    if cat == CAT_RESULTS:
        assert m.direction == direction

