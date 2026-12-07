"""Link a Vietnamese news article to the listed companies it is about.

Precision comes first: a wrong link puts another company's news on a stock's
page, which is worse than a missing one. An article is linked to a ticker only
when

- it names the company by a distinctive name (the curated names in
  ``_aliases.py``, or the registered name behind a legal form such as "CTCP"),
  or
- it writes the ticker as a standalone uppercase token, and either the ticker
  belongs to the liquid set and is not also an ordinary word, or the text
  marks it as a ticker ("cổ phiếu X", "mã X", "(HOSE: X)", "Tên công ty (X)",
  "X: ..." opening a headline).
"""

from __future__ import annotations

from dataclasses import dataclass
from enum import IntEnum
from functools import lru_cache
from typing import TYPE_CHECKING, Dict, Iterable, List, Mapping, Optional, Sequence, Set, Tuple

from ._aliases import BROKER_SYMBOLS, CUE_ONLY_SYMBOLS, CURATED_ALIASES, NEVER_SYMBOLS
from ._data import default_liquid, ticker_names
from ._text import (
    NewsToken,
    contains_any,
    lead_block,
    norm_vn,
    plain_news_text,
    split_sentences,
    tokenize_news,
)

if TYPE_CHECKING:  # pragma: no cover
    from .material import Material


class SourceKind(IntEnum):
    """How an article from a feed may be linked."""

    #: Never linked (fail closed).
    UNKNOWN = 0
    #: Vietnamese-language coverage of the Vietnamese market.
    DOMESTIC = 1
    #: English-language coverage of Vietnam: names, and symbols only with an explicit cue.
    VIETNAM_ENGLISH = 2
    #: Vietnamese-language coverage of foreign markets (Investing.com VN):
    #: Vietnamese company names only. A ticker-like token there is a foreign
    #: ticker ("cổ phiếu CAT" is Caterpillar).
    FOREIGN_VIETNAMESE = 3
    #: General international coverage: distinctive names only, since three
    #: capitals there are foreign tickers and institutions.
    WORLD = 4


