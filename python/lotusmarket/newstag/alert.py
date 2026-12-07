"""Alert-level labels.

The page label (:func:`classify`) only has to say what an article is about. An
alert interrupts the reader, so it needs more: the trigger must be in the
HEADLINE, in one of the constructions listed below, with the linked company as
its target. Everyday words on their own (thanh tra, xử phạt, phá sản, vỡ nợ,
arrest, bankrupt) never alert: "Khách vay BIDV vỡ nợ" is about the borrower,
"Thanh tra thuế tại Hòa Phát không phát hiện sai phạm" is good news,
"Vinamilk kiến nghị xử phạt hàng giả" has Vinamilk asking.
"""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import TYPE_CHECKING, Dict, Optional, Sequence, Set, Tuple

from ._text import NewsToken, contains_any, norm_vn, plain_news_text
from .material import (
    ALERT_CATEGORIES,
    CAT_AUDIT,
    CAT_DEBT,
    CAT_LEGAL,
    CAT_LISTING,
    CATEGORY_ORDER,
    MAX_SENTENCE_COMPANIES,
    Material,
    _Compiled,
    _T,
    any_seq_in,
    foreign_subject,
    join_raw,
    listing_about,
    negated,
    possessed,
    quantity_at,
)
from .tagger import SourceKind, kind_of, vi_text

if TYPE_CHECKING:  # pragma: no cover
    from .tagger import Tagger

_ALERT_REACH = 6


@dataclass(frozen=True)
class _R:
    """One construction.

    ``before``: the company is named BEFORE the trigger ("<company> bị xử
    phạt"); otherwise it follows it ("khởi tố … <company>"), at most ``reach``
    words away.
    """

    cat: str
    seq: str
    then: Tuple[str, ...] = ()
    gap: int = 0
    not_next: Tuple[str, ...] = ()
    before: bool = False
    reach: int = _ALERT_REACH  # words allowed between company and trigger


_ALERT_RULES_VI: Tuple[_R, ...] = (
    # legal: "<company> bị …"
    _R(CAT_LEGAL, "bị xử phạt", before=True),
    _R(CAT_LEGAL, "bị phạt", before=True),
    _R(CAT_LEGAL, "bị khởi tố", before=True),
    _R(CAT_LEGAL, "bị truy tố", before=True),
    _R(CAT_LEGAL, "bị bắt tạm giam", before=True),
    _R(CAT_LEGAL, "bị tạm giam", before=True),
    _R(CAT_LEGAL, "bị bắt", not_next=("buộc", "chước", "kịp", "gặp", "nạt"), before=True),
    _R(CAT_LEGAL, "bị truy thu thuế", before=True),
    _R(CAT_LEGAL, "bị truy thu", before=True),
    _R(CAT_LEGAL, "bị cưỡng chế thuế", before=True),
    _R(CAT_LEGAL, "bị thanh tra", before=True),
    _R(CAT_LEGAL, "bị cấm xuất cảnh", before=True),
    # legal: "khởi tố … <company>", "xử phạt <company>"
    _R(CAT_LEGAL, "khởi tố"),
    _R(CAT_LEGAL, "truy tố"),
    _R(CAT_LEGAL, "bắt tạm giam"),
    _R(CAT_LEGAL, "xử phạt", reach=1),
    _R(CAT_LEGAL, "truy thu thuế", reach=2),
    _R(CAT_LEGAL, "cưỡng chế thuế", reach=2),
    # listing
    _R(CAT_LISTING, "bị đình chỉ giao dịch", before=True),
    _R(CAT_LISTING, "bị tạm ngừng giao dịch", before=True),
    _R(CAT_LISTING, "bị hạn chế giao dịch", before=True),
    _R(CAT_LISTING, "bị hủy niêm yết", before=True),
    _R(CAT_LISTING, "bị hủy bỏ niêm yết", before=True),
    _R(CAT_LISTING, "bị hủy đăng ký giao dịch", before=True),
    _R(CAT_LISTING, "vào diện kiểm soát", before=True),
    _R(CAT_LISTING, "vào diện cảnh báo", before=True),
    _R(CAT_LISTING, "vào diện hạn chế giao dịch", before=True),
    _R(CAT_LISTING, "duy trì diện", then=("cảnh báo", "kiểm soát", "hạn chế giao dịch"), before=True),
    _R(CAT_LISTING, "hủy niêm yết", reach=4),
    _R(CAT_LISTING, "đình chỉ giao dịch", reach=3),
    _R(CAT_LISTING, "hạn chế giao dịch", reach=3),
    _R(CAT_LISTING, "tạm ngừng giao dịch", reach=3),
    # audit
    _R(CAT_AUDIT, "bị từ chối đưa ra ý kiến", before=True),
    _R(CAT_AUDIT, "bị kiểm toán từ chối", before=True),
    _R(CAT_AUDIT, "chậm nộp báo cáo", before=True),
    _R(CAT_AUDIT, "chậm công bố báo cáo", before=True),
    _R(CAT_AUDIT, "chậm nộp bctc", before=True),
    _R(CAT_AUDIT, "chậm công bố bctc", before=True),
    _R(CAT_AUDIT, "ý kiến ngoại trừ", reach=8),
    _R(CAT_AUDIT, "từ chối đưa ra ý kiến", reach=8),
    # debt
    _R(CAT_DEBT, "chậm trả", then=("trái phiếu", "gốc", "lãi", "nợ"), gap=3, before=True),
    _R(CAT_DEBT, "chậm thanh toán", then=("trái phiếu", "gốc", "lãi", "nợ"), gap=3, before=True),
    _R(CAT_DEBT, "mất khả năng thanh toán", before=True),
    _R(CAT_DEBT, "nộp đơn phá sản", before=True),
    _R(CAT_DEBT, "tuyên bố phá sản", before=True),
    _R(CAT_DEBT, "bị mở thủ tục phá sản", before=True),
    _R(CAT_DEBT, "mở thủ tục phá sản", reach=5),)

