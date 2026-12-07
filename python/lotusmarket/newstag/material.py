"""Material-event labels.

A label says what an article reports about a company (a prosecution, a
trading suspension, a resignation, quarterly results). It is not a forecast of
the price.

Rules, in order of importance:

- the article must already be linked to the ticker, and the trigger phrase
  must sit in the same headline or sentence as that company;
- a sentence naming more than two companies is a round-up and labels none;
- a negated or hypothetical trigger ("không bị xử phạt", "nếu bị hủy niêm
  yết", "thoát diện cảnh báo") labels nothing;
- when the words next to the trigger name some other organisation ("khởi tố
  cựu giám đốc Công ty ABC"), the event belongs to that organisation;
- a phrase with an everyday sense is listed only in its market form
  ("đình chỉ giao dịch", never "đình chỉ" alone).

The matched words are kept with the label so a reader can see why.
"""

from __future__ import annotations

import re
from dataclasses import dataclass, field
from typing import TYPE_CHECKING, Dict, FrozenSet, List, Mapping, Optional, Sequence, Set, Tuple

from ._text import NewsToken, contains_any, lead_block, norm_vn, plain_news_text, split_sentences
from .tagger import SourceKind, Span, kind_of, vi_text

if TYPE_CHECKING:  # pragma: no cover
    from .tagger import Tagger

CAT_LEGAL = "legal"
CAT_LISTING = "listing"
CAT_AUDIT = "audit"
CAT_DEBT = "debt"
CAT_LEADERSHIP = "leadership"
CAT_CAPITAL = "capital"
CAT_RESULTS = "results"

#: Priority when one article matches several categories.
CATEGORY_ORDER: Tuple[str, ...] = (
    CAT_LEGAL, CAT_LISTING, CAT_AUDIT, CAT_DEBT, CAT_LEADERSHIP, CAT_CAPITAL, CAT_RESULTS,
)

#: Plain Vietnamese label for each category.
CATEGORY_LABEL_VI: Mapping[str, str] = {
    CAT_LEGAL: "Pháp lý",
    CAT_LISTING: "Tình trạng niêm yết",
    CAT_AUDIT: "Kiểm toán",
    CAT_DEBT: "Nợ",
    CAT_LEADERSHIP: "Lãnh đạo",
    CAT_CAPITAL: "Vốn và sở hữu",
    CAT_RESULTS: "Kết quả kinh doanh",
}

#: The categories alert_for can return.
ALERT_CATEGORIES: FrozenSet[str] = frozenset((CAT_LEGAL, CAT_LISTING, CAT_AUDIT, CAT_DEBT))

#: Changes whenever classify's rules change. Store it next to saved labels to
#: know when they need to be recomputed.
CLASSIFIER_VERSION = 2


@dataclass
class Material:
    """The label on one article."""

    category: str
    #: The words that matched, as written.
    phrase: str
    #: The linked companies the event is about, sorted.
    tickers: List[str] = field(default_factory=list)
    #: Set for results only: "gain" or "loss" from the sentence's direction
    #: words (tăng, vượt, kỷ lục … / giảm, lỗ, sụt …), "" when it has both or
    #: neither. The phrase alone never decides it: "lãi ròng … giảm" is a decline.
    direction: str = ""

    @property
    def label_vi(self) -> str:
        return CATEGORY_LABEL_VI.get(self.category, "")


@dataclass(frozen=True)
class _T:
    """One trigger phrase.

    ``seq`` must appear as consecutive words (a trailing "*" matches any
    ending). When ``then`` is set, one of its phrases must also start within
    ``gap`` words after seq. ``not_next`` lists words that, directly after seq,
    give the phrase another sense ("bị bắt buộc", "sáp nhập tỉnh").
    """

    cat: str
    seq: str
    then: Tuple[str, ...] = ()
    gap: int = 0
    not_next: Tuple[str, ...] = ()
    #: The sentence must also contain one of these phrases (or the linked
    #: company's symbol, for the listing rules).
    need: Tuple[str, ...] = ()
    #: The sentence must contain none of these phrases.
    not_in: Tuple[str, ...] = ()
    #: Where the linked company must stand, with only filler words between it
    #: and the trigger: "before" ("Novaland chậm trả lãi"), "after" ("mở thủ
    #: tục phá sản đối với Coteccons"), "either", or "".
    subject: str = ""
    #: The trigger must not be followed by a quantity ("hủy niêm yết
    #: 91.099.828 cổ phiếu" cancels treasury shares, it is not a delisting).
    no_qty: bool = False