SOURCE_KINDS: Dict[str, SourceKind] = {
    # Vietnamese
    "VNExpress": SourceKind.DOMESTIC,
    "VNEconomy Stock": SourceKind.DOMESTIC,
    "VNEconomy Finance": SourceKind.DOMESTIC,
    "Thanh Nien": SourceKind.DOMESTIC,
    "Thanh Nien Chứng khoán": SourceKind.DOMESTIC,
    "Tuoi Tre": SourceKind.DOMESTIC,
    "VietnamNet": SourceKind.DOMESTIC,
    "Investing.com VN": SourceKind.FOREIGN_VIETNAMESE,
    "Nguoi Lao Dong": SourceKind.DOMESTIC,
    "Vietnam Plus CK": SourceKind.DOMESTIC,
    "Vietnam Plus Doanh nghiệp": SourceKind.DOMESTIC,
    "Dantri Fica CK": SourceKind.DOMESTIC,
    "Dan Tri Kinh doanh": SourceKind.DOMESTIC,
    "CafeF Chứng khoán": SourceKind.DOMESTIC,
    "CafeF Doanh nghiệp": SourceKind.DOMESTIC,
    "CafeF Ngân hàng": SourceKind.DOMESTIC,
    "Vietstock Cổ phiếu": SourceKind.DOMESTIC,
    "Vietstock Phân tích": SourceKind.DOMESTIC,
    "Vietstock Tin DN": SourceKind.DOMESTIC,
    "Vietstock CBTT": SourceKind.DOMESTIC,
    "Vietstock CBTT bất thường": SourceKind.DOMESTIC,
    "Vietstock CBTT định kỳ": SourceKind.DOMESTIC,
    "Vietstock CĐ nội bộ": SourceKind.DOMESTIC,
    "Vietstock Chứng khoán": SourceKind.DOMESTIC,
    "Vietstock Doanh nghiệp": SourceKind.DOMESTIC,
    "Vietstock Cổ tức": SourceKind.DOMESTIC,
    "Vietstock Tăng vốn M&A": SourceKind.DOMESTIC,
    "Vietstock Nhân vật": SourceKind.DOMESTIC,
    "Vietstock Trái phiếu DN": SourceKind.DOMESTIC,
    "Vietstock Phân tích cơ bản": SourceKind.DOMESTIC,
    "Vietstock Ngân hàng": SourceKind.DOMESTIC,
    "VietnamBiz CK": SourceKind.DOMESTIC,
    "VnBusiness CK": SourceKind.DOMESTIC,
    "VnBusiness Doanh nghiệp": SourceKind.DOMESTIC,
    "VnBusiness Ngân hàng": SourceKind.DOMESTIC,
    "Bao Dau Tu": SourceKind.DOMESTIC,
    "CafeBiz CK": SourceKind.DOMESTIC,
    "KTCK SSC": SourceKind.DOMESTIC,
    "KTCK Doanh nghiệp": SourceKind.DOMESTIC,
    "VNExpress Doanh nghiệp": SourceKind.DOMESTIC,
    "Tin nhanh CK Chứng khoán": SourceKind.DOMESTIC,
    "Tin nhanh CK Doanh nghiệp": SourceKind.DOMESTIC,
    "Nguoi Quan Sat Chứng khoán": SourceKind.DOMESTIC,
    "Nguoi Quan Sat Doanh nghiệp": SourceKind.DOMESTIC,
    "Nguoi Quan Sat Ngân hàng": SourceKind.DOMESTIC,
    "Stockbiz Doanh nghiệp": SourceKind.DOMESTIC,
    "Stockbiz Thị trường": SourceKind.DOMESTIC,
    "Markettimes Tài chính": SourceKind.DOMESTIC,
    "TTTC Tiền tệ Chứng khoán": SourceKind.DOMESTIC,
    "Mekong ASEAN Chứng khoán": SourceKind.DOMESTIC,
    "Mekong ASEAN Doanh nghiệp": SourceKind.DOMESTIC,
    "DDDN Chứng khoán": SourceKind.DOMESTIC,
    "Nhip song KD Tài chính": SourceKind.DOMESTIC,
    # English, about Vietnam
    "VnExpress International": SourceKind.VIETNAM_ENGLISH,
    "VnEconomy English": SourceKind.VIETNAM_ENGLISH,
    "VietnamPlus English": SourceKind.VIETNAM_ENGLISH,
    "Google News Vietnam Stocks": SourceKind.VIETNAM_ENGLISH,
    # English, general
    "Bloomberg Markets": SourceKind.WORLD,
    "CNBC Markets": SourceKind.WORLD,
    "CNBC World": SourceKind.WORLD,
    "MarketWatch Top": SourceKind.WORLD,
    "Google Finance News": SourceKind.WORLD,
    "Yahoo Finance": SourceKind.WORLD,
    "SCMP Business": SourceKind.WORLD,
    "FinanceAsia": SourceKind.WORLD,
    "Nikkei Asia": SourceKind.WORLD,
    "Business Times ASEAN": SourceKind.WORLD,}


def kind_of(source: str) -> SourceKind:
    """Return how articles from the named feed may be linked."""
    k = SOURCE_KINDS.get(source)
    if k is not None:
        return k
    # Per-ticker CafeF feeds are named "CafeF <TICKER>".
    if source.startswith("CafeF "):
        return SourceKind.DOMESTIC
    return SourceKind.UNKNOWN


def vi_text(k: SourceKind) -> bool:
    """Whether the feed is written in Vietnamese."""
    return k in (SourceKind.DOMESTIC, SourceKind.FOREIGN_VIETNAMESE)


def is_english(source: str) -> bool:
    """Whether the feed publishes in English."""
    return kind_of(source) in (SourceKind.VIETNAM_ENGLISH, SourceKind.WORLD)


@dataclass(frozen=True)
class _NameEntry:
    keys: Tuple[str, ...]  # normalised tokens
    caps: Tuple[bool, ...]  # whether the text must capitalise this token
    ticker: str  # "" = a name to skip


