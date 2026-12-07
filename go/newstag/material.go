package newstag

import (
	"regexp"
	"sort"
	"strings"
)

// Material-event labels.
//
// A label says what an article reports about a company (a prosecution, a
// trading suspension, a resignation, quarterly results). It is not a forecast
// of the price.
//
// Rules, in order of importance:
//
//   - the article must already be linked to the ticker, and the trigger phrase
//     must sit in the same headline or sentence as that company;
//   - a sentence naming more than two companies is a round-up and labels none;
//   - a negated or hypothetical trigger ("không bị xử phạt", "nếu bị hủy niêm
//     yết", "thoát diện cảnh báo") labels nothing;
//   - when the words next to the trigger name some other organisation ("khởi
//     tố cựu giám đốc Công ty ABC"), the event belongs to that organisation;
//   - a phrase with an everyday sense is listed only in its market form
//     ("đình chỉ giao dịch", never "đình chỉ" alone).
//
// The matched words are kept with the label so a reader can see why.
const (
	CatLegal      = "legal"
	CatListing    = "listing"
	CatAudit      = "audit"
	CatDebt       = "debt"
	CatLeadership = "leadership"
	CatCapital    = "capital"
	CatResults    = "results"
)

// categoryOrder is the priority when one article matches several categories.
var categoryOrder = []string{CatLegal, CatListing, CatAudit, CatDebt, CatLeadership, CatCapital, CatResults}

// CategoryLabelVI is the plain Vietnamese label shown to the user.
var CategoryLabelVI = map[string]string{
	CatLegal:      "Pháp lý",
	CatListing:    "Tình trạng niêm yết",
	CatAudit:      "Kiểm toán",
	CatDebt:       "Nợ",
	CatLeadership: "Lãnh đạo",
	CatCapital:    "Vốn và sở hữu",
	CatResults:    "Kết quả kinh doanh",
}

// AlertCategories are the categories AlertFor can return.
var AlertCategories = map[string]bool{CatLegal: true, CatListing: true, CatAudit: true, CatDebt: true}

// trigger is one phrase. seq must appear as consecutive words (a trailing "*"
// matches any ending). When then is set, one of its phrases must also start
// within gap words after seq. notNext lists words that, directly after seq,
// give the phrase another sense ("bị bắt buộc", "sáp nhập tỉnh").
type trigger struct {
	cat     string
	seq     string
	then    []string
	gap     int
	notNext []string
	// need: the sentence must also contain one of these phrases (or the
	// linked company's symbol, for the listing rules).
	need []string
	// notIn: the sentence must contain none of these phrases.
	notIn []string
	// subject: where the linked company must stand, with only filler words
	// between it and the trigger: "before" ("Novaland chậm trả lãi"),
	// "after" ("mở thủ tục phá sản đối với Coteccons"), "either", or "".
	subject string
	// noQty: the trigger must not be followed by a quantity ("hủy niêm yết
	// 91.099.828 cổ phiếu" cancels treasury shares, it is not a delisting).
	noQty bool
}