# Listing rules apply to the company's own shares.
_LISTING_NOT_IN = (
    "trái phiếu", "chứng quyền", "cw", "chứng chỉ quỹ", "ccq", "quỹ etf",
    "niêm yết bổ sung", "đăng ký giao dịch bổ sung", "chuyển sàn", "chuyển niêm yết", "chuyển sang niêm yết",
    "sang hose", "sang hsx", "lên hose", "lên hsx", "niêm yết trên hose", "niêm yết lần đầu", "chào sàn", "tự nguyện",
    "cổ phiếu quỹ", "ngân hàng điện tử", "ứng dụng", "thẻ", "chi nhánh", "phòng giao dịch",
)
_LISTING_NOT_NEXT = ("trực", "online", "tại", "trên", "với", "thẻ", "qua", "ngoại", "điện", "ứng")
_LISTING_NEED = ("cổ phiếu", "mã", "chứng khoán", "hose", "hsx", "hnx", "upcom", "sàn", "sở giao dịch")
# The reports whose absence is an audit event. A late annual report or
# governance report is not.
_AUDIT_REPORTS = ("báo cáo tài chính", "bctc", "báo cáo kiểm toán", "báo cáo soát xét", "báo cáo tài chính kiểm toán")
_DEBT_EXTEND = ("trái phiếu", "lô trái phiếu", "nợ", "khoản nợ", "thanh toán")
_LISTING_NOT_IN_EN = (
    "bond", "bonds", "warrant", "warrants", "fund", "etf", "transfer", "move to", "moves to", "switch", "hose listing",
)