@dataclass(frozen=True)
class Span:
    """One place where a company is named: tokens [start, end)."""

    ticker: str
    start: int
    end: int


# The descriptive words a curated name may start with. They are matched in any
# case ("thép Nam Kim", "Thép Nam Kim"); the words after them must be
# capitalised as in the name.
_GENERIC_LEAD_WORDS = (
    "tập", "đoàn", "chứng", "khoán", "ngân", "hàng",
    "thép", "nhựa", "tôn", "đạm", "nhà", "đầu", "tư",
    "bất", "động", "sản", "hóa", "chất", "bảo", "hiểm",
    "đô", "thị", "thủy", "giao", "thông", "lọc", "dầu",
    "cơ", "điện", "lạnh", "vàng", "bạc", "đá", "quý",
)
_GENERIC_LEAD = frozenset(_GENERIC_LEAD_WORDS) | frozenset(norm_vn(w) for w in _GENERIC_LEAD_WORDS)

# Words (without diacritics) too common in company names to show that a name
# and a symbol belong together.
_GENERIC_NAME_WORD = frozenset((
    "cong", "phan", "tap", "doan", "tong", "ngan", "hang",
    "thuong", "mai", "dau", "phat", "trien", "xay", "dung",
    "viet", "nam", "dich", "san", "xuat", "kinh", "doanh",
    "quoc", "hop", "bao", "hiem", "chung", "khoan", "nhap",
    "khau", "van", "tai", "che", "bien", "nghiep", "nghe",
    "lieu", "vat", "khoang", "luong", "nang", "thanh", "pho",
    "mien", "bac", "trung", "group", "corp", "holdings",
    "tnhh", "mot", "vien", "tmcp", "ctcp", "the", "and",
    "khi", "dien", "luc", "hoa", "chat", "nha", "dat",
    "dong", "tay", "moi", "gioi", "chinh", "quan", "tin",
))

_W_KHOAN = norm_vn("khoán")
_W_PHIEU = norm_vn("phiếu")
_W_QUY = norm_vn("quỹ")
_W_VA = norm_vn("và")
_W_MA = norm_vn("mã")
_W_CO = norm_vn("cổ")
_W_CHUNG = norm_vn("chứng")
_W_BAO = norm_vn("bảo")
_W_HIEM = norm_vn("hiểm")
_W_LY = norm_vn("lý")

# Canonical legal-form markers.
LF_COMPANY = "\x00ctcp"
LF_GENERAL = "\x00tct"
LF_BANK = "\x00nhtmcp"
LF_GROUP = "\x00td"

_LEGAL_FORMS: Tuple[Tuple[Tuple[str, ...], str], ...] = tuple(
    (tuple(norm_vn(w) for w in words), canon)
    for words, canon in (
        (("ngân", "hàng", "thương", "mại", "cổ", "phần"), LF_BANK),
        (("ngân", "hàng", "tmcp"), LF_BANK),
        (("tổng", "công", "ty", "cổ", "phần"), LF_GENERAL),
        (("tổng", "công", "ty"), LF_GENERAL),
        (("tổng", "ctcp"), LF_GENERAL),
        (("công", "ty", "cổ", "phần"), LF_COMPANY),
        (("công", "ty", "cp"), LF_COMPANY),
        (("ctcp",), LF_COMPANY),
        (("tập", "đoàn"), LF_GROUP),
    )
)

_MAX_LEGAL_NAME_TOKENS = 16
_EXCHANGE_WORDS = frozenset(("hose", "hsx", "hnx", "upcom"))

# The most distinct companies a summary may name and still add links: a market
# wrap-up lists a dozen symbols and is about none.
MAX_SUMMARY_TICKERS = 2

_PAREN_NONE = 0
# The parentheses hold nothing but symbols: "(BMI)", "(HPG, NKG)".
_PAREN_SYMBOLS = 1
# They also name the exchange or say "mã": "(HOSE: GAS)".
_PAREN_EXCHANGE = 2