var triggersVI = []trigger{
	// legal / enforcement
	{cat: CatLegal, seq: "khởi tố"},
	{cat: CatLegal, seq: "truy tố"},
	{cat: CatLegal, seq: "bắt tạm giam"},
	{cat: CatLegal, seq: "tạm giam"},
	{cat: CatLegal, seq: "bị bắt", notNext: []string{"buộc", "chước", "kịp", "gặp", "nạt"}},
	{cat: CatLegal, seq: "cấm xuất cảnh"},
	{cat: CatLegal, seq: "thanh tra"},
	{cat: CatLegal, seq: "xử phạt"},
	{cat: CatLegal, seq: "bị phạt"},
	{cat: CatLegal, seq: "truy thu thuế"},
	{cat: CatLegal, seq: "truy thu"},
	{cat: CatLegal, seq: "cưỡng chế thuế"},
	{cat: CatLegal, seq: "thao túng cổ phiếu"},
	{cat: CatLegal, seq: "thao túng giá"},
	// listing status: the company's own SHARES only (bond and warrant
	// delistings, moves to HOSE and treasury-share cancellations are not
	// listing events).
	{cat: CatListing, seq: "diện cảnh báo", notIn: listingNotIn},
	{cat: CatListing, seq: "diện kiểm soát", notIn: listingNotIn},
	{cat: CatListing, seq: "diện hạn chế giao dịch", notIn: listingNotIn},
	{cat: CatListing, seq: "ra khỏi diện", then: []string{"cảnh báo", "kiểm soát", "hạn chế"}, gap: 1, notIn: listingNotIn},
	{cat: CatListing, seq: "thoát diện", then: []string{"cảnh báo", "kiểm soát", "hạn chế"}, gap: 1, notIn: listingNotIn},
	{cat: CatListing, seq: "hạn chế giao dịch", notNext: listingNotNext, need: listingNeed, notIn: listingNotIn},
	{cat: CatListing, seq: "đình chỉ giao dịch", notNext: listingNotNext, need: listingNeed, notIn: listingNotIn},
	{cat: CatListing, seq: "tạm ngừng giao dịch", notNext: listingNotNext, need: listingNeed, notIn: listingNotIn},
	{cat: CatListing, seq: "hủy niêm yết bắt buộc", notIn: listingNotIn},
	{cat: CatListing, seq: "hủy bỏ niêm yết bắt buộc", notIn: listingNotIn},
	{cat: CatListing, seq: "hủy đăng ký giao dịch bắt buộc", notIn: listingNotIn},
	{cat: CatListing, seq: "hủy niêm yết", noQty: true, notIn: listingNotIn},
	{cat: CatListing, seq: "hủy bỏ niêm yết", noQty: true, notIn: listingNotIn},
	// audit: an auditor's opinion or a missing report. The profit-variance
	// explanation ("giải trình chênh lệch lợi nhuận", filed whenever profit
	// moves more than 10%) is routine and is NOT an audit event.
	{cat: CatAudit, seq: "ý kiến ngoại trừ"},
	{cat: CatAudit, seq: "ý kiến kiểm toán", then: []string{"ngoại trừ", "loại trừ", "trái ngược"}, gap: 2},
	{cat: CatAudit, seq: "kiểm toán ngoại trừ"},
	{cat: CatAudit, seq: "kết luận ngoại trừ"},
	{cat: CatAudit, seq: "soát xét", then: []string{"ngoại trừ", "loại trừ"}, gap: 4},
	{cat: CatAudit, seq: "ý kiến trái ngược"},
	{cat: CatAudit, seq: "từ chối đưa ra ý kiến"},
	{cat: CatAudit, seq: "không đưa ra ý kiến", need: []string{"kiểm toán", "soát xét", "bctc", "báo cáo tài chính"}},
	{cat: CatAudit, seq: "từ chối kiểm toán"},
	{cat: CatAudit, seq: "nhấn mạnh", need: []string{"kiểm toán", "soát xét"}},
	{cat: CatAudit, seq: "khả năng hoạt động liên tục"},
	{cat: CatAudit, seq: "hoạt động liên tục", need: []string{"kiểm toán", "soát xét", "nghi ngờ", "nghi vấn"}},
	{cat: CatAudit, seq: "chậm nộp", then: auditReports, gap: 2},
	{cat: CatAudit, seq: "chậm công bố", then: auditReports, gap: 3},
	{cat: CatAudit, seq: "không nộp", then: auditReports, gap: 2},
	{cat: CatAudit, seq: "chưa nộp", then: auditReports, gap: 2},
	{cat: CatAudit, seq: "chưa công bố", then: auditReports, gap: 3},
	{cat: CatAudit, seq: "hủy hợp đồng kiểm toán"},
	{cat: CatAudit, seq: "chấm dứt hợp đồng kiểm toán"},
	{cat: CatAudit, seq: "thay đổi hợp đồng kiểm toán"},
	{cat: CatAudit, seq: "kiểm toán viên rút"},
	{cat: CatAudit, seq: "công ty kiểm toán rút"},
	{cat: CatAudit, seq: "sau kiểm toán", then: []string{"bốc hơi", "chuyển lỗ", "tăng lỗ", "thành lỗ"}, gap: 6, notIn: []string{"giải trình"}},
	// debt: the company as the DEBTOR, named right before (or, for a
	// bankruptcy petition, right after) the trigger. A counterparty's
	// bankruptcy, a court refusing a petition, a successful extension or
	// repayment is not a debt label.
	{cat: CatDebt, seq: "chậm trả", then: []string{"trái phiếu", "gốc", "lãi", "nợ"}, gap: 3, subject: "before"},
	{cat: CatDebt, seq: "chậm thanh toán", then: []string{"trái phiếu", "gốc", "lãi", "nợ"}, gap: 3, subject: "before"},
	{cat: CatDebt, seq: "mất khả năng thanh toán", subject: "before"},
	{cat: CatDebt, seq: "mất khả năng trả nợ", subject: "before"},
	{cat: CatDebt, seq: "vỡ nợ", subject: "before"},
	{cat: CatDebt, seq: "nộp đơn", then: []string{"phá sản", "xin phá sản"}, gap: 1, subject: "before"},
	{cat: CatDebt, seq: "phá sản", notNext: []string{"tư", "doanh"}, subject: "before"},
	{cat: CatDebt, seq: "mở thủ tục phá sản", subject: "either"},
	{cat: CatDebt, seq: "xin gia hạn", then: debtExtend, gap: 3, subject: "before", notIn: []string{"thành công"}},
	{cat: CatDebt, seq: "đề nghị gia hạn", then: debtExtend, gap: 3, subject: "before", notIn: []string{"thành công"}},
	{cat: CatDebt, seq: "muốn gia hạn", then: debtExtend, gap: 3, subject: "before", notIn: []string{"thành công"}},
	{cat: CatDebt, seq: "kéo dài thời hạn", then: debtExtend, gap: 3, subject: "before", notIn: []string{"thành công"}},
	{cat: CatDebt, seq: "lùi thời hạn trả", subject: "before"},
	// leadership change
	{cat: CatLeadership, seq: "từ nhiệm"},
	{cat: CatLeadership, seq: "miễn nhiệm"},
	{cat: CatLeadership, seq: "bãi nhiệm"},
	{cat: CatLeadership, seq: "từ chức"},
	{cat: CatLeadership, seq: "bổ nhiệm", then: []string{"chủ tịch", "tổng giám đốc", "tổng giám", "ceo", "tgđ"}, gap: 5},
	// "bầu" alone is also a nickname ("bầu Đức"), so only the full forms.
	{cat: CatLeadership, seq: "bầu chủ tịch"},
	{cat: CatLeadership, seq: "bầu tân chủ tịch"},
	{cat: CatLeadership, seq: "bầu làm chủ tịch"},
	{cat: CatLeadership, seq: "được bầu", then: []string{"chủ tịch"}, gap: 5},
	{cat: CatLeadership, seq: "bầu ông", then: []string{"chủ tịch"}, gap: 7},
	{cat: CatLeadership, seq: "bầu bà", then: []string{"chủ tịch"}, gap: 7},
	{cat: CatLeadership, seq: "tân chủ tịch"},
	{cat: CatLeadership, seq: "tân tổng giám đốc"},
	{cat: CatLeadership, seq: "chủ tịch mới"},
	{cat: CatLeadership, seq: "tổng giám đốc mới"},
	{cat: CatLeadership, seq: "thay tổng giám đốc"},
	{cat: CatLeadership, seq: "thay chủ tịch"},
	// capital and ownership
	{cat: CatCapital, seq: "phát hành", then: []string{"cổ phiếu", "trái phiếu", "riêng lẻ", "esop", "cp"}, gap: 5},
	{cat: CatCapital, seq: "chào bán", then: []string{"cổ phiếu", "trái phiếu", "riêng lẻ", "cổ phần", "cp"}, gap: 5},
	{cat: CatCapital, seq: "chào mua công khai"},
	{cat: CatCapital, seq: "thoái vốn"},
	{cat: CatCapital, seq: "thoái hết vốn"},
	{cat: CatCapital, seq: "thoái toàn bộ vốn"},
	{cat: CatCapital, seq: "sáp nhập", notNext: []string{"tỉnh", "xã", "phường", "huyện", "địa", "đơn"}},
	{cat: CatCapital, seq: "thâu tóm"},
	{cat: CatCapital, seq: "tăng vốn điều lệ"},
	{cat: CatCapital, seq: "tăng vốn"},
	{cat: CatCapital, seq: "cổ đông lớn"},
	{cat: CatCapital, seq: "mua cổ phiếu quỹ"},
	// results
	{cat: CatResults, seq: "báo lãi", notNext: []string{"suất"}},
	{cat: CatResults, seq: "báo lỗ", notNext: []string{"hổng"}},
	{cat: CatResults, seq: "thoát lỗ"},
	{cat: CatResults, seq: "có lãi trở lại"},
	{cat: CatResults, seq: "xóa lỗ lũy kế"},
	{cat: CatResults, seq: "lỗ lũy kế"},
	{cat: CatResults, seq: "vượt kế hoạch"},
	{cat: CatResults, seq: "hoàn thành kế hoạch"},
	{cat: CatResults, seq: "kết quả kinh doanh quý"},
	{cat: CatResults, seq: "lợi nhuận", then: []string{"quý", "tháng", "năm", "sau thuế", "trước thuế", "tăng", "giảm", "gấp"}, gap: 3},
	{cat: CatResults, seq: "lãi", then: []string{"quý", "tháng", "ròng", "sau thuế", "trước thuế"}, gap: 3, notNext: []string{"suất", "vay", "kép", "tiền"}},
	{cat: CatResults, seq: "lỗ", then: []string{"quý", "tháng", "ròng", "sau thuế", "trước thuế"}, gap: 3, notNext: []string{"hổng", "tai"}},
}