_TRIGGERS_VI: Tuple[_T, ...] = (
    # legal / enforcement
    _T(CAT_LEGAL, "khởi tố"),
    _T(CAT_LEGAL, "truy tố"),
    _T(CAT_LEGAL, "bắt tạm giam"),
    _T(CAT_LEGAL, "tạm giam"),
    _T(CAT_LEGAL, "bị bắt", not_next=("buộc", "chước", "kịp", "gặp", "nạt")),
    _T(CAT_LEGAL, "cấm xuất cảnh"),
    _T(CAT_LEGAL, "thanh tra"),
    _T(CAT_LEGAL, "xử phạt"),
    _T(CAT_LEGAL, "bị phạt"),
    _T(CAT_LEGAL, "truy thu thuế"),
    _T(CAT_LEGAL, "truy thu"),
    _T(CAT_LEGAL, "cưỡng chế thuế"),
    _T(CAT_LEGAL, "thao túng cổ phiếu"),
    _T(CAT_LEGAL, "thao túng giá"),
    # listing status: the company's own SHARES only (bond and warrant
    # delistings, moves to HOSE and treasury-share cancellations are not
    # listing events).
    _T(CAT_LISTING, "diện cảnh báo", not_in=_LISTING_NOT_IN),
    _T(CAT_LISTING, "diện kiểm soát", not_in=_LISTING_NOT_IN),
    _T(CAT_LISTING, "diện hạn chế giao dịch", not_in=_LISTING_NOT_IN),
    _T(CAT_LISTING, "ra khỏi diện", then=("cảnh báo", "kiểm soát", "hạn chế"), gap=1, not_in=_LISTING_NOT_IN),
    _T(CAT_LISTING, "thoát diện", then=("cảnh báo", "kiểm soát", "hạn chế"), gap=1, not_in=_LISTING_NOT_IN),
    _T(CAT_LISTING, "hạn chế giao dịch", not_next=_LISTING_NOT_NEXT, need=_LISTING_NEED, not_in=_LISTING_NOT_IN),
    _T(CAT_LISTING, "đình chỉ giao dịch", not_next=_LISTING_NOT_NEXT, need=_LISTING_NEED, not_in=_LISTING_NOT_IN),
    _T(CAT_LISTING, "tạm ngừng giao dịch", not_next=_LISTING_NOT_NEXT, need=_LISTING_NEED, not_in=_LISTING_NOT_IN),
    _T(CAT_LISTING, "hủy niêm yết bắt buộc", not_in=_LISTING_NOT_IN),
    _T(CAT_LISTING, "hủy bỏ niêm yết bắt buộc", not_in=_LISTING_NOT_IN),
    _T(CAT_LISTING, "hủy đăng ký giao dịch bắt buộc", not_in=_LISTING_NOT_IN),
    _T(CAT_LISTING, "hủy niêm yết", no_qty=True, not_in=_LISTING_NOT_IN),
    _T(CAT_LISTING, "hủy bỏ niêm yết", no_qty=True, not_in=_LISTING_NOT_IN),
    # audit: an auditor's opinion or a missing report. The profit-variance
    # explanation ("giải trình chênh lệch lợi nhuận", filed whenever profit
    # moves more than 10%) is routine and is NOT an audit event.
    _T(CAT_AUDIT, "ý kiến ngoại trừ"),
    _T(CAT_AUDIT, "ý kiến kiểm toán", then=("ngoại trừ", "loại trừ", "trái ngược"), gap=2),
    _T(CAT_AUDIT, "kiểm toán ngoại trừ"),
    _T(CAT_AUDIT, "kết luận ngoại trừ"),
    _T(CAT_AUDIT, "soát xét", then=("ngoại trừ", "loại trừ"), gap=4),
    _T(CAT_AUDIT, "ý kiến trái ngược"),
    _T(CAT_AUDIT, "từ chối đưa ra ý kiến"),
    _T(CAT_AUDIT, "không đưa ra ý kiến", need=("kiểm toán", "soát xét", "bctc", "báo cáo tài chính")),
    _T(CAT_AUDIT, "từ chối kiểm toán"),
    _T(CAT_AUDIT, "nhấn mạnh", need=("kiểm toán", "soát xét")),
    _T(CAT_AUDIT, "khả năng hoạt động liên tục"),
    _T(CAT_AUDIT, "hoạt động liên tục", need=("kiểm toán", "soát xét", "nghi ngờ", "nghi vấn")),
    _T(CAT_AUDIT, "chậm nộp", then=_AUDIT_REPORTS, gap=2),
    _T(CAT_AUDIT, "chậm công bố", then=_AUDIT_REPORTS, gap=3),
    _T(CAT_AUDIT, "không nộp", then=_AUDIT_REPORTS, gap=2),
    _T(CAT_AUDIT, "chưa nộp", then=_AUDIT_REPORTS, gap=2),
    _T(CAT_AUDIT, "chưa công bố", then=_AUDIT_REPORTS, gap=3),
    _T(CAT_AUDIT, "hủy hợp đồng kiểm toán"),
    _T(CAT_AUDIT, "chấm dứt hợp đồng kiểm toán"),
    _T(CAT_AUDIT, "thay đổi hợp đồng kiểm toán"),
    _T(CAT_AUDIT, "kiểm toán viên rút"),
    _T(CAT_AUDIT, "công ty kiểm toán rút"),
    _T(CAT_AUDIT, "sau kiểm toán", then=("bốc hơi", "chuyển lỗ", "tăng lỗ", "thành lỗ"), gap=6, not_in=("giải trình",)),
    # debt: the company as the DEBTOR, named right before (or, for a
    # bankruptcy petition, right after) the trigger. A counterparty's
    # bankruptcy, a court refusing a petition, a successful extension or
    # repayment is not a debt label.
    _T(CAT_DEBT, "chậm trả", then=("trái phiếu", "gốc", "lãi", "nợ"), gap=3, subject="before"),
    _T(CAT_DEBT, "chậm thanh toán", then=("trái phiếu", "gốc", "lãi", "nợ"), gap=3, subject="before"),
    _T(CAT_DEBT, "mất khả năng thanh toán", subject="before"),
    _T(CAT_DEBT, "mất khả năng trả nợ", subject="before"),
    _T(CAT_DEBT, "vỡ nợ", subject="before"),
    _T(CAT_DEBT, "nộp đơn", then=("phá sản", "xin phá sản"), gap=1, subject="before"),
    _T(CAT_DEBT, "phá sản", not_next=("tư", "doanh"), subject="before"),
    _T(CAT_DEBT, "mở thủ tục phá sản", subject="either"),
    _T(CAT_DEBT, "xin gia hạn", then=_DEBT_EXTEND, gap=3, subject="before", not_in=("thành công",)),
    _T(CAT_DEBT, "đề nghị gia hạn", then=_DEBT_EXTEND, gap=3, subject="before", not_in=("thành công",)),
    _T(CAT_DEBT, "muốn gia hạn", then=_DEBT_EXTEND, gap=3, subject="before", not_in=("thành công",)),
    _T(CAT_DEBT, "kéo dài thời hạn", then=_DEBT_EXTEND, gap=3, subject="before", not_in=("thành công",)),
    _T(CAT_DEBT, "lùi thời hạn trả", subject="before"),
    # leadership change
    _T(CAT_LEADERSHIP, "từ nhiệm"),
    _T(CAT_LEADERSHIP, "miễn nhiệm"),
    _T(CAT_LEADERSHIP, "bãi nhiệm"),
    _T(CAT_LEADERSHIP, "từ chức"),
    _T(CAT_LEADERSHIP, "bổ nhiệm", then=("chủ tịch", "tổng giám đốc", "tổng giám", "ceo", "tgđ"), gap=5),
    # "bầu" alone is also a nickname ("bầu Đức"), so only the full forms.
    _T(CAT_LEADERSHIP, "bầu chủ tịch"),
    _T(CAT_LEADERSHIP, "bầu tân chủ tịch"),
    _T(CAT_LEADERSHIP, "bầu làm chủ tịch"),
    _T(CAT_LEADERSHIP, "được bầu", then=("chủ tịch",), gap=5),
    _T(CAT_LEADERSHIP, "bầu ông", then=("chủ tịch",), gap=7),
    _T(CAT_LEADERSHIP, "bầu bà", then=("chủ tịch",), gap=7),
    _T(CAT_LEADERSHIP, "tân chủ tịch"),
    _T(CAT_LEADERSHIP, "tân tổng giám đốc"),
    _T(CAT_LEADERSHIP, "chủ tịch mới"),
    _T(CAT_LEADERSHIP, "tổng giám đốc mới"),
    _T(CAT_LEADERSHIP, "thay tổng giám đốc"),
    _T(CAT_LEADERSHIP, "thay chủ tịch"),
    # capital and ownership
    _T(CAT_CAPITAL, "phát hành", then=("cổ phiếu", "trái phiếu", "riêng lẻ", "esop", "cp"), gap=5),
    _T(CAT_CAPITAL, "chào bán", then=("cổ phiếu", "trái phiếu", "riêng lẻ", "cổ phần", "cp"), gap=5),
    _T(CAT_CAPITAL, "chào mua công khai"),
    _T(CAT_CAPITAL, "thoái vốn"),
    _T(CAT_CAPITAL, "thoái hết vốn"),
    _T(CAT_CAPITAL, "thoái toàn bộ vốn"),
    _T(CAT_CAPITAL, "sáp nhập", not_next=("tỉnh", "xã", "phường", "huyện", "địa", "đơn")),
    _T(CAT_CAPITAL, "thâu tóm"),
    _T(CAT_CAPITAL, "tăng vốn điều lệ"),
    _T(CAT_CAPITAL, "tăng vốn"),
    _T(CAT_CAPITAL, "cổ đông lớn"),
    _T(CAT_CAPITAL, "mua cổ phiếu quỹ"),
    # results
    _T(CAT_RESULTS, "báo lãi", not_next=("suất",)),
    _T(CAT_RESULTS, "báo lỗ", not_next=("hổng",)),
    _T(CAT_RESULTS, "thoát lỗ"),
    _T(CAT_RESULTS, "có lãi trở lại"),
    _T(CAT_RESULTS, "xóa lỗ lũy kế"),
    _T(CAT_RESULTS, "lỗ lũy kế"),
    _T(CAT_RESULTS, "vượt kế hoạch"),
    _T(CAT_RESULTS, "hoàn thành kế hoạch"),
    _T(CAT_RESULTS, "kết quả kinh doanh quý"),
    _T(CAT_RESULTS, "lợi nhuận", then=("quý", "tháng", "năm", "sau thuế", "trước thuế", "tăng", "giảm", "gấp"), gap=3),
    _T(CAT_RESULTS, "lãi", then=("quý", "tháng", "ròng", "sau thuế", "trước thuế"), gap=3, not_next=("suất", "vay", "kép", "tiền")),
    _T(CAT_RESULTS, "lỗ", then=("quý", "tháng", "ròng", "sau thuế", "trước thuế"), gap=3, not_next=("hổng", "tai")),)