def owned_by(toks: Sequence[NewsToken], i: int) -> bool:
    """Whether the words before position i make what follows a subsidiary's name.

    "Bảo hiểm BIDV", "Chứng khoán Vietcombank" are not the bank.
    """
    if i < 2 or toks[i].sep.strip() != "":
        return False
    a, b = toks[i - 2].low, toks[i - 1].low
    return (a == _W_CHUNG and b == _W_KHOAN) or (a == _W_BAO and b == _W_HIEM) or (a == _W_LY and b == _W_QUY)


@dataclass(frozen=True)
class _CanonTok:
    key: str
    last: int  # index of the last source token it covers


def _canonicalise(toks: Sequence[NewsToken]) -> List[_CanonTok]:
    """Replace legal forms with single markers.

    "Công ty Cổ phần", "Công ty CP" and "CTCP" then compare equal.
    """
    out: List[_CanonTok] = []
    i = 0
    n = len(toks)
    while i < n:
        for words, canon in _LEGAL_FORMS:
            if i + len(words) > n:
                continue
            if all(toks[i + j].low == w for j, w in enumerate(words)):
                out.append(_CanonTok(canon, i + len(words) - 1))
                i += len(words)
                break
        else:
            out.append(_CanonTok(toks[i].low, i))
            i += 1
    return out


def _is_ascii(s: str) -> bool:
    return all(ord(c) < 0x80 for c in s)


def legal_key(name: str) -> str:
    """Turn a registered company name into the key matched after a legal form.

    Returns "" when the name is too short to be distinctive.
    "Công ty Cổ phần Tập đoàn Hòa Phát" -> "<td> hòa phát" (matches "CTCP Tập
    đoàn Hòa Phát" and "Tập đoàn Hòa Phát"); "Công ty Cổ phần Sữa Việt Nam" ->
    "sữa việt nam", which matches only behind "CTCP"/"Công ty Cổ phần", never
    the bare phrase.
    """
    keys = [c.key for c in _canonicalise(tokenize_news(name)) if c.key != LF_COMPANY]
    plain = [k for k in keys if not k.startswith("\x00")]
    if len(plain) >= 2 or (len(plain) == 1 and _is_ascii(plain[0]) and len(plain[0]) >= 5):
        return " ".join(keys)
    return ""


def _is_fund_ticker(s: str) -> bool:
    return s.startswith("FUE") or s.startswith("E1VF")


def _lead_sep(sep: str) -> bool:
    return sep.strip() in (":", "-", "–", "—")


def _word_cue(toks: Sequence[NewsToken], i: int, kind: SourceKind) -> bool:
    """Whether the words around token i mark it as a ticker."""

    def prev(n: int) -> str:
        return toks[i - n].low if i - n >= 0 else ""

    # The cue must be directly attached: no punctuation in between.
    if i > 0 and toks[i].sep.strip() == "":
        if prev(1) in (_W_MA, "cp"):
            return True
        if prev(1) == _W_PHIEU and prev(2) == _W_CO:
            return True
        if prev(1) == "ck" and prev(2) == _W_MA:
            return True
        if prev(1) == _W_KHOAN and prev(2) == _W_CHUNG and prev(3) == _W_MA:
            return True
        if kind == SourceKind.VIETNAM_ENGLISH:
            if prev(1) == "ticker" or (prev(1) == "of" and prev(2) == "shares"):
                return True
    if kind == SourceKind.VIETNAM_ENGLISH and i + 1 < len(toks) and toks[i + 1].sep.strip() == "":
        if toks[i + 1].low in ("shares", "stock", "stocks"):
            return True
    return False