// Listing rules apply to the company's own shares.
var (
	listingNotIn = []string{
		"trái phiếu", "chứng quyền", "cw", "chứng chỉ quỹ", "ccq", "quỹ etf",
		"niêm yết bổ sung", "đăng ký giao dịch bổ sung", "chuyển sàn", "chuyển niêm yết", "chuyển sang niêm yết",
		"sang hose", "sang hsx", "lên hose", "lên hsx", "niêm yết trên hose", "niêm yết lần đầu", "chào sàn", "tự nguyện",
		"cổ phiếu quỹ", "ngân hàng điện tử", "ứng dụng", "thẻ", "chi nhánh", "phòng giao dịch",
	}
	listingNotNext = []string{"trực", "online", "tại", "trên", "với", "thẻ", "qua", "ngoại", "điện", "ứng"}
	listingNeed    = []string{"cổ phiếu", "mã", "chứng khoán", "hose", "hsx", "hnx", "upcom", "sàn", "sở giao dịch"}
	// auditReports: the reports whose absence is an audit event. A late
	// annual report or governance report is not.
	auditReports = []string{"báo cáo tài chính", "bctc", "báo cáo kiểm toán", "báo cáo soát xét", "báo cáo tài chính kiểm toán"}
	debtExtend   = []string{"trái phiếu", "lô trái phiếu", "nợ", "khoản nợ", "thanh toán"}
	// planWords make a profit or loss figure a plan, a target or an estimate,
	// not a result: no results label.
	planWordsVI = [][]string{{"kế", "hoạch"}, {"mục", "tiêu"}, {"dự", "kiến"}, {"ước"}, {"dự", "báo"}, {"kỳ", "vọng"},
		{"chỉ", "tiêu"}, {"tham", "vọng"}, {"đặt"}, {"dự", "phóng"}, {"có", "thể"}}
	planWordsEN = [][]string{{"plan"}, {"plans"}, {"target"}, {"targets"}, {"forecast"}, {"forecasts"}, {"expects"},
		{"expected"}, {"estimate"}, {"estimates"}, {"estimated"}, {"aims"}, {"guidance"}, {"projected"}, {"projects"}}
	// Result direction words. Both or neither: no direction.
	gainWordsVI = [][]string{{"tăng"}, {"vượt"}, {"kỷ", "lục"}, {"đột", "biến"}, {"gấp"}, {"thoát", "lỗ"}, {"lãi", "trở", "lại"},
		{"có", "lãi"}, {"cao", "nhất"}, {"bứt", "phá"}, {"xóa", "lỗ"}}
	lossWordsVI = [][]string{{"giảm"}, {"lỗ"}, {"sụt"}, {"tụt"}, {"lao", "dốc"}, {"đi", "lùi"}, {"bốc", "hơi"}, {"thấp", "nhất"}, {"âm"}}
	gainWordsEN = [][]string{{"rise"}, {"rises"}, {"rose"}, {"jump"}, {"jumps"}, {"jumped"}, {"surge"}, {"surges"}, {"surged"},
		{"soar"}, {"soars"}, {"soared"}, {"record"}, {"beats"}, {"doubles"}, {"doubled"}, {"higher"}, {"up"}, {"grows"}, {"grew"}}
	lossWordsEN = [][]string{{"fall"}, {"falls"}, {"fell"}, {"drop"}, {"drops"}, {"dropped"}, {"slump"}, {"slumps"}, {"plunge"},
		{"plunges"}, {"plunged"}, {"decline"}, {"declines"}, {"declined"}, {"loss"}, {"losses"}, {"lower"}, {"down"}}
	// "lỗ" after these words is a loss being wiped out: "xóa lỗ lũy kế", "bù đắp hết khoản lỗ".
	lossUndo = map[string]bool{"thoát": true, "xóa": true, "hết": true, "bù": true, "đắp": true}
	// Words allowed between the company and a debt trigger.
	subjectFillersVI = map[string]bool{"bị": true, "đã": true, "sẽ": true, "có": true, "nguy": true, "cơ": true, "đứng": true,
		"trước": true, "tiếp": true, "tục": true, "lại": true, "vẫn": true, "chính": true, "thức": true, "đang": true, "phải": true,
		"bất": true, "ngờ": true, "cũng": true, "chưa": true, "liên": true, "đối": true, "với": true, "yêu": true, "cầu": true}
	subjectFillersEN = map[string]bool{"has": true, "had": true, "is": true, "was": true, "to": true, "may": true, "will": true,
		"now": true, "formally": true, "officially": true, "again": true, "also": true, "been": true, "against": true, "for": true}
	bondCodeRe = regexp.MustCompile(`^[A-Z]{3,5}[0-9]{3,}$`)
)