_TRIGGERS_EN: Tuple[_T, ...] = (
    _T(CAT_LEGAL, "prosecut*"),
    _T(CAT_LEGAL, "indict*"),
    _T(CAT_LEGAL, "arrest*"),
    _T(CAT_LEGAL, "detain*"),
    _T(CAT_LEGAL, "fined"),
    _T(CAT_LEGAL, "tax arrears"),
    _T(CAT_LEGAL, "back taxes"),
    _T(CAT_LEGAL, "under investigation"),
    _T(CAT_LEGAL, "stock manipulation"),
    _T(CAT_LEGAL, "travel ban"),
    _T(CAT_LISTING, "delist*", not_in=_LISTING_NOT_IN_EN),
    _T(CAT_LISTING, "trading suspension", not_in=_LISTING_NOT_IN_EN),
    _T(CAT_LISTING, "suspended from trading", not_in=_LISTING_NOT_IN_EN),
    _T(CAT_LISTING, "trading halt*", not_in=_LISTING_NOT_IN_EN),
    _T(CAT_LISTING, "under warning", not_in=_LISTING_NOT_IN_EN),
    _T(CAT_LISTING, "warning status", not_in=_LISTING_NOT_IN_EN),
    _T(CAT_LISTING, "restricted trading", not_in=_LISTING_NOT_IN_EN),
    _T(CAT_AUDIT, "qualified opinion"),
    _T(CAT_AUDIT, "disclaimer of opinion"),
    _T(CAT_AUDIT, "adverse opinion"),
    _T(CAT_AUDIT, "emphasis of matter"),
    _T(CAT_AUDIT, "going concern"),
    _T(CAT_AUDIT, "auditor*", then=("refus*", "doubt*", "resign*", "quit*", "withdr*"), gap=4),
    _T(CAT_AUDIT, "fail*", then=("to file", "to submit", "to publish"), gap=0, need=("financial statements", "accounts", "report", "results")),
    _T(CAT_DEBT, "bond default", subject="before"),
    _T(CAT_DEBT, "defaults on", subject="before"),
    _T(CAT_DEBT, "defaulted on", subject="before"),
    _T(CAT_DEBT, "missed", then=("bond payment", "interest payment", "coupon"), gap=3, subject="before"),
    _T(CAT_DEBT, "late", then=("bond payment", "interest payment"), gap=2, subject="before"),
    _T(CAT_DEBT, "insolven*", subject="before"),
    _T(CAT_DEBT, "files for bankruptcy", subject="before"),
    _T(CAT_DEBT, "filed for bankruptcy", subject="before"),
    _T(CAT_DEBT, "declared bankrupt", subject="before"),
    _T(CAT_DEBT, "goes bankrupt", subject="before"),
    _T(CAT_DEBT, "went bankrupt", subject="before"),
    _T(CAT_DEBT, "bankruptcy", subject="after", not_in=("rejects", "rejected", "dismissed", "dismisses")),
    _T(CAT_LEADERSHIP, "resign*"),
    _T(CAT_LEADERSHIP, "steps down"),
    _T(CAT_LEADERSHIP, "stepped down"),
    _T(CAT_LEADERSHIP, "step down"),
    _T(CAT_LEADERSHIP, "ousted"),
    _T(CAT_LEADERSHIP, "appoint*", then=("chairman", "chairwoman", "chair", "ceo", "chief executive", "general director"), gap=6),
    _T(CAT_LEADERSHIP, "names", then=("chairman", "chairwoman", "ceo", "chief executive", "general director"), gap=5),
    _T(CAT_LEADERSHIP, "new", then=("chairman", "chairwoman", "ceo", "chief executive", "general director"), gap=1),
    _T(CAT_CAPITAL, "tender offer"),
    _T(CAT_CAPITAL, "divest*"),
    _T(CAT_CAPITAL, "merger"),
    _T(CAT_CAPITAL, "to merge"),
    _T(CAT_CAPITAL, "acquisition"),
    _T(CAT_CAPITAL, "acquire*"),
    _T(CAT_CAPITAL, "takeover"),
    _T(CAT_CAPITAL, "private placement"),
    _T(CAT_CAPITAL, "rights issue"),
    _T(CAT_CAPITAL, "share issuance"),
    _T(CAT_CAPITAL, "bond issuance"),
    _T(CAT_CAPITAL, "issue*", then=("shares", "bonds"), gap=5),
    _T(CAT_CAPITAL, "stake", then=("sale",), gap=1),
    _T(CAT_CAPITAL, "sell*", then=("stake",), gap=5),
    _T(CAT_CAPITAL, "buy*", then=("stake",), gap=5),
    _T(CAT_CAPITAL, "capital increase"),
    _T(CAT_RESULTS, "net profit"),
    _T(CAT_RESULTS, "net loss"),
    _T(CAT_RESULTS, "pre tax profit"),
    _T(CAT_RESULTS, "pretax profit"),
    _T(CAT_RESULTS, "quarterly profit"),
    _T(CAT_RESULTS, "quarterly loss"),
    _T(CAT_RESULTS, "profit", then=("rise*", "rose", "fall*", "fell", "jump*", "drop*", "surge*", "soar*", "plunge*", "double*", "slump*"), gap=2),
    _T(CAT_RESULTS, "posts", then=("profit", "loss"), gap=4),
    _T(CAT_RESULTS, "reports", then=("profit", "loss"), gap=4),)