_ALERT_RULES_EN: Tuple[_R, ...] = (
    _R(CAT_LEGAL, "fined", before=True),
    _R(CAT_LEGAL, "arrested", before=True),
    _R(CAT_LEGAL, "detained", before=True),
    _R(CAT_LEGAL, "prosecuted", before=True),
    _R(CAT_LEGAL, "indicted", before=True),
    _R(CAT_LEGAL, "under investigation", before=True),
    _R(CAT_LISTING, "delisted", before=True),
    _R(CAT_LISTING, "faces delisting", before=True),
    _R(CAT_LISTING, "suspended from trading", before=True),
    _R(CAT_AUDIT, "qualified opinion", reach=6),
    _R(CAT_AUDIT, "disclaimer of opinion", reach=6),
    _R(CAT_DEBT, "defaults on", before=True),
    _R(CAT_DEBT, "defaulted on", before=True),
    _R(CAT_DEBT, "files for bankruptcy", before=True),
    _R(CAT_DEBT, "filed for bankruptcy", before=True),
    _R(CAT_DEBT, "declared bankrupt", before=True),
    _R(CAT_DEBT, "declared insolvent", before=True),)


def _norm_table(table: Sequence[Sequence[str]]) -> Tuple[Tuple[str, ...], ...]:
    return tuple(tuple(norm_vn(w) for w in seq) for seq in table)


# Words that make someone else the target ("khách hàng Techcombank bị bắt",
# "KIDO rival files for bankruptcy") or make the company the one asking
# ("Vinamilk kiến nghị xử phạt …").
_BLOCKERS_VI = _norm_table((
    ("khách", "hàng"), ("khách", "vay"), ("hành", "khách"), ("nhân", "viên", "cũ"), ("cựu", "nhân", "viên"),
    ("giả", "danh"), ("mạo", "danh"), ("đối", "tác"), ("đối", "thủ"),
    ("kiến", "nghị"), ("đề", "nghị"), ("yêu", "cầu"),
))
_BLOCKERS_EN: Tuple[Tuple[str, ...], ...] = (
    ("rival",), ("rivals",), ("competitor",), ("customer",), ("customers",), ("client",), ("clients",),
    ("former", "employee"), ("ex", "employee"), ("borrower",), ("supplier",),
)