var triggersEN = []trigger{
	{cat: CatLegal, seq: "prosecut*"},
	{cat: CatLegal, seq: "indict*"},
	{cat: CatLegal, seq: "arrest*"},
	{cat: CatLegal, seq: "detain*"},
	{cat: CatLegal, seq: "fined"},
	{cat: CatLegal, seq: "tax arrears"},
	{cat: CatLegal, seq: "back taxes"},
	{cat: CatLegal, seq: "under investigation"},
	{cat: CatLegal, seq: "stock manipulation"},
	{cat: CatLegal, seq: "travel ban"},
	{cat: CatListing, seq: "delist*", notIn: listingNotInEN},
	{cat: CatListing, seq: "trading suspension", notIn: listingNotInEN},
	{cat: CatListing, seq: "suspended from trading", notIn: listingNotInEN},
	{cat: CatListing, seq: "trading halt*", notIn: listingNotInEN},
	{cat: CatListing, seq: "under warning", notIn: listingNotInEN},
	{cat: CatListing, seq: "warning status", notIn: listingNotInEN},
	{cat: CatListing, seq: "restricted trading", notIn: listingNotInEN},
	{cat: CatAudit, seq: "qualified opinion"},
	{cat: CatAudit, seq: "disclaimer of opinion"},
	{cat: CatAudit, seq: "adverse opinion"},
	{cat: CatAudit, seq: "emphasis of matter"},
	{cat: CatAudit, seq: "going concern"},
	{cat: CatAudit, seq: "auditor*", then: []string{"refus*", "doubt*", "resign*", "quit*", "withdr*"}, gap: 4},
	{cat: CatAudit, seq: "fail*", then: []string{"to file", "to submit", "to publish"}, gap: 0, need: []string{"financial statements", "accounts", "report", "results"}},
	{cat: CatDebt, seq: "bond default", subject: "before"},
	{cat: CatDebt, seq: "defaults on", subject: "before"},
	{cat: CatDebt, seq: "defaulted on", subject: "before"},
	{cat: CatDebt, seq: "missed", then: []string{"bond payment", "interest payment", "coupon"}, gap: 3, subject: "before"},
	{cat: CatDebt, seq: "late", then: []string{"bond payment", "interest payment"}, gap: 2, subject: "before"},
	{cat: CatDebt, seq: "insolven*", subject: "before"},
	{cat: CatDebt, seq: "files for bankruptcy", subject: "before"},
	{cat: CatDebt, seq: "filed for bankruptcy", subject: "before"},
	{cat: CatDebt, seq: "declared bankrupt", subject: "before"},
	{cat: CatDebt, seq: "goes bankrupt", subject: "before"},
	{cat: CatDebt, seq: "went bankrupt", subject: "before"},
	{cat: CatDebt, seq: "bankruptcy", subject: "after", notIn: []string{"rejects", "rejected", "dismissed", "dismisses"}},
	{cat: CatLeadership, seq: "resign*"},
	{cat: CatLeadership, seq: "steps down"},
	{cat: CatLeadership, seq: "stepped down"},
	{cat: CatLeadership, seq: "step down"},
	{cat: CatLeadership, seq: "ousted"},
	{cat: CatLeadership, seq: "appoint*", then: []string{"chairman", "chairwoman", "chair", "ceo", "chief executive", "general director"}, gap: 6},
	{cat: CatLeadership, seq: "names", then: []string{"chairman", "chairwoman", "ceo", "chief executive", "general director"}, gap: 5},
	{cat: CatLeadership, seq: "new", then: []string{"chairman", "chairwoman", "ceo", "chief executive", "general director"}, gap: 1},
	{cat: CatCapital, seq: "tender offer"},
	{cat: CatCapital, seq: "divest*"},
	{cat: CatCapital, seq: "merger"},
	{cat: CatCapital, seq: "to merge"},
	{cat: CatCapital, seq: "acquisition"},
	{cat: CatCapital, seq: "acquire*"},
	{cat: CatCapital, seq: "takeover"},
	{cat: CatCapital, seq: "private placement"},
	{cat: CatCapital, seq: "rights issue"},
	{cat: CatCapital, seq: "share issuance"},
	{cat: CatCapital, seq: "bond issuance"},
	{cat: CatCapital, seq: "issue*", then: []string{"shares", "bonds"}, gap: 5},
	{cat: CatCapital, seq: "stake", then: []string{"sale"}, gap: 1},
	{cat: CatCapital, seq: "sell*", then: []string{"stake"}, gap: 5},
	{cat: CatCapital, seq: "buy*", then: []string{"stake"}, gap: 5},
	{cat: CatCapital, seq: "capital increase"},
	{cat: CatResults, seq: "net profit"},
	{cat: CatResults, seq: "net loss"},
	{cat: CatResults, seq: "pre tax profit"},
	{cat: CatResults, seq: "pretax profit"},
	{cat: CatResults, seq: "quarterly profit"},
	{cat: CatResults, seq: "quarterly loss"},
	{cat: CatResults, seq: "profit", then: []string{"rise*", "rose", "fall*", "fell", "jump*", "drop*", "surge*", "soar*", "plunge*", "double*", "slump*"}, gap: 2},
	{cat: CatResults, seq: "posts", then: []string{"profit", "loss"}, gap: 4},
	{cat: CatResults, seq: "reports", then: []string{"profit", "loss"}, gap: 4},
}