def _words(phrases: Sequence[str]) -> Tuple[Tuple[str, ...], ...]:
    return tuple(tuple(norm_vn(p).split()) for p in phrases)


def _norm_set(words: Sequence[str]) -> FrozenSet[str]:
    return frozenset(norm_vn(w) for w in words)


# Words that make a profit or loss figure a plan, a target or an estimate, not
# a result: no results label.
_PLAN_WORDS_VI = _words(("kế hoạch", "mục tiêu", "dự kiến", "ước", "dự báo", "kỳ vọng",
                         "chỉ tiêu", "tham vọng", "đặt", "dự phóng", "có thể"))
_PLAN_WORDS_EN = _words(("plan", "plans", "target", "targets", "forecast", "forecasts", "expects",
                         "expected", "estimate", "estimates", "estimated", "aims", "guidance", "projected", "projects"))
# Result direction words. Both or neither: no direction.
_GAIN_WORDS_VI = _words(("tăng", "vượt", "kỷ lục", "đột biến", "gấp", "thoát lỗ", "lãi trở lại",
                         "có lãi", "cao nhất", "bứt phá", "xóa lỗ"))
_LOSS_WORDS_VI = _words(("giảm", "lỗ", "sụt", "tụt", "lao dốc", "đi lùi", "bốc hơi", "thấp nhất", "âm"))
_GAIN_WORDS_EN = _words(("rise", "rises", "rose", "jump", "jumps", "jumped", "surge", "surges", "surged",
                         "soar", "soars", "soared", "record", "beats", "doubles", "doubled", "higher", "up", "grows", "grew"))
_LOSS_WORDS_EN = _words(("fall", "falls", "fell", "drop", "drops", "dropped", "slump", "slumps", "plunge",
                         "plunges", "plunged", "decline", "declines", "declined", "loss", "losses", "lower", "down"))
# "lỗ" after these words is a loss being wiped out: "xóa lỗ lũy kế", "bù đắp hết khoản lỗ".
_LOSS_UNDO = _norm_set(("thoát", "xóa", "hết", "bù", "đắp"))
_W_LO = norm_vn("lỗ")
_W_KE = norm_vn("kế")
_W_VUOT = norm_vn("vượt")
_W_THANH = norm_vn("thành")
# Words allowed between the company and a debt trigger.
_SUBJECT_FILLERS_VI = _norm_set((
    "bị", "đã", "sẽ", "có", "nguy", "cơ", "đứng", "trước", "tiếp", "tục", "lại", "vẫn", "chính", "thức",
    "đang", "phải", "bất", "ngờ", "cũng", "chưa", "liên", "đối", "với", "yêu", "cầu",
))
_SUBJECT_FILLERS_EN = frozenset((
    "has", "had", "is", "was", "to", "may", "will", "now", "formally", "officially", "again", "also",
    "been", "against", "for",
))
# A bond or warrant code such as KBC12006, HDB124006, CHPG2301.
_BOND_CODE_RE = re.compile(r"[A-Z]{3,5}[0-9]{3,}")