def _paren_groups(toks: Sequence[NewsToken]) -> List[int]:
    """Classify each token by the parenthesised group it sits in.

    Only short groups made entirely of symbols (and exchange words) count,
    which is how the Vietnamese press writes a ticker after a company name.
    """
    n = len(toks)
    out = [_PAREN_NONE] * n
    i = 0
    while i < n:
        if not toks[i].sep.strip().endswith("("):
            i += 1
            continue
        end, closed = i, False
        j = i
        while j < n and j < i + 6:
            if j > i and contains_any(toks[j].sep, "()"):
                closed = toks[j].sep.strip().startswith(")")
                break
            end = j
            if j + 1 == n:
                closed = True  # text ends inside or right after the group
            j += 1
        if not closed:
            i += 1
            continue
        kind, symbols, ok = _PAREN_SYMBOLS, 0, True
        for j in range(i, end + 1):
            low = toks[j].low
            if low in _EXCHANGE_WORDS or low == _W_MA or low == "ck":
                kind = _PAREN_EXCHANGE
            elif toks[j].is_symbol_shape():
                symbols += 1
            else:
                ok = False
        if not ok or symbols == 0 or symbols > 4:
            i += 1
            continue
        for j in range(i, end + 1):
            out[j] = kind
        i = end + 1
    return out


def _is_shouty(toks: Sequence[NewsToken]) -> bool:
    """Whether the text is mostly capitals, where an uppercase token says nothing."""
    total = upper = 0
    for tok in toks:
        up, lo = tok.raw.upper(), tok.raw.lower()
        if up == lo or len(tok.raw) < 2:
            continue  # digits, single letters
        total += 1
        if tok.raw == up:
            upper += 1
    return total >= 6 and upper * 2 > total