// Words that, shortly before a trigger, mean it did not happen or is only
// supposed. Results are exempt: "không hoàn thành kế hoạch" is still a result.
var negatorsVI = map[string]bool{
	"không": true, "chưa": true, "chẳng": true, "khỏi": true, "thoát": true, "rời": true,
	"gỡ": true, "tránh": true, "giả": true, "ngừa": true, "chống": true,
}
var negatorsEN = map[string]bool{
	"not": true, "no": true, "never": true, "denies": true, "denied": true, "deny": true,
	"avoid": true, "avoids": true, "avoided": true, "may": true, "might": true, "could": true, "without": true,
	"won": true, "isn": true, "wasn": true, "didn": true, "doesn": true,
}

// Denials and suppositions cancel a trigger anywhere later in the sentence:
// "Masan phủ nhận tin Chủ tịch từ nhiệm".
var denialsVI = [][]string{{"phủ", "nhận"}, {"bác", "bỏ"}, {"bác", "tin"}, {"bác", "yêu", "cầu"}, {"bác", "đơn"},
	{"tin", "đồn"}, {"nếu"}, {"giả", "sử"}}
var denialsEN = [][]string{{"denies"}, {"denied"}, {"deny"}, {"rumor"}, {"rumors"}, {"rumour"}, {"rumours"}, {"if"}, {"whether"}}

// orgCues open the name of an organisation ("Công ty ABC", "Tập đoàn XYZ").
var orgCues = [][]string{
	{"công", "ty"}, {"ctcp"}, {"tập", "đoàn"}, {"ngân", "hàng"}, {"doanh", "nghiệp"},
}

func init() {
	for _, table := range [][][]string{orgCues, denialsVI, planWordsVI, gainWordsVI, lossWordsVI, explainWords} {
		for _, oc := range table {
			for i, w := range oc {
				oc[i] = normVN(w)
			}
		}
	}
	for _, m := range []map[string]bool{negatorsVI} {
		for k := range m {
			m[normVN(k)] = true
		}
	}
}

const (
	negationWindow = 3
	subjectWindow  = 6
	maxSentenceCos = 2
)

// Material is the label on one article.
type Material struct {
	Category string
	Phrase   string   // the words that matched, as written
	Tickers  []string // the linked companies the event is about, sorted
	// Direction is set for results only: "gain" or "loss" from the
	// sentence's direction words (tăng, vượt, kỷ lục … / giảm, lỗ, sụt …),
	// "" when it has both or neither. The phrase alone never decides it:
	// "lãi ròng … giảm" is a decline.
	Direction string
}