# Words that, shortly before a trigger, mean it did not happen or is only
# supposed. Results are exempt: "không hoàn thành kế hoạch" is still a result.
_NEGATORS_VI = _norm_set(("không", "chưa", "chẳng", "khỏi", "thoát", "rời", "gỡ", "tránh", "giả", "ngừa", "chống"))
_NEGATORS_EN = frozenset((
    "not", "no", "never", "denies", "denied", "deny", "avoid", "avoids", "avoided", "may", "might", "could",
    "without", "won", "isn", "wasn", "didn", "doesn",
))

# Denials and suppositions cancel a trigger anywhere later in the sentence:
# "Masan phủ nhận tin Chủ tịch từ nhiệm".
_DENIALS_VI = _words(("phủ nhận", "bác bỏ", "bác tin", "bác yêu cầu", "bác đơn", "tin đồn", "nếu", "giả sử"))
_DENIALS_EN = _words(("denies", "denied", "deny", "rumor", "rumors", "rumour", "rumours", "if", "whether"))

# Words that open the name of an organisation ("Công ty ABC", "Tập đoàn XYZ").
_ORG_CUES = _words(("công ty", "ctcp", "tập đoàn", "ngân hàng", "doanh nghiệp"))

# The company owns or is owed something ("khoản nợ của X").
_OWNER_WORDS = _norm_set(("của", "với", "cho", "từ", "về", "of", "with", "to", "from"))
# The company is only on the other side ("nợ … với Sabeco"). "của" is not one:
# "lợi nhuận của VietinBank" is VietinBank's profit.
_COUNTERPARTY_WORDS = _norm_set(("với", "cho", "từ", "with", "to", "from"))
_EXPLAIN_WORDS = _words(("giải trình", "explains", "explanation"))

_DIRECTION_OPENERS = _norm_set(("tăng", "giảm", "vượt", "sụt", "tụt", "gấp", "lao", "đi", "up", "down"))

_NEGATION_WINDOW = 3
_SUBJECT_WINDOW = 6
#: A sentence naming more companies than this is a round-up and labels none.
MAX_SENTENCE_COMPANIES = 2

_QTY_SKIP = _norm_set(("hơn", "gần", "trên", "khoảng", "toàn", "bộ"))


class _Compiled:
    """A trigger with its phrases split into normalised words."""

    __slots__ = ("cat", "seq", "then", "gap", "not_next", "need", "not_in", "subject", "no_qty")

    def __init__(self, t: _T) -> None:
        self.cat = t.cat
        self.seq = tuple(norm_vn(t.seq).split())
        self.then = _words(t.then)
        self.gap = t.gap
        self.not_next = tuple(t.not_next)
        self.need = _words(t.need)
        self.not_in = _words(t.not_in)
        self.subject = t.subject
        self.no_qty = t.no_qty

    def match_at(self, toks: Sequence[NewsToken], at: int) -> int:
        """Return the index after the last matched word, or -1."""
        if not seq_at(toks, at, self.seq):
            return -1
        end = at + len(self.seq)
        if end < len(toks) and toks[end].low in self.not_next:
            return -1
        if not self.then:
            return end
        for g in range(self.gap + 1):
            for th in self.then:
                if seq_at(toks, end + g, th):
                    return end + g + len(th)
        return -1

    def sentence_ok(self, toks: Sequence[NewsToken], linked: Set[str]) -> bool:
        """Apply the need and not_in lists, and the listing rules' bond-code check."""
        if any_seq_in(toks, 0, len(toks), self.not_in):
            return False
        if self.cat == CAT_LISTING and any(_BOND_CODE_RE.fullmatch(t.raw) for t in toks):
            return False
        if not self.need:
            return True
        if any_seq_in(toks, 0, len(toks), self.need):
            return True
        if self.cat == CAT_LISTING:
            # "HBC bị đình chỉ giao dịch": the symbol says it is the shares.
            return any(t.raw in linked for t in toks)
        return False


def _compile(ts: Sequence[_T]) -> Tuple[_Compiled, ...]:
    return tuple(_Compiled(t) for t in ts)


_COMPILED_VI = _compile(_TRIGGERS_VI)
_COMPILED_EN = _compile(_TRIGGERS_EN)
_COMPILED_LISTING_NOT_IN = _words(_LISTING_NOT_IN + _LISTING_NOT_IN_EN)


def _word_match(pattern: str, word: str) -> bool:
    if pattern.endswith("*"):
        return word.startswith(pattern[:-1])
    return pattern == word


def seq_at(toks: Sequence[NewsToken], at: int, seq: Sequence[str]) -> bool:
    if at < 0 or at + len(seq) > len(toks):
        return False
    return all(_word_match(p, toks[at + j].low) for j, p in enumerate(seq))


def any_seq_in(toks: Sequence[NewsToken], start: int, stop: int, table: Sequence[Sequence[str]]) -> bool:
    start = max(start, 0)
    stop = min(stop, len(toks))
    for i in range(start, stop):
        for seq in table:
            if i + len(seq) <= stop and seq_at(toks, i, seq):
                return True
    return False


def join_raw(toks: Sequence[NewsToken], start: int, stop: int) -> str:
    return " ".join(t.raw for t in toks[start:stop])


def _join_span(toks: Sequence[NewsToken], start: int, stop: int) -> str:
    parts = []
    for i in range(start, stop):
        if i > start:
            parts.append(toks[i].sep)
        parts.append(toks[i].raw)
    return "".join(parts)