class Tagger:
    """Find the listed companies an article names.

    Immutable after construction and safe to share between threads.

    Args:
        names: every known ticker mapped to its registered company name.
        liquid: the tickers whose bare symbol may be trusted.
    """

    def __init__(self, names: Mapping[str, str], liquid: Iterable[str]) -> None:
        self._known: Set[str] = set(names)
        self._words: Dict[str, Set[str]] = {}
        for tk, name in names.items():
            self._words[tk] = {
                tok.fold
                for tok in tokenize_news(name)
                if len(tok.fold) >= 3 and tok.fold not in _GENERIC_NAME_WORD
            }
        self._bare: Set[str] = {
            tk
            for tk in liquid
            if tk in self._known
            and tk not in CUE_ONLY_SYMBOLS
            and tk not in BROKER_SYMBOLS
            and tk not in NEVER_SYMBOLS
        }
        vi_idx: Dict[str, List[_NameEntry]] = {}
        en_idx: Dict[str, List[_NameEntry]] = {}
        for ticker, name, en in CURATED_ALIASES:
            if ticker and ticker not in self._known:
                continue
            toks = tokenize_news(name)
            if not toks:
                continue
            vi_keys, vi_caps, en_keys, en_caps = [], [], [], []
            lead = True
            for tok in toks:
                if lead and tok.low not in _GENERIC_LEAD:
                    lead = False
                vi_keys.append(tok.low)
                vi_caps.append(tok.capitalised() and not lead)
                en_keys.append(tok.fold)
                en_caps.append(tok.capitalised())
            vi_idx.setdefault(vi_keys[0], []).append(_NameEntry(tuple(vi_keys), tuple(vi_caps), ticker))
            if en:
                en_idx.setdefault(en_keys[0], []).append(_NameEntry(tuple(en_keys), tuple(en_caps), ticker))
        # Longest name first (stable).
        self._vi = {k: sorted(v, key=lambda e: -len(e.keys)) for k, v in vi_idx.items()}
        self._en = {k: sorted(v, key=lambda e: -len(e.keys)) for k, v in en_idx.items()}
        legal: Dict[str, str] = {}
        dup: Set[str] = set()
        for tk, name in names.items():
            key = legal_key(name)
            if not key:
                continue
            prev = legal.get(key)
            if prev is not None and prev != tk:
                dup.add(key)
                continue
            legal[key] = tk
        for k in dup:
            legal.pop(k, None)
        self._legal = legal

    @classmethod
    def default(cls) -> "Tagger":
        """The tagger built from the packaged data (shared, built once)."""
        return default_tagger()

    # ------------------------------------------------------------------ helpers

    def _name_nearby(self, toks: Sequence[NewsToken], i: int, ticker: str) -> bool:
        """Whether one of the few words before position i belongs to the ticker's name.

        It is what separates "Bảo Minh (BMI)" from "Bộ Thương mại Hoa Kỳ (DOC)":
        DOC is a listed ticker, but nothing in front of the parenthesis is its
        company.
        """
        ws = self._words.get(ticker, set())
        j = i - 1
        while j >= 0 and j >= i - 6:
            if toks[j].fold in ws:
                return True
            j -= 1
        return False

    def _name_follows(self, toks: Sequence[NewsToken], i: int, ticker: str) -> bool:
        """Whether one of the few words after position i belongs to the ticker's name."""
        ws = self._words.get(ticker, set())
        j = i + 1
        while j < len(toks) and j <= i + 8:
            if toks[j].fold in ws:
                return True
            j += 1
        return False

    def mentions(self, kind: SourceKind, text: str, title: bool = False) -> List[str]:
        """The tickers named in one piece of text, sorted.

        ``title`` enables the "X: ..." headline form.
        """
        return self._find(kind, text, title, False)

    def _find(self, kind: SourceKind, text: str, title: bool, explicit_only: bool) -> List[str]:
        _, spans = self.locate(kind, text, title, explicit_only)
        return sorted({sp.ticker for sp in spans})

    def locate(
        self, kind: SourceKind, text: str, title: bool = False, explicit_only: bool = False
    ) -> Tuple[List[NewsToken], List[Span]]:
        """Return the tokens of text and every place a company is named.

        ``explicit_only`` drops bare symbols, keeping company names and symbols
        the text itself marks as tickers.
        """
        if kind == SourceKind.UNKNOWN or not text:
            return [], []
        toks = tokenize_news(text)
        if not toks:
            return [], []
        n = len(toks)
        used = [False] * n
        spans: List[Span] = []
        vi = vi_text(kind)

        # 1. Curated names, longest first.
        idx = self._vi if vi else self._en
        for i in range(n):
            if used[i]:
                continue
            first = toks[i].low if vi else toks[i].fold
            for e in idx.get(first, ()):
                if i + len(e.keys) > n:
                    continue
                ok = True
                for j, k in enumerate(e.keys):
                    tok = toks[i + j]
                    have = tok.low if vi else tok.fold
                    if have != k or used[i + j] or (e.caps[j] and not tok.capitalised()):
                        ok = False
                        break
                    # A name does not run across a sentence or clause boundary.
                    if j > 0 and contains_any(tok.sep, ".,;:!?()\n"):
                        ok = False
                        break
                if not ok:
                    continue
                for j in range(len(e.keys)):
                    used[i + j] = True
                if e.ticker and (e.ticker in BROKER_SYMBOLS or not (vi and owned_by(toks, i))):
                    spans.append(Span(e.ticker, i, i + len(e.keys)))
                break

        # 2. Registered names behind a legal form (Vietnamese text only).
        if vi:
            canon = _canonicalise(toks)
            for i in range(len(canon)):
                key = canon[i].key
                if key == LF_COMPANY:
                    start = i + 1
                elif key in (LF_GENERAL, LF_BANK, LF_GROUP):
                    start = i
                else:
                    continue
                max_len = min(len(canon) - start, _MAX_LEGAL_NAME_TOKENS)
                for length in range(max_len, 0, -1):
                    tk = self._legal.get(" ".join(c.key for c in canon[start : start + length]))
                    if tk is None:
                        continue
                    last = canon[start + length - 1].last
                    # The name must end here: a capitalised word right after it
                    # means a longer, different company name.
                    nxt = last + 1
                    if nxt < n and toks[nxt].sep.strip() == "" and toks[nxt].capitalised():
                        break
                    # "Bảo hiểm Ngân hàng TMCP ..." is the bank's insurer, not the bank.
                    first_tok = canon[i - 1].last + 1 if i > 0 else canon[i].last
                    if not owned_by(toks, first_tok):
                        spans.append(Span(tk, canon[i].last, last + 1))
                    for j in range(canon[i].last, last + 1):
                        used[j] = True
                    break

        # 3. Symbols.
        if kind in (SourceKind.DOMESTIC, SourceKind.VIETNAM_ENGLISH):
            shouty = _is_shouty(toks)
            paren = _paren_groups(toks)
            cued = [False] * n
            for i, tok in enumerate(toks):
                raw = tok.raw
                if (
                    used[i]
                    or not tok.is_symbol_shape()
                    or raw not in self._known
                    or raw in NEVER_SYMBOLS
                    or owned_by(toks, i)
                ):
                    continue
                # "VNM ETF" is a fund that carries the letters, not the company.
                if not _is_fund_ticker(raw) and (
                    (i + 1 < n and toks[i + 1].low == "etf") or (i > 0 and toks[i - 1].low == "etf")
                ):
                    continue
                word = _word_cue(toks, i, kind)
                # A cue carries through a list: "cổ phiếu HPG, NKG và HSG".
                if not word and i >= 1 and cued[i - 1] and tok.sep.strip() == ",":
                    word = True
                if not word and i >= 2 and cued[i - 2] and toks[i - 1].low == _W_VA:
                    word = True
                # "SBG: Siba Group muốn…" opens with the symbol and then names the
                # company; "ABS: Thanh tra Chính phủ vào cuộc" does not.
                lead = (
                    title and i == 0 and n > 1 and _lead_sep(toks[1].sep) and self._name_follows(toks, i, raw)
                )
                if paren[i] == _PAREN_EXCHANGE:
                    accept = True
                elif shouty:
                    # In a line of capitals neither the symbol nor "MÃ" means anything.
                    accept = False
                elif word:
                    accept = True
                elif _is_fund_ticker(raw):
                    # FUEVN100, E1VFVN30: no word or foreign ticker looks like these.
                    accept = kind == SourceKind.DOMESTIC
                elif raw in CUE_ONLY_SYMBOLS or raw in BROKER_SYMBOLS:
                    accept = False
                elif kind == SourceKind.VIETNAM_ENGLISH:
                    accept = raw in self._bare and paren[i] == _PAREN_SYMBOLS
                elif raw in self._bare:
                    accept = not explicit_only or paren[i] == _PAREN_SYMBOLS
                else:
                    accept = lead or (paren[i] == _PAREN_SYMBOLS and self._name_nearby(toks, i, raw))
                if accept:
                    spans.append(Span(raw, i, i + 1))
                    cued[i] = word or paren[i] != _PAREN_NONE
        return toks, spans

    # ------------------------------------------------------------------ public

    def tag(self, source: str, title: str, summary: str = "") -> List[str]:
        """Return the tickers an article is about, sorted.

        The headline decides. The summary adds a company only when it names it
        explicitly (by name, or as a marked ticker such as "(HOSE: GAS)"; a bare
        symbol in running text is not enough there) and names at most two. A
        securities company is never added from the summary: there it is usually
        the analyst being quoted.
        """
        kind = kind_of(source)
        if kind == SourceKind.UNKNOWN:
            return []
        found = set(self._find(kind, plain_news_text(title), True, False))
        extra: Set[str] = set()
        for s in split_sentences(lead_block(summary)):
            extra.update(self._find(kind, s, False, True))
        if len(extra) <= MAX_SUMMARY_TICKERS:
            found.update(tk for tk in extra if tk not in BROKER_SYMBOLS)
        return sorted(found)

    def classify(
        self, source: str, title: str, summary: str, tickers: Sequence[str]
    ) -> Optional["Material"]:
        """Label a material event in an article already linked to ``tickers``."""
        from .material import classify

        return classify(self, source, title, summary, tickers)

    def alert_for(self, source: str, title: str, tickers: Sequence[str]) -> Optional["Material"]:
        """Return the alert-level label of a headline for the linked tickers, or None."""
        from .alert import alert_for

        return alert_for(self, source, title, tickers)


@lru_cache(maxsize=1)
def default_tagger() -> Tagger:
    """The tagger built from the packaged ticker names and :func:`default_liquid`."""
    return Tagger(ticker_names(), default_liquid())