// ClassifierVersion changes whenever Classify's rules change. Store it next to
// saved labels to know when they need to be recomputed.
const ClassifierVersion = 2

type compiledTrigger struct {
	trigger
	seq   []string
	then  [][]string
	need  [][]string
	notIn [][]string
}

var listingNotInEN = []string{"bond", "bonds", "warrant", "warrants", "fund", "etf", "transfer", "move to", "moves to", "switch", "hose listing"}

var compiledVI, compiledEN = compileTriggers(triggersVI), compileTriggers(triggersEN)

func compileTriggers(ts []trigger) []compiledTrigger {
	out := make([]compiledTrigger, len(ts))
	for i, tr := range ts {
		c := compiledTrigger{trigger: tr, seq: strings.Fields(normVN(tr.seq))}
		for _, th := range tr.then {
			c.then = append(c.then, strings.Fields(normVN(th)))
		}
		for _, w := range tr.need {
			c.need = append(c.need, strings.Fields(normVN(w)))
		}
		for _, w := range tr.notIn {
			c.notIn = append(c.notIn, strings.Fields(normVN(w)))
		}
		out[i] = c
	}
	return out
}

func wordMatch(pattern, word string) bool {
	if strings.HasSuffix(pattern, "*") {
		return strings.HasPrefix(word, strings.TrimSuffix(pattern, "*"))
	}
	return pattern == word
}

func seqAt(toks []newsToken, at int, seq []string) bool {
	if at < 0 || at+len(seq) > len(toks) {
		return false
	}
	for j, p := range seq {
		if !wordMatch(p, toks[at+j].low) {
			return false
		}
	}
	return true
}

// matchAt returns the index after the last matched word, or -1.
func (c compiledTrigger) matchAt(toks []newsToken, at int) int {
	if !seqAt(toks, at, c.seq) {
		return -1
	}
	end := at + len(c.seq)
	if end < len(toks) {
		for _, w := range c.notNext {
			if toks[end].low == w {
				return -1
			}
		}
	}
	if len(c.then) == 0 {
		return end
	}
	for g := 0; g <= c.gap; g++ {
		for _, th := range c.then {
			if seqAt(toks, end+g, th) {
				return end + g + len(th)
			}
		}
	}
	return -1
}

func joinRaw(toks []newsToken, from, to int) string {
	parts := make([]string, 0, to-from)
	for _, t := range toks[from:to] {
		parts = append(parts, t.raw)
	}
	return strings.Join(parts, " ")
}

// negated reports whether a negator stands within a few words before at, in
// the same clause.
func negated(toks []newsToken, at int, english bool) bool {
	neg := negatorsVI
	if english {
		neg = negatorsEN
	}
	denials := denialsVI
	if english {
		denials = denialsEN
	}
	for i := 0; i < at; i++ {
		for _, d := range denials {
			if i+len(d) <= at && seqAt(toks, i, d) {
				return true
			}
		}
	}
	for i := at - 1; i >= 0 && i >= at-negationWindow; i-- {
		// toks[i+1].sep is what stands between word i and the next one.
		if strings.ContainsAny(toks[i+1].sep, ",;:()") {
			return false
		}
		if neg[toks[i].low] {
			return true
		}
	}
	return false
}

// foreignSubject reports whether the words on one side of the trigger name an
// organisation that is none of the linked companies.
func (t *Tagger) foreignSubject(kind SourceKind, toks []newsToken, from, to int, linked map[string]bool) bool {
	if from < 0 {
		from = 0
	}
	if to > len(toks) {
		to = len(toks)
	}
	cue := false
	for i := from; i < to && !cue; i++ {
		for _, oc := range orgCues {
			if i+len(oc) >= to { // the cue needs a following name inside the window
				continue
			}
			ok := true
			for j, w := range oc {
				if toks[i+j].low != w {
					ok = false
					break
				}
			}
			// "công ty con", "ngân hàng này" are not names: a name is capitalised.
			if ok && toks[i+len(oc)].capitalised() {
				cue = true
				break
			}
		}
	}
	if !cue {
		return false
	}
	for _, tk := range t.mentions(kind, joinSpan(toks, from, to), false) {
		if linked[tk] {
			return false
		}
	}
	return true
}

func joinSpan(toks []newsToken, from, to int) string {
	var b strings.Builder
	for i := from; i < to; i++ {
		if i > from {
			b.WriteString(toks[i].sep)
		}
		b.WriteString(toks[i].raw)
	}
	return b.String()
}