def negated(toks: Sequence[NewsToken], at: int, english: bool) -> bool:
    """Whether a denial precedes the trigger, or a negator stands just before it in the same clause."""
    neg = _NEGATORS_EN if english else _NEGATORS_VI
    denials = _DENIALS_EN if english else _DENIALS_VI
    for i in range(at):
        for d in denials:
            if i + len(d) <= at and seq_at(toks, i, d):
                return True
    i = at - 1
    while i >= 0 and i >= at - _NEGATION_WINDOW:
        # toks[i+1].sep is what stands between word i and the next one.
        if contains_any(toks[i + 1].sep, ",;:()"):
            return False
        if toks[i].low in neg:
            return True
        i -= 1
    return False


def foreign_subject(
    tagger: "Tagger", kind: SourceKind, toks: Sequence[NewsToken], start: int, stop: int, linked: Set[str]
) -> bool:
    """Whether the words in [start, stop) name an organisation that is none of the linked companies."""
    start = max(start, 0)
    stop = min(stop, len(toks))
    cue = False
    for i in range(start, stop):
        for oc in _ORG_CUES:
            if i + len(oc) >= stop:  # the cue needs a following name inside the window
                continue
            # "công ty con", "ngân hàng này" are not names: a name is capitalised.
            if all(toks[i + j].low == w for j, w in enumerate(oc)) and toks[i + len(oc)].capitalised():
                cue = True
                break
        if cue:
            break
    if not cue:
        return False
    return not any(tk in linked for tk in tagger.mentions(kind, _join_span(toks, start, stop), False))


def quantity_at(toks: Sequence[NewsToken], i: int) -> bool:
    """Whether the words from i on start with a number (optionally after "hơn", "gần", ...)."""
    j = i
    while j < len(toks) and j <= i + 1:
        if toks[j].low in _QTY_SKIP:
            j += 1
            continue
        r = toks[j].raw
        return bool(r) and "0" <= r[0] <= "9"
    return False


def possessed(toks: Sequence[NewsToken], spans: Sequence[Span], sp: Span, words: FrozenSet[str]) -> bool:
    """Whether the company in sp is named as the owner or counterparty of something else.

    "khoản nợ … của PV Drilling (PVD) nộp đơn xin phá sản" is about another
    company. Adjacent mentions of the same company ("PV Drilling (PVD)") are
    read as one.
    """
    start = sp.start
    changed = True
    while changed:
        changed = False
        for o in spans:
            if o.ticker == sp.ticker and o.end <= start and start - o.end <= 0 and o.start < start:
                start, changed = o.start, True
    if start == 0:
        return False
    return toks[start - 1].low in words


def _subject_next(
    toks: Sequence[NewsToken], spans: Sequence[Span], linked: Set[str], at: int, end: int, mode: str, english: bool
) -> bool:
    """Whether a linked company stands right before ("before"), after ("after") or either side of the trigger."""
    fillers = _SUBJECT_FILLERS_EN if english else _SUBJECT_FILLERS_VI

    def only_fillers(a: int, b: int) -> bool:
        if b - a > 4:
            return False
        if any(toks[i].low not in fillers for i in range(a, b)):
            return False
        # no clause break between the company and the trigger
        for i in range(a, min(b + 1, len(toks))):
            if i > 0 and contains_any(toks[i].sep, ",;:"):
                return False
        return True

    for sp in spans:
        if sp.ticker not in linked:
            continue
        if (
            mode in ("before", "either")
            and sp.end <= at
            and only_fillers(sp.end, at)
            and not possessed(toks, spans, sp, _OWNER_WORDS)
        ):
            return True
        if mode in ("after", "either") and sp.start >= end and only_fillers(end, sp.start):
            return True
    return False


def _has_plan(toks: Sequence[NewsToken], english: bool) -> bool:
    """Whether the clause is about a plan, a target or an estimate.

    "vượt kế hoạch" and "hoàn thành kế hoạch" are results measured against the
    plan, so "kế hoạch" right after "vượt" or "thành" does not count.
    """
    table = _PLAN_WORDS_EN if english else _PLAN_WORDS_VI
    for i in range(len(toks)):
        for seq in table:
            if not seq_at(toks, i, seq):
                continue
            if not english and seq[0] == _W_KE and i > 0 and toks[i - 1].low in (_W_VUOT, _W_THANH):
                continue
            return True
    return False


def _result_direction(toks: Sequence[NewsToken], english: bool) -> str:
    """Read gain or loss from the clause's direction words."""
    gain_t, loss_t = (_GAIN_WORDS_EN, _LOSS_WORDS_EN) if english else (_GAIN_WORDS_VI, _LOSS_WORDS_VI)
    gain = loss = False
    for i in range(len(toks)):
        for seq in gain_t:
            if seq_at(toks, i, seq):
                gain = True
        for seq in loss_t:
            if not seq_at(toks, i, seq):
                continue
            if (
                not english
                and toks[i].low == _W_LO
                and ((i > 0 and toks[i - 1].low in _LOSS_UNDO) or (i > 1 and toks[i - 2].low in _LOSS_UNDO))
            ):
                continue  # "thoát lỗ", "xóa lỗ lũy kế", "bù đắp hết khoản lỗ"
            loss = True
    if gain and not loss:
        return "gain"
    if loss and not gain:
        return "loss"
    return ""