# Words after the trigger that turn it into a non-event.
_UNDO_VI = _norm_table((
    ("không", "phát", "hiện"), ("không", "có", "sai", "phạm"), ("thành", "công"), ("chấp", "hành", "tốt"), ("bác", "bỏ"),
))
_UNDO_EN: Tuple[Tuple[str, ...], ...] = (("cleared",), ("dismissed",), ("overturned",))

_COUNTERPARTY = frozenset(("vào", "với", "cho", "từ", "into", "with", "from"))

_BLOCKER_LOOKBACK = 4
_UNDO_LOOKAHEAD = 8


class _CompiledAlert:
    __slots__ = ("rule", "ct")

    def __init__(self, r: _R) -> None:
        self.rule = r
        self.ct = _Compiled(_T(cat=r.cat, seq=r.seq, then=r.then, gap=r.gap, not_next=r.not_next))


_COMPILED_VI = tuple(_CompiledAlert(r) for r in _ALERT_RULES_VI)
_COMPILED_EN = tuple(_CompiledAlert(r) for r in _ALERT_RULES_EN)


def _clause_break(toks: Sequence[NewsToken], start: int, stop: int) -> bool:
    for i in range(start, min(stop, len(toks))):
        if i > 0 and contains_any(toks[i].sep, ",;:"):
            return True
    return False


@dataclass
class _Hit:
    phrase: str
    tickers: Set[str] = field(default_factory=set)


def alert_for(tagger: "Tagger", source: str, title: str, tickers: Sequence[str]) -> Optional[Material]:
    """Return the alert-level label of a headline for the linked tickers, or None.

    Only the legal, listing, audit and debt categories alert.
    """
    kind = kind_of(source)
    if kind == SourceKind.UNKNOWN or not tickers:
        return None
    linked = set(tickers)
    english = not vi_text(kind)
    if english:
        rules, blockers, undo = _COMPILED_EN, _BLOCKERS_EN, _UNDO_EN
    else:
        rules, blockers, undo = _COMPILED_VI, _BLOCKERS_VI, _UNDO_VI

    toks, spans = tagger.locate(kind, plain_news_text(title), True, False)
    named = {sp.ticker for sp in spans}
    if not named or len(named) > MAX_SENTENCE_COMPANIES:
        return None

    hits: Dict[str, _Hit] = {}
    for ca in rules:
        r = ca.rule
        for at in range(len(toks)):
            end = ca.ct.match_at(toks, at)
            if end < 0 or negated(toks, at, english) or any_seq_in(toks, end, end + _UNDO_LOOKAHEAD, undo):
                continue
            # Listing alerts are about the company's own shares, as the page
            # label is (bond and warrant delistings, moves to HOSE excluded).
            if r.cat == CAT_LISTING and (not listing_about(toks) or quantity_at(toks, end)):
                continue
            for sp in spans:
                if sp.ticker not in linked:
                    continue
                # The words between the company and the trigger.
                if r.before:
                    start, stop = sp.end, at
                else:
                    start, stop = end, sp.start
                if stop < start or stop - start > r.reach:
                    continue
                # The words between must not start a new clause, name another
                # organisation, or shift the target. A company after a comma
                # is the target of "khởi tố" ("Chủ tịch … bị khởi tố, PC1 …" is
                # PC1's chairman), but not of a delisting ("KSS hủy niêm yết,
                # BIDV có méo mặt …").
                if (r.before or r.cat == CAT_LISTING) and _clause_break(toks, start, stop + 1):
                    continue
                if foreign_subject(tagger, kind, toks, start, stop, linked):
                    continue
                # "… bị khởi tố, khoản đầu tư 900 tỷ vào HPG": the company is
                # only where the money went.
                if not r.before and possessed(toks, spans, sp, _COUNTERPARTY):
                    continue
                first = sp.start if r.before else start
                if any_seq_in(toks, first - _BLOCKER_LOOKBACK, stop, blockers):
                    continue
                h = hits.get(r.cat)
                if h is None:
                    h = _Hit(phrase=join_raw(toks, at, end))
                    hits[r.cat] = h
                h.tickers.add(sp.ticker)
    for cat in CATEGORY_ORDER:
        h = hits.get(cat)
        if h is None or cat not in ALERT_CATEGORIES:
            continue
        return Material(category=cat, phrase=h.phrase, tickers=sorted(h.tickers))
    return None