// Classify labels an article already linked to tickers, or returns nil.
func (t *Tagger) Classify(source, title, summary string, tickers []string) *Material {
	kind := KindOf(source)
	if kind == SourceUnknown || len(tickers) == 0 {
		return nil
	}
	linked := map[string]bool{}
	for _, tk := range tickers {
		linked[tk] = true
	}
	english := !viText(kind)
	triggers := compiledVI
	if english {
		triggers = compiledEN
	}

	type hit struct {
		phrase    string
		tickers   map[string]bool
		direction string
	}
	hits := map[string]*hit{}

	sentences := []string{plainNewsText(title)}
	sentences = append(sentences, splitSentences(leadBlock(summary))...)
	for si, sentence := range sentences {
		named := t.mentions(kind, sentence, si == 0)
		if len(named) == 0 || len(named) > maxSentenceCos {
			continue
		}
		var about []string
		for _, tk := range named {
			if linked[tk] {
				about = append(about, tk)
			}
		}
		if len(about) == 0 {
			continue
		}
		toks, spans := t.locate(kind, sentence, si == 0, false)
		for _, tr := range triggers {
			for at := range toks {
				end := tr.matchAt(toks, at)
				if end < 0 {
					continue
				}
				if tr.cat == CatResults {
					clause := clauseOf(toks, at, end)
					if tokensHavePlan(clause, english) {
						continue
					}
					// The profit-variance explanation, filed whenever profit
					// moves more than 10%, is routine: a results label only
					// when the headline itself says which way profit went.
					if anySeqIn(clause, 0, len(clause), explainWords) && resultDirection(clause, english) == "" {
						continue
					}
					// "… báo lỗ, nguy cơ phá sản vì khoản nợ với Sabeco": the
					// linked company is only the counterparty.
					if !subjectNamed(toks, spans, linked) {
						continue
					}
				}
				if tr.cat != CatResults && negated(toks, at, english) {
					continue
				}
				if !tr.sentenceOK(toks, linked) || (tr.noQty && quantityAt(toks, end)) {
					continue
				}
				if tr.subject != "" && !subjectNext(toks, spans, linked, at, end, tr.subject, english) {
					continue
				}
				if !english && tr.cat != CatResults && tr.cat != CatCapital {
					if t.foreignSubject(kind, toks, at-subjectWindow, at, linked) ||
						t.foreignSubject(kind, toks, end, end+subjectWindow, linked) {
						continue
					}
				}
				h := hits[tr.cat]
				if h == nil {
					h = &hit{phrase: joinRaw(toks, at, end), tickers: map[string]bool{}}
					if tr.cat == CatResults {
						h.direction = resultDirection(clauseOf(toks, at, end), english)
					}
					hits[tr.cat] = h
				}
				for _, tk := range about {
					h.tickers[tk] = true
				}
				break
			}
		}
	}
	for _, cat := range categoryOrder {
		h := hits[cat]
		if h == nil {
			continue
		}
		m := &Material{Category: cat, Phrase: h.phrase, Direction: h.direction}
		for tk := range h.tickers {
			m.Tickers = append(m.Tickers, tk)
		}
		sort.Strings(m.Tickers)
		return m
	}
	return nil
}

// sentenceOK applies a trigger's need and notIn lists, and the listing rules'
// bond-code check, to the whole sentence.
func (c compiledTrigger) sentenceOK(toks []newsToken, linked map[string]bool) bool {
	if anySeqIn(toks, 0, len(toks), c.notIn) {
		return false
	}
	if c.cat == CatListing {
		for _, tok := range toks {
			if bondCodeRe.MatchString(tok.raw) {
				return false // a bond or warrant code such as KBC12006, HDB124006, CHPG2301
			}
		}
	}
	if len(c.need) == 0 {
		return true
	}
	if anySeqIn(toks, 0, len(toks), c.need) {
		return true
	}
	if c.cat == CatListing {
		for _, tok := range toks {
			if linked[tok.raw] {
				return true // "HBC bị đình chỉ giao dịch": the symbol says it is the shares
			}
		}
	}
	return false
}

// quantityAt reports whether the words from i on start with a number
// (optionally after "hơn", "gần", "trên", "khoảng").
func quantityAt(toks []newsToken, i int) bool {
	for j := i; j < len(toks) && j <= i+1; j++ {
		switch toks[j].low {
		case "hơn", "gần", "trên", "khoảng", "toàn", "bộ":
			continue
		}
		r := []rune(toks[j].raw)
		return len(r) > 0 && r[0] >= '0' && r[0] <= '9'
	}
	return false
}

// subjectNext reports whether a linked company stands right before the
// trigger (mode "before"), right after it ("after") or either, with only
// filler words in between.
func subjectNext(toks []newsToken, spans []span, linked map[string]bool, at, end int, mode string, english bool) bool {
	fillers := subjectFillersVI
	if english {
		fillers = subjectFillersEN
	}
	onlyFillers := func(from, to int) bool {
		if to-from > 4 {
			return false
		}
		for i := from; i < to; i++ {
			if !fillers[toks[i].low] {
				return false
			}
		}
		// no clause break between the company and the trigger
		for i := from; i <= to && i < len(toks); i++ {
			if i > 0 && strings.ContainsAny(toks[i].sep, ",;:") {
				return false
			}
		}
		return true
	}
	for _, sp := range spans {
		if !linked[sp.ticker] {
			continue
		}
		if (mode == "before" || mode == "either") && sp.to <= at && onlyFillers(sp.to, at) && !possessed(toks, spans, sp, ownerWords) {
			return true
		}
		if (mode == "after" || mode == "either") && sp.from >= end && onlyFillers(end, sp.from) {
			return true
		}
	}
	return false
}