def _subject_named(toks: Sequence[NewsToken], spans: Sequence[Span], linked: Set[str]) -> bool:
    """Whether some linked company in the sentence is named as more than a counterparty."""
    return any(sp.ticker in linked and not possessed(toks, spans, sp, _COUNTERPARTY_WORDS) for sp in spans)


def _clause_of(toks: Sequence[NewsToken], at: int, end: int) -> Sequence[NewsToken]:
    """The clause around tokens [at, end): the words between the nearest commas, semicolons or colons.

    Direction and plan words are read there, so "nợ xấu tăng đột biến, lợi
    nhuận 6 tháng chưa nổi 80 tỷ" is not a profit gain.
    """
    start = at
    while start > 0 and not contains_any(toks[start].sep, ",;:"):
        start -= 1
    # "đặt mục tiêu lãi ròng 823 tỷ đồng, giảm 29% so với lợi nhuận năm
    # trước": a clause that opens with a direction word continues the one
    # before it.
    if start > 0 and toks[start].low in _DIRECTION_OPENERS:
        start -= 1
        while start > 0 and not contains_any(toks[start].sep, ",;:"):
            start -= 1
    stop = end
    while stop < len(toks) and not contains_any(toks[stop].sep, ",;:"):
        stop += 1
    # "báo lãi quý 1 đạt 119 tỷ đồng, giảm 40%": a clause that opens with a
    # direction word belongs to the figure before it.
    if stop < len(toks) and toks[stop].low in _DIRECTION_OPENERS:
        stop += 1
        while stop < len(toks) and not contains_any(toks[stop].sep, ",;:"):
            stop += 1
    return toks[start:stop]


def listing_about(toks: Sequence[NewsToken]) -> bool:
    """Whether a sentence with a listing trigger can be about the company's shares.

    No bond, warrant or fund wording, no bond code, no move to another
    exchange, no additional or first listing.
    """
    if any_seq_in(toks, 0, len(toks), _COMPILED_LISTING_NOT_IN):
        return False
    return not any(_BOND_CODE_RE.fullmatch(t.raw) for t in toks)


@dataclass
class _Hit:
    phrase: str
    tickers: Set[str] = field(default_factory=set)
    direction: str = ""


def classify(tagger: "Tagger", source: str, title: str, summary: str, tickers: Sequence[str]) -> Optional[Material]:
    """Label an article already linked to ``tickers``, or return None."""
    kind = kind_of(source)
    if kind == SourceKind.UNKNOWN or not tickers:
        return None
    linked = set(tickers)
    english = not vi_text(kind)
    triggers = _COMPILED_EN if english else _COMPILED_VI
    hits: Dict[str, _Hit] = {}

    sentences = [plain_news_text(title)] + split_sentences(lead_block(summary))
    for si, sentence in enumerate(sentences):
        named = tagger.mentions(kind, sentence, si == 0)
        if not named or len(named) > MAX_SENTENCE_COMPANIES:
            continue
        about = [tk for tk in named if tk in linked]
        if not about:
            continue
        toks, spans = tagger.locate(kind, sentence, si == 0, False)
        for tr in triggers:
            for at in range(len(toks)):
                end = tr.match_at(toks, at)
                if end < 0:
                    continue
                if tr.cat == CAT_RESULTS:
                    clause = _clause_of(toks, at, end)
                    if _has_plan(clause, english):
                        continue
                    # The profit-variance explanation, filed whenever profit
                    # moves more than 10%, is routine: a results label only
                    # when the headline itself says which way profit went.
                    if any_seq_in(clause, 0, len(clause), _EXPLAIN_WORDS) and _result_direction(clause, english) == "":
                        continue
                    # "… báo lỗ, nguy cơ phá sản vì khoản nợ với Sabeco": the
                    # linked company is only the counterparty.
                    if not _subject_named(toks, spans, linked):
                        continue
                if tr.cat != CAT_RESULTS and negated(toks, at, english):
                    continue
                if not tr.sentence_ok(toks, linked) or (tr.no_qty and quantity_at(toks, end)):
                    continue
                if tr.subject and not _subject_next(toks, spans, linked, at, end, tr.subject, english):
                    continue
                if not english and tr.cat not in (CAT_RESULTS, CAT_CAPITAL):
                    if foreign_subject(tagger, kind, toks, at - _SUBJECT_WINDOW, at, linked) or foreign_subject(
                        tagger, kind, toks, end, end + _SUBJECT_WINDOW, linked
                    ):
                        continue
                h = hits.get(tr.cat)
                if h is None:
                    h = _Hit(phrase=join_raw(toks, at, end))
                    if tr.cat == CAT_RESULTS:
                        h.direction = _result_direction(_clause_of(toks, at, end), english)
                    hits[tr.cat] = h
                h.tickers.update(about)
                break
    for cat in CATEGORY_ORDER:
        h = hits.get(cat)
        if h is not None:
            return Material(category=cat, phrase=h.phrase, tickers=sorted(h.tickers), direction=h.direction)
    return None