// tokensHavePlan reports whether the sentence is about a plan, a target or an
// estimate. "vượt kế hoạch" and "hoàn thành kế hoạch" are results measured
// against the plan, so "kế hoạch" right after "vượt" or "thành" does not count.
func tokensHavePlan(toks []newsToken, english bool) bool {
	table := planWordsVI
	if english {
		table = planWordsEN
	}
	for i := range toks {
		for _, seq := range table {
			if !seqAt(toks, i, seq) {
				continue
			}
			if !english && seq[0] == normVN("kế") && i > 0 && (toks[i-1].low == "vượt" || toks[i-1].low == "thành") {
				continue
			}
			return true
		}
	}
	return false
}

// resultDirection reads gain or loss from the sentence's direction words.
func resultDirection(toks []newsToken, english bool) string {
	gainT, lossT := gainWordsVI, lossWordsVI
	if english {
		gainT, lossT = gainWordsEN, lossWordsEN
	}
	gain, loss := false, false
	for i := range toks {
		for _, seq := range gainT {
			if seqAt(toks, i, seq) {
				gain = true
			}
		}
		for _, seq := range lossT {
			if !seqAt(toks, i, seq) {
				continue
			}
			if !english && toks[i].low == "lỗ" && ((i > 0 && lossUndo[toks[i-1].low]) || (i > 1 && lossUndo[toks[i-2].low])) {
				continue // "thoát lỗ", "xóa lỗ lũy kế", "bù đắp hết khoản lỗ"
			}
			loss = true
		}
	}
	switch {
	case gain && !loss:
		return "gain"
	case loss && !gain:
		return "loss"
	}
	return ""
}

// possessed reports whether the company in sp is named as the owner or the
// counterparty of something else: "khoản nợ … của PV Drilling (PVD) nộp đơn
// xin phá sản" is about another company. Adjacent mentions of the same
// company ("PV Drilling (PVD)") are read as one.
func possessed(toks []newsToken, spans []span, sp span, words map[string]bool) bool {
	start := sp.from
	for changed := true; changed; {
		changed = false
		for _, o := range spans {
			if o.ticker == sp.ticker && o.to <= start && start-o.to <= 0 && o.from < start {
				start, changed = o.from, true
			}
		}
	}
	if start == 0 {
		return false
	}
	return words[toks[start-1].low]
}

var (
	// ownerWords: the company owns or is owed something ("khoản nợ của X").
	ownerWords = map[string]bool{"của": true, "với": true, "cho": true, "từ": true, "về": true, "of": true, "with": true, "to": true, "from": true}
	// counterpartyWords: the company is only on the other side ("nợ … với Sabeco").
	// "của" is not one: "lợi nhuận của VietinBank" is VietinBank's profit.
	counterpartyWords = map[string]bool{"với": true, "cho": true, "từ": true, "with": true, "to": true, "from": true}
	explainWords      = [][]string{{"giải", "trình"}, {"explains"}, {"explanation"}}
)

// subjectNamed reports whether some linked company in the sentence is named
// as more than a counterparty.
func subjectNamed(toks []newsToken, spans []span, linked map[string]bool) bool {
	for _, sp := range spans {
		if linked[sp.ticker] && !possessed(toks, spans, sp, counterpartyWords) {
			return true
		}
	}
	return false
}

// clauseOf returns the clause around tokens [at, end): the words between the
// nearest commas, semicolons or colons. Direction and plan words are read
// there, so "nợ xấu tăng đột biến, lợi nhuận 6 tháng chưa nổi 80 tỷ" is not
// a profit gain.
func clauseOf(toks []newsToken, at, end int) []newsToken {
	from := at
	for from > 0 && !strings.ContainsAny(toks[from].sep, ",;:") {
		from--
	}
	// "đặt mục tiêu lãi ròng 823 tỷ đồng, giảm 29% so với lợi nhuận năm
	// trước": a clause that opens with a direction word continues the one
	// before it.
	if from > 0 && directionOpeners[toks[from].low] {
		from--
		for from > 0 && !strings.ContainsAny(toks[from].sep, ",;:") {
			from--
		}
	}
	to := end
	for to < len(toks) && !strings.ContainsAny(toks[to].sep, ",;:") {
		to++
	}
	// "báo lãi quý 1 đạt 119 tỷ đồng, giảm 40%": a clause that opens with a
	// direction word belongs to the figure before it.
	if to < len(toks) && directionOpeners[toks[to].low] {
		to++
		for to < len(toks) && !strings.ContainsAny(toks[to].sep, ",;:") {
			to++
		}
	}
	return toks[from:to]
}

// listingAbout reports whether a sentence with a listing trigger can be about
// the company's shares: no bond, warrant or fund wording, no bond code, no
// move to another exchange, no additional or first listing.
func listingAbout(toks []newsToken) bool {
	if anySeqIn(toks, 0, len(toks), compiledListingNotIn) {
		return false
	}
	for _, tok := range toks {
		if bondCodeRe.MatchString(tok.raw) {
			return false
		}
	}
	return true
}

var directionOpeners = map[string]bool{"tăng": true, "giảm": true, "vượt": true, "sụt": true, "tụt": true, "gấp": true,
	"lao": true, "đi": true, "up": true, "down": true}

var compiledListingNotIn = func() [][]string {
	var out [][]string
	for _, w := range append(append([]string{}, listingNotIn...), listingNotInEN...) {
		out = append(out, strings.Fields(normVN(w)))
	}
	return out
}()
