"""Financial-statement audit: judge a company's health from its quarterly reports.

Reads a company's own quarterly statements the way an independent auditor
does. Pure: no I/O, no clock. Callers load statements (e.g. from VNDirect
finfo) and pass them in.

The checks are textbook (Sloan accruals, Piotroski, Altman Z'', Beneish) with
thresholds fixed before any study. They EXPLAIN a company's state; a healthy
verdict is not a buy signal -- in our own study ROE, margin and profit growth
carried no edge once momentum was controlled.

Dates are calendar dates (``datetime.date``). Price series are ``pd.Series``
of closes indexed by date (``date``, ``datetime`` or ``pd.Timestamp``; a
timestamp counts on its own calendar day, so zones merge by local date).

Typical use::

    from lotusmarket import audit
    company = audit.Company(ticker="HPG", form=audit.Form.NON_FINANCE, quarters=qs)
    card = audit.run(company)              # latest quarter
    card = audit.run(company.as_of(day))   # as an investor saw it on `day`
"""

import bisect
import math
from dataclasses import dataclass, field, replace
from datetime import date, datetime, timedelta
from enum import Enum
from typing import Dict, List, Mapping, NamedTuple, Optional, Tuple

import pandas as pd


# ---------------------------------------------------------------------------
# Model
# ---------------------------------------------------------------------------


class ItemKey(NamedTuple):
    """One VNDirect finfo line item: statement model and item code."""

    model: int
    code: int


# Non-finance line items (TT200/TT202 templates). Verified against HPG 2024-Q4:
# expenses are stored positive, capex negative.
TOTAL_ASSETS = ItemKey(1, 12700)
CURRENT_ASSETS = ItemKey(1, 11000)
RECEIVABLES = ItemKey(1, 11310)  # phải thu khách hàng
INVENTORY = ItemKey(1, 11400)
FIXED_ASSETS = ItemKey(1, 12200)
LIABILITIES = ItemKey(1, 13000)
CURRENT_LIAB = ItemKey(1, 13100)
SHORT_DEBT = ItemKey(1, 13110)
LONG_DEBT = ItemKey(1, 13340)
EQUITY = ItemKey(1, 14000)
CONTRIBUTED_CAP = ItemKey(1, 14110)
RETAINED_EARNINGS = ItemKey(1, 14200)
REVENUE = ItemKey(2, 21001)  # doanh thu thuần
COGS = ItemKey(2, 22100)
GROSS_PROFIT = ItemKey(2, 23100)
SELLING_EXP = ItemKey(2, 22110)
ADMIN_EXP = ItemKey(2, 22200)
INTEREST_EXP = ItemKey(2, 22510)
PRETAX_INCOME = ItemKey(2, 23800)
NET_INCOME = ItemKey(2, 23003)  # LNST incl. minorities
CFO = ItemKey(3, 32000)
DEPRECIATION = ItemKey(3, 22230)


class Form(str, Enum):
    """Statement template family a company reports under."""

    NON_FINANCE = "NON_FINANCE"
    BANK = "BANK"
    SECURITIES = "SECURITIES"
    INSURANCE = "INSURANCE"
    UNKNOWN = "UNKNOWN"


def form_of(model_type: int) -> Form:
    """Map a finfo modelType to its template family."""
    if 1 <= model_type <= 3:
        return Form.NON_FINANCE
    if model_type in (89, 90, 91, 92, 211, 221) or 201 <= model_type <= 203:
        return Form.SECURITIES
    if 101 <= model_type <= 104:
        return Form.BANK
    if 411 <= model_type <= 414:
        return Form.INSURANCE
    return Form.UNKNOWN


# A created date further than this past quarter end is a bulk-load date, not a
# publication date (VN rules allow 20-30 days, plus the audited annual report later).
_MAX_REAL_PUBLISH_LAG = timedelta(days=120)
# Measured publication lag for Vietnamese fundamentals. A 20-day lag is look-ahead.
_FALLBACK_LAG = timedelta(days=45)


def known_at(fiscal: date, created: Optional[date]) -> date:
    """When a quarter ending ``fiscal`` became public: ``created`` when it is a
    plausible publication date, otherwise fiscal + 45 days."""
    if (
        created is not None
        and created >= fiscal
        and created - fiscal <= _MAX_REAL_PUBLISH_LAG
    ):
        return created
    return fiscal + _FALLBACK_LAG


@dataclass
class Quarter:
    """One fiscal quarter's line items (all three statements merged)."""

    fiscal_date: date
    items: Dict[ItemKey, float] = field(default_factory=dict)
    created_date: Optional[date] = None
    modified_date: Optional[date] = None

    def get(self, key: ItemKey) -> Optional[float]:
        """Line item value, or None when it was not reported."""
        return self.items.get(key)

    @property
    def known_at(self) -> date:
        """When this quarter became public."""
        return known_at(self.fiscal_date, self.created_date)


@dataclass
class Revision:
    """A value that changed after it was first stored."""

    fiscal_date: date
    key: ItemKey
    old: float
    new: float
    seen_at: Optional[date] = None  # None = seen before any date of interest


@dataclass
class Company:
    """Everything the audit reads for one ticker.

    ``quarters`` ascend by fiscal date. ``revisions_tracked_since`` is when
    revision tracking began for this ticker; earlier restatements are invisible.
    """

    ticker: str = ""
    form: Form = Form.UNKNOWN
    quarters: List[Quarter] = field(default_factory=list)
    revisions: List[Revision] = field(default_factory=list)
    revisions_tracked_since: Optional[date] = None

    def as_of(self, t: date) -> "Company":
        """The company as an investor could see it at ``t``.

        Quarters not yet public are removed, revisions not yet observed are
        removed, and the values they changed are put back to what was published
        before (chained revisions unwind to the earliest value). Item dicts are
        copied; ``self`` is unchanged.
        """
        quarters = [
            replace(q, items=dict(q.items)) for q in self.quarters if not q.known_at > t
        ]
        seen, later = [], []
        for r in self.revisions:
            (later if r.seen_at is not None and r.seen_at > t else seen).append(r)
        # Newest first, so a chain A->B->C ends at A.
        later.sort(key=lambda r: r.seen_at, reverse=True)
        for r in later:
            for q in quarters:
                if q.fiscal_date == r.fiscal_date:
                    q.items[r.key] = r.old
        return replace(self, quarters=quarters, revisions=seen)


def quarter_label(d: date) -> str:
    """Render a fiscal date as "Q3/2025"."""
    return f"Q{(d.month - 1) // 3 + 1}/{d.year}"


def _consecutive(a: date, b: date) -> bool:
    """Whether b is the quarter end right after a (same month three months on)."""
    y, m = divmod(a.year * 12 + a.month - 1 + 3, 12)
    return b.year == y and b.month == m + 1


def _back(qs: List[Quarter], i: int, n: int) -> int:
    """Index n quarters before i when every quarter in between is present, or -1.
    A missing quarter must not silently shift a YoY comparison."""
    j = i - n
    if j < 0 or i >= len(qs):
        return -1
    for k in range(j, i):
        if not _consecutive(qs[k].fiscal_date, qs[k + 1].fiscal_date):
            return -1
    return j


def _ttm(qs: List[Quarter], i: int, key: ItemKey) -> Optional[float]:
    """Sum of a flow item over the four consecutive quarters ending at i."""
    if _back(qs, i, 3) < 0:
        return None
    s = 0.0
    for j in range(i - 3, i + 1):
        v = qs[j].get(key)
        if v is None:
            return None
        s += v
    return s


def _ttm_or_zero(qs: List[Quarter], i: int, key: ItemKey) -> Optional[float]:
    """_ttm for items a company omits when it has none (interest expense): a
    missing quarter value counts as zero, a missing quarter does not."""
    if _back(qs, i, 3) < 0:
        return None
    return sum(qs[j].items.get(key, 0.0) for j in range(i - 3, i + 1))


def _growth(now: float, before: float) -> Optional[float]:
    """now/before - 1, undefined when before is not positive."""
    if not before > 0:
        return None
    return now / before - 1


def _bad(v: float) -> bool:
    return math.isnan(v) or math.isinf(v)


# ---------------------------------------------------------------------------
# Formatting (Vietnamese)
# ---------------------------------------------------------------------------


def _round_half_away(x: float) -> float:
    """Round half away from zero (Go's math.Round), not Python's banker's rounding."""
    t = math.trunc(x)
    if abs(x - t) >= 0.5:
        t += math.copysign(1, x)
    return float(t)


def _vn_num(v: float, decimals: int) -> str:
    """Format v the Vietnamese way: decimal comma (a dot reads as a thousands
    separator) and the true minus sign U+2212 for negatives."""
    s = f"{v:.{decimals}f}".replace(".", ",")
    if s.startswith("-"):
        # A negative that rounds to zero reads as plain zero.
        if s[1:].strip("0,") == "":
            return s[1:]
        return "−" + s[1:]
    return s


def _change(g: float) -> str:
    """A fractional change as "tăng X%" / "giảm X%" (0 decimals); the direction
    follows the rounded value, so a 0% move reads "đi ngang"."""
    r = _round_half_away(g * 100)
    if r < 0:
        return "giảm " + _vn_num(-r, 0) + "%"
    if r > 0:
        return "tăng " + _vn_num(r, 0) + "%"
    return "đi ngang"


def _fmt_date(d: Optional[date]) -> str:
    return d.strftime("%d/%m/%Y") if d is not None else "không rõ ngày"


# ---------------------------------------------------------------------------
# Scores
#
# Scores take quarters ascending by fiscal date and the index i of the quarter
# to score. Flows are trailing four quarters (TTM); balances are period-end.
# "Prior" is the same quarter one year earlier, so every comparison needs 8
# consecutive quarters. A score with any missing input is not reported (None):
# a partial score silently drifts toward whatever the present inputs say.
# ---------------------------------------------------------------------------


def piotroski(qs: List[Quarter], i: int) -> Optional[int]:
    """9-point Piotroski F-score, or None when any input is missing.

    Strict improvement is required for ROA, current ratio, gross margin and
    asset turnover; "no increase" suffices for leverage and share capital.

    Known deviations from the original paper: ROA and turnover use period-end
    total assets rather than average assets, and the share-capital test also
    penalises bonus shares and stock dividends, which are common in Vietnam and
    are not dilutive fundraising.
    """
    j = _back(qs, i, 4)
    if j < 0 or _back(qs, j, 3) < 0:
        return None

    def read(k: int) -> Optional[Dict[str, float]]:
        s = {
            "ni": _ttm(qs, k, NET_INCOME),
            "cfo": _ttm(qs, k, CFO),
            "rev": _ttm(qs, k, REVENUE),
            "gp": _ttm(qs, k, GROSS_PROFIT),
            "ta": qs[k].get(TOTAL_ASSETS),
            "ca": qs[k].get(CURRENT_ASSETS),
            "cl": qs[k].get(CURRENT_LIAB),
            "cap": qs[k].get(CONTRIBUTED_CAP),
        }
        if any(v is None for v in s.values()):
            return None
        s["ld"] = qs[k].items.get(LONG_DEBT, 0.0)  # no long-term debt line = none
        if not (s["ta"] > 0 and s["cl"] > 0 and s["rev"] > 0):
            return None
        return s

    now, prev = read(i), read(j)
    if now is None or prev is None:
        return None
    roa, roa0 = now["ni"] / now["ta"], prev["ni"] / prev["ta"]
    tests = [
        roa > 0,
        now["cfo"] > 0,
        roa > roa0,
        now["cfo"] > now["ni"],
        now["ld"] / now["ta"] <= prev["ld"] / prev["ta"],
        now["ca"] / now["cl"] > prev["ca"] / prev["cl"],
        now["cap"] <= prev["cap"],
        now["gp"] / now["rev"] > prev["gp"] / prev["rev"],
        now["rev"] / now["ta"] > prev["rev"] / prev["ta"],
    ]
    return sum(tests)


def altman_z(qs: List[Quarter], i: int) -> Optional[float]:
    """Altman's Z'' for non-manufacturing / emerging-market firms:
    6.56*X1 + 3.26*X2 + 6.72*X3 + 1.05*X4 with book equity in X4 (no market cap)."""
    q = qs[i]
    ta, ca, cl = q.get(TOTAL_ASSETS), q.get(CURRENT_ASSETS), q.get(CURRENT_LIAB)
    re, eq, tl = q.get(RETAINED_EARNINGS), q.get(EQUITY), q.get(LIABILITIES)
    pbt = _ttm(qs, i, PRETAX_INCOME)
    interest = _ttm_or_zero(qs, i, INTEREST_EXP)
    if any(v is None for v in (ta, ca, cl, re, eq, tl, pbt, interest)):
        return None
    if not (ta > 0 and tl > 0):
        return None
    x1 = (ca - cl) / ta
    x2 = re / ta
    x3 = (pbt + interest) / ta
    x4 = eq / tl
    return 6.56 * x1 + 3.26 * x2 + 6.72 * x3 + 1.05 * x4


def beneish_m(qs: List[Quarter], i: int) -> Optional[float]:
    """8-variable Beneish M-score (1999 coefficients), or None."""
    j = _back(qs, i, 4)
    if j < 0 or _back(qs, j, 3) < 0:
        return None

    def read(k: int) -> Optional[Dict[str, float]]:
        sell, adm = _ttm(qs, k, SELLING_EXP), _ttm(qs, k, ADMIN_EXP)
        s = {
            "rec": qs[k].get(RECEIVABLES),
            "sales": _ttm(qs, k, REVENUE),
            "cogs": _ttm(qs, k, COGS),
            "ca": qs[k].get(CURRENT_ASSETS),
            "ppe": qs[k].get(FIXED_ASSETS),
            "ta": qs[k].get(TOTAL_ASSETS),
            "dep": _ttm(qs, k, DEPRECIATION),
            "sga": None if sell is None or adm is None else sell + adm,
            "cl": qs[k].get(CURRENT_LIAB),
            "ni": _ttm(qs, k, NET_INCOME),
            "cfo": _ttm(qs, k, CFO),
        }
        if any(v is None for v in s.values()):
            return None
        s["ld"] = qs[k].items.get(LONG_DEBT, 0.0)
        ok = (
            s["sales"] > 0
            and s["ta"] > 0
            and s["dep"] + s["ppe"] > 0
            and s["rec"] >= 0
            and s["sga"] >= 0
        )
        return s if ok else None

    t, p = read(i), read(j)
    if t is None or p is None:
        return None

    def gm(s):
        return (s["sales"] - s["cogs"]) / s["sales"]

    def aq(s):
        return 1 - (s["ca"] + s["ppe"]) / s["ta"]

    def dr(s):
        return s["dep"] / (s["dep"] + s["ppe"])

    def lev(s):
        return (s["cl"] + s["ld"]) / s["ta"]

    for d in (
        p["rec"] / p["sales"],
        gm(t),
        gm(p),
        aq(p),
        dr(t),
        p["sga"] / p["sales"],
        lev(p),
    ):
        if not d > 0:
            return None
    dsri = (t["rec"] / t["sales"]) / (p["rec"] / p["sales"])
    gmi = gm(p) / gm(t)
    aqi = aq(t) / aq(p)
    sgi = t["sales"] / p["sales"]
    depi = dr(p) / dr(t)
    sgai = (t["sga"] / t["sales"]) / (p["sga"] / p["sales"])
    lvgi = lev(t) / lev(p)
    tata = (t["ni"] - t["cfo"]) / t["ta"]
    return (
        -4.84
        + 0.920 * dsri
        + 0.528 * gmi
        + 0.404 * aqi
        + 0.892 * sgi
        + 0.115 * depi
        - 0.172 * sgai
        + 4.679 * tata
        - 0.327 * lvgi
    )


# ---------------------------------------------------------------------------
# Checks
# ---------------------------------------------------------------------------


class Status(str, Enum):
    """One check's outcome. NO_DATA never counts as a pass."""

    PASS = "PASS"
    FLAG = "FLAG"
    NO_DATA = "NO_DATA"


class Group(str, Enum):
    """UI section a check belongs to (Vietnamese, shown as-is)."""

    EARNINGS = "Chất lượng lợi nhuận"
    HEALTH = "Sức khỏe"
    MANIPULATION = "Dấu hiệu làm đẹp số liệu"


# Textbook thresholds, fixed before any study. Do not tune them to make a
# backtest look better -- that turns an audit into a curve fit.
MIN_CFO_TO_NI = 0.5
MAX_ACCRUALS = 0.10
MAX_GROWTH_GAP = 0.20
MAX_FLAG_FSCORE = 3
MIN_ALTMAN_Z = 1.1
MAX_DEBT_TO_EQUITY = 2.0
MIN_INTEREST_COVER = 1.5
MAX_BENEISH_M = -1.78
MAX_REVISION_CHANGE = 0.05

_MSG_MISSING = "Thiếu số liệu."
_MSG_NO_HISTORY = "Chưa đủ số liệu cùng kỳ năm trước."


@dataclass
class Check:
    """One auditor test as shown to the user."""

    id: str
    group: Group
    label: str
    tooltip: str
    status: Status = Status.NO_DATA
    value: Optional[float] = None
    detail: str = ""

    def _missing(self, detail: str) -> "Check":
        self.status, self.detail = Status.NO_DATA, detail
        return self

    def _judged(self, flag: bool, v: float, detail: str) -> "Check":
        if _bad(v):
            return self._missing(_MSG_MISSING)
        self.status = Status.FLAG if flag else Status.PASS
        self.value, self.detail = float(v), detail
        return self


def _check_cfo_vs_ni(qs: List[Quarter], i: int) -> Check:
    c = Check(
        "cfo_ni",
        Group.EARNINGS,
        "Tiền thật so với lãi",
        "Dòng tiền từ kinh doanh 4 quý gần nhất chia lãi ròng 4 quý. Dưới 0,5 nghĩa là lãi trên giấy nhiều hơn tiền thực thu về.",
    )
    ni, cfo = _ttm(qs, i, NET_INCOME), _ttm(qs, i, CFO)
    if ni is None or cfo is None:
        return c._missing("Thiếu số liệu 4 quý gần nhất.")
    if ni <= 0:
        return c._missing("Công ty đang lỗ — tỷ lệ này không có ý nghĩa.")
    r = cfo / ni
    return c._judged(
        r < MIN_CFO_TO_NI,
        r,
        "Mỗi 1 đồng lãi thu về " + _vn_num(r, 2) + " đồng tiền mặt.",
    )


def _check_accruals(qs: List[Quarter], i: int) -> Check:
    c = Check(
        "accruals",
        Group.EARNINGS,
        "Lãi dồn tích",
        "(Lãi ròng − dòng tiền kinh doanh) chia tổng tài sản bình quân (chỉ số Sloan). Trên 10% là lãi dựa nhiều vào bút toán kế toán hơn là tiền.",
    )
    j = _back(qs, i, 4)
    if j < 0:
        return c._missing(_MSG_NO_HISTORY)
    ni, cfo = _ttm(qs, i, NET_INCOME), _ttm(qs, i, CFO)
    ta, ta0 = qs[i].get(TOTAL_ASSETS), qs[j].get(TOTAL_ASSETS)
    if ni is None or cfo is None or ta is None or ta0 is None or ta + ta0 <= 0:
        return c._missing(_MSG_MISSING)
    a = (ni - cfo) / ((ta + ta0) / 2)
    return c._judged(
        a > MAX_ACCRUALS,
        a,
        "Lãi dồn tích bằng " + _vn_num(a * 100, 1) + "% tổng tài sản.",
    )


def _check_growth_gap(
    qs: List[Quarter],
    i: int,
    c: Check,
    bal: ItemKey,
    flow: ItemKey,
    bal_name: str,
    flow_name: str,
) -> Check:
    """Flag a balance growing much faster than the flow it should track
    (receivables vs sales, inventory vs cost of goods sold)."""
    j = _back(qs, i, 4)
    if j < 0:
        return c._missing(_MSG_NO_HISTORY)
    b1, b0 = qs[i].get(bal), qs[j].get(bal)
    f1, f0 = _ttm(qs, i, flow), _ttm(qs, j, flow)
    if b1 is None or b0 is None or f1 is None or f0 is None:
        return c._missing(_MSG_MISSING)
    gb, gf = _growth(b1, b0), _growth(f1, f0)
    if gb is None or gf is None:
        return c._missing("Số liệu cùng kỳ năm trước bằng 0.")
    gap = gb - gf
    return c._judged(
        gap > MAX_GROWTH_GAP,
        gap,
        f"{bal_name} {_change(gb)}, {flow_name} {_change(gf)} so với cùng kỳ.",
    )


def _check_receivables(qs: List[Quarter], i: int) -> Check:
    c = Check(
        "receivables",
        Group.EARNINGS,
        "Phải thu so với doanh thu",
        "Phải thu khách hàng tăng nhanh hơn doanh thu quá 20 điểm % có thể là bán chịu để đẩy doanh thu.",
    )
    return _check_growth_gap(qs, i, c, RECEIVABLES, REVENUE, "Phải thu", "doanh thu")


def _check_inventory(qs: List[Quarter], i: int) -> Check:
    c = Check(
        "inventory",
        Group.EARNINGS,
        "Tồn kho so với giá vốn",
        "Tồn kho tăng nhanh hơn giá vốn hàng bán quá 20 điểm % có thể là hàng bán chậm.",
    )
    return _check_growth_gap(qs, i, c, INVENTORY, COGS, "Tồn kho", "giá vốn")


def _check_fscore(qs: List[Quarter], i: int) -> Check:
    c = Check(
        "fscore",
        Group.HEALTH,
        "Điểm sức khỏe (0-9)",
        "Piotroski F-score: 9 câu hỏi có/không về lãi, dòng tiền, nợ, thanh khoản và hiệu quả so với năm trước. 3 điểm trở xuống là yếu.",
    )
    s = piotroski(qs, i)
    if s is None:
        return c._missing(_MSG_NO_HISTORY)
    return c._judged(s <= MAX_FLAG_FSCORE, float(s), f"{s}/9 điểm.")


def _check_altman(qs: List[Quarter], i: int) -> Check:
    c = Check(
        "altman",
        Group.HEALTH,
        "Nguy cơ kiệt quệ tài chính",
        "Altman Z″: kết hợp vốn lưu động, lãi giữ lại, lợi nhuận và vốn chủ trên tổng tài sản. Dưới 1,1 là vùng nguy hiểm.",
    )
    z = altman_z(qs, i)
    if z is None:
        return c._missing(_MSG_MISSING)
    zone = "an toàn"
    if z < MIN_ALTMAN_Z:
        zone = "nguy hiểm"
    elif z < 2.6:
        zone = "cần chú ý"
    return c._judged(
        z < MIN_ALTMAN_Z, z, "Z″ = " + _vn_num(z, 2) + " — vùng " + zone + "."
    )


def _check_debt_to_equity(qs: List[Quarter], i: int) -> Check:
    c = Check(
        "debt_equity",
        Group.HEALTH,
        "Nợ vay so với vốn chủ",
        "Tổng vay ngắn hạn và dài hạn chia vốn chủ sở hữu. Trên 2 lần là vay nhiều.",
    )
    eq = qs[i].get(EQUITY)
    if eq is None:
        return c._missing(_MSG_MISSING)
    sd = qs[i].items.get(SHORT_DEBT, 0.0)
    ld = qs[i].items.get(LONG_DEBT, 0.0)
    if eq <= 0:
        c.status, c.detail = Status.FLAG, "Vốn chủ sở hữu âm — lỗ đã ăn hết vốn."
        return c
    r = (sd + ld) / eq
    return c._judged(
        r > MAX_DEBT_TO_EQUITY, r, "Nợ vay bằng " + _vn_num(r, 2) + " lần vốn chủ."
    )


def _check_interest_cover(qs: List[Quarter], i: int) -> Check:
    c = Check(
        "interest_cover",
        Group.HEALTH,
        "Khả năng trả lãi vay",
        "Lợi nhuận trước lãi vay và thuế 4 quý chia tiền lãi vay 4 quý. Dưới 1,5 lần là trả lãi khó khăn.",
    )
    pbt = _ttm(qs, i, PRETAX_INCOME)
    interest = _ttm_or_zero(qs, i, INTEREST_EXP)
    if pbt is None or interest is None:
        return c._missing(_MSG_MISSING)
    if interest <= 0:
        # No interest line is only "no debt" when the balance sheet agrees.
        sd = qs[i].items.get(SHORT_DEBT, 0.0)
        ld = qs[i].items.get(LONG_DEBT, 0.0)
        if sd + ld > 0:
            return c._missing(_MSG_MISSING)
        c.status, c.detail = Status.PASS, "Không có chi phí lãi vay."
        return c
    cover = (pbt + interest) / interest
    return c._judged(
        cover < MIN_INTEREST_COVER,
        cover,
        "Lợi nhuận trước lãi vay gấp " + _vn_num(cover, 1) + " lần tiền lãi.",
    )


def _check_beneish(qs: List[Quarter], i: int) -> Check:
    c = Check(
        "beneish",
        Group.MANIPULATION,
        "Dấu hiệu xào nấu số liệu",
        "Beneish M-score: 8 chỉ số về phải thu, biên lãi, tài sản, tăng trưởng, khấu hao, chi phí, nợ và lãi dồn tích. Trên −1,78 là giống mẫu các công ty từng làm đẹp báo cáo.",
    )
    m = beneish_m(qs, i)
    if m is None:
        return c._missing(_MSG_NO_HISTORY)
    detail = "Không giống mẫu làm đẹp báo cáo."
    if m > MAX_BENEISH_M:
        detail = "Giống mẫu các công ty từng làm đẹp báo cáo — cần đọc kỹ thuyết minh."
    return c._judged(m > MAX_BENEISH_M, m, "M = " + _vn_num(m, 2) + ". " + detail)


_CORE_ITEMS = {
    REVENUE: "Doanh thu",
    NET_INCOME: "Lãi ròng",
    CFO: "Dòng tiền kinh doanh",
    EQUITY: "Vốn chủ sở hữu",
}


def _years_before(d: date, years: int) -> date:
    """d minus whole years; Feb 29 rolls forward to Mar 1 (Go AddDate)."""
    try:
        return d.replace(year=d.year - years)
    except ValueError:
        return date(d.year - years, 3, 1)


def _check_revisions(c: Company, i: int) -> Check:
    ch = Check(
        "revisions",
        Group.MANIPULATION,
        "Số liệu bị sửa sau khi công bố",
        "Doanh thu, lãi, dòng tiền hay vốn chủ của 2 năm gần nhất bị thay đổi hơn 5% sau lần công bố đầu tiên.",
    )
    if i < 0 or i >= len(c.quarters):
        return ch._missing(_MSG_MISSING)
    cutoff = _years_before(c.quarters[i].fiscal_date, 2)
    worst: Optional[Revision] = None
    worst_change = 0.0
    for r in c.revisions:
        if r.key not in _CORE_ITEMS or r.fiscal_date < cutoff:
            continue
        if r.old == 0 and r.new == 0:
            continue
        if r.old == 0:
            chg = 1.0  # a value appearing from nothing counts as a 100% change
        else:
            chg = abs(r.new - r.old) / abs(r.old)
        if chg > worst_change:
            worst, worst_change = r, chg
    if worst is not None and worst_change > MAX_REVISION_CHANGE:
        return ch._judged(
            True,
            worst_change,
            "{} {} bị sửa {}% (ghi nhận {}).".format(
                _CORE_ITEMS[worst.key],
                quarter_label(worst.fiscal_date),
                _vn_num(worst_change * 100, 0),
                _fmt_date(worst.seen_at),
            ),
        )
    # The data source keeps no history: "no revisions seen" is evidence only if
    # we were already watching when the latest quarter was published.
    since = c.revisions_tracked_since
    if since is None or since > c.quarters[i].known_at:
        label = "gần đây" if since is None else _fmt_date(since)
        return ch._missing(
            "Mới theo dõi từ "
            + label
            + " — chưa đủ thời gian để biết số liệu có bị sửa hay không."
        )
    return ch._judged(
        False,
        worst_change,
        "Không thấy số liệu chính bị sửa đáng kể từ " + _fmt_date(since) + ".",
    )


# ---------------------------------------------------------------------------
# Verdict
# ---------------------------------------------------------------------------


class Verdict(str, Enum):
    """The one-line conclusion."""

    HEALTHY = "HEALTHY"
    WATCH = "WATCH"
    RISK = "RISK"
    NOT_ENOUGH_DATA = "NOT_ENOUGH_DATA"
    UNSUPPORTED = "UNSUPPORTED"


MIN_CHECKS_WITH_DATA = 7


@dataclass
class Scorecard:
    """Full audit of one company as of its latest known quarter."""

    ticker: str
    form: Form
    quarter: Optional[date] = None
    quarter_label: str = ""
    known_at: Optional[date] = None
    checks: List[Check] = field(default_factory=list)
    fscore: Optional[int] = None
    flags: int = 0
    with_data: int = 0
    verdict: Verdict = Verdict.NOT_ENOUGH_DATA
    verdict_text: str = ""


def _decide(flags: int, with_data: int, severe: bool) -> Verdict:
    """Verdict ordering; the first match wins."""
    if flags >= 3 or severe:
        return Verdict.RISK
    if with_data < MIN_CHECKS_WITH_DATA:
        return Verdict.NOT_ENOUGH_DATA
    if flags >= 1:
        return Verdict.WATCH
    return Verdict.HEALTHY


def run(c: Company) -> Scorecard:
    """Audit the latest quarter in ``c``. Pass ``c.as_of(t)`` to audit as of a past date."""
    sc = Scorecard(ticker=c.ticker, form=c.form)
    if c.form != Form.NON_FINANCE:
        sc.verdict = Verdict.UNSUPPORTED
        sc.verdict_text = "Chưa đánh giá — mẫu báo cáo của ngân hàng, chứng khoán, bảo hiểm chưa được hỗ trợ."
        return sc
    i = len(c.quarters) - 1
    if i < 0:
        sc.verdict = Verdict.NOT_ENOUGH_DATA
        sc.verdict_text = "Chưa có báo cáo tài chính để đánh giá."
        return sc
    qs = c.quarters
    sc.quarter, sc.quarter_label, sc.known_at = (
        qs[i].fiscal_date,
        quarter_label(qs[i].fiscal_date),
        qs[i].known_at,
    )
    sc.checks = [
        _check_cfo_vs_ni(qs, i),
        _check_accruals(qs, i),
        _check_receivables(qs, i),
        _check_inventory(qs, i),
        _check_fscore(qs, i),
        _check_altman(qs, i),
        _check_debt_to_equity(qs, i),
        _check_interest_cover(qs, i),
        _check_beneish(qs, i),
        _check_revisions(c, i),
    ]
    severe = False
    for ch in sc.checks:
        if ch.status != Status.NO_DATA:
            sc.with_data += 1
        if ch.status == Status.FLAG:
            sc.flags += 1
            if ch.id in ("beneish", "revisions"):
                severe = True
        if ch.id == "fscore" and ch.value is not None:
            sc.fscore = int(ch.value)
    sc.verdict = _decide(sc.flags, sc.with_data, severe)
    if sc.verdict == Verdict.RISK:
        sc.verdict_text = f"Báo cáo có dấu hiệu rủi ro ({sc.flags} cờ đỏ) — đọc kỹ trước khi giữ dài hạn."
    elif sc.verdict == Verdict.NOT_ENOUGH_DATA:
        sc.verdict_text = f"Chưa đủ dữ liệu để kết luận ({sc.with_data}/{len(sc.checks)} bài kiểm tra có số liệu)."
    elif sc.verdict == Verdict.WATCH:
        sc.verdict_text = f"Báo cáo nhìn chung ổn, có {sc.flags} điểm cần theo dõi."
    else:
        sc.verdict_text = "Báo cáo cho thấy công ty khỏe — đây chưa phải tín hiệu mua."
    return sc


# ---------------------------------------------------------------------------
# Price vs report
# ---------------------------------------------------------------------------


class MoveLabel(str, Enum):
    """Whether the price followed a report. Explains what already happened --
    never a forecast."""

    WITH = "WITH"
    AGAINST = "AGAINST"
    NOT_YET = "NOT_YET"


# An excess return inside +/-2% is noise, not a reaction.
MOVE_THRESHOLD = 0.02


@dataclass
class PriceMove:
    """One report's profit change compared with the price after it."""

    quarter: date
    quarter_label: str
    known_at: date
    end: date
    profit_change: float
    excess_return: float
    label: MoveLabel = MoveLabel.NOT_YET
    text: str = ""
    profit_growth: Optional[float] = None


def _civil(t) -> date:
    """t's own calendar date, so closes stamped in different zones for the same
    day compare and key equal."""
    if isinstance(t, datetime):  # includes pd.Timestamp
        return t.date()
    if isinstance(t, date):
        return t
    return pd.Timestamp(t).date()


def _closes(s: pd.Series) -> Tuple[List[date], List[float]]:
    return [_civil(d) for d in s.index], [float(v) for v in s.to_numpy()]


def _period_bounds(
    dates: List[date], values: List[float], start: date, end: date
) -> Optional[Tuple[int, int]]:
    """Indexes of the first close on/after start and the last close on/before
    end (calendar dates). Dates must be ascending."""
    a = bisect.bisect_left(dates, start)
    b = bisect.bisect_right(dates, end) - 1
    if a >= len(dates) or b < 0 or b < a or values[a] <= 0:
        return None
    return a, b


def _classify_move(profit_change: float, excess: float) -> MoveLabel:
    if profit_change == 0 or abs(excess) <= MOVE_THRESHOLD:
        return MoveLabel.NOT_YET
    if (profit_change > 0) == (excess > 0):
        return MoveLabel.WITH
    return MoveLabel.AGAINST


_VERDICT_TEXT = {
    MoveLabel.WITH: "giá đi cùng báo cáo",
    MoveLabel.AGAINST: "giá đi ngược báo cáo",
    MoveLabel.NOT_YET: "giá chưa phản ánh",
}


def _move_text(m: PriceMove) -> str:
    if m.profit_change < 0:
        profit = "lãi giảm"
    elif m.profit_change == 0:
        profit = "lãi đi ngang"
    else:
        profit = "lãi tăng"
    if m.profit_growth is not None:
        profit += " " + _vn_num(abs(m.profit_growth) * 100, 0) + "%"
    pct = _vn_num(abs(m.excess_return) * 100, 1)
    price = "kém hơn" if m.excess_return < 0 else "tốt hơn"
    flat = _round_half_away(abs(m.excess_return) * 1000) == 0  # rounds to 0,0%
    verdict = _VERDICT_TEXT[m.label]
    if flat:
        return f"{m.quarter_label}: {profit} so với cùng kỳ; giá ngang rổ VN100 sau công bố — {verdict}."
    return f"{m.quarter_label}: {profit} so với cùng kỳ; giá {price} rổ VN100 {pct}% sau công bố — {verdict}."


def price_vs_report(
    c: Company, stock: pd.Series, bench: pd.Series, now: date, n: int
) -> List[PriceMove]:
    """Up to ``n`` of the latest reports, newest first.

    For each: quarterly net profit vs the same quarter a year earlier, against
    the stock's return minus the benchmark's from the day the report became
    public to the day the next one did (or ``now``). ``bench`` should be the
    equal-weight VN100 index (the text says "rổ VN100"; see
    :func:`equal_weight_index`). ``stock`` and ``bench`` are closes indexed by
    date, ascending.
    """
    now = _civil(now)
    sd, sv = _closes(stock)
    bd, bv = _closes(bench)
    out: List[PriceMove] = []
    qs = c.quarters
    for i in range(len(qs) - 1, -1, -1):
        if len(out) >= n:
            break
        j = _back(qs, i, 4)
        if j < 0:
            continue
        ni, ni0 = qs[i].get(NET_INCOME), qs[j].get(NET_INCOME)
        start = qs[i].known_at
        if ni is None or ni0 is None or start > now or _bad(ni - ni0):
            continue
        end = now
        if i + 1 < len(qs):
            k = qs[i + 1].known_at
            if not k > now:
                end = k
        # Stock leg first; the benchmark is measured over the same two dates so a
        # suspended stock is not compared with a window of different length.
        sb = _period_bounds(sd, sv, start, end)
        if sb is None:
            continue
        a, b = sb
        sr = sv[b] / sv[a] - 1
        # The benchmark must have closes on exactly the stock's first and last
        # dates; a nearby day would compare windows of different length.
        bb_ = _period_bounds(bd, bv, sd[a], sd[b])
        if bb_ is None or bd[bb_[0]] != sd[a] or bd[bb_[1]] != sd[b]:
            continue
        br = bv[bb_[1]] / bv[bb_[0]] - 1
        if _bad(sr) or _bad(br) or _bad(sr - br):
            continue
        m = PriceMove(
            quarter=qs[i].fiscal_date,
            quarter_label=quarter_label(qs[i].fiscal_date),
            known_at=start,
            end=end,
            profit_change=ni - ni0,
            excess_return=sr - br,
        )
        g = _growth(ni, ni0)
        if g is not None and not _bad(g):
            m.profit_growth = g
        m.label = _classify_move(m.profit_change, m.excess_return)
        m.text = _move_text(m)
        out.append(m)
    return out


def equal_weight_index(series: Mapping[str, pd.Series], min_n: int) -> pd.Series:
    """Daily equal-weight index (level 1 on the first emitted date).

    Each day's change is the mean return of tickers with a close on both that
    day and the previous emitted day. A day averaged over fewer than ``min_n``
    tickers produces no point (the level carries on from the last emitted
    point), and the first day is emitted only when at least ``min_n`` tickers
    have a close, so a thin day can never anchor a comparison.

    ``series`` maps ticker -> closes indexed by date. Returns levels indexed by
    a naive ``DatetimeIndex`` (one point per calendar day).
    """
    by_date: Dict[date, Dict[str, float]] = {}
    for ticker, s in series.items():
        for d, v in zip(*_closes(s)):
            if v <= 0:
                continue
            by_date.setdefault(d, {})[ticker] = v
    out_dates: List[date] = []
    out_vals: List[float] = []
    level = 1.0
    prev: Optional[Dict[str, float]] = None
    for d in sorted(by_date):
        cur = by_date[d]
        if prev is None:
            if len(cur) >= min_n:
                out_dates.append(d)
                out_vals.append(level)
                prev = cur
            continue
        rets = [v / prev[t] - 1 for t, v in cur.items() if t in prev]
        if not rets or len(rets) < min_n:
            continue
        level *= 1 + sum(rets) / len(rets)
        out_dates.append(d)
        out_vals.append(level)
        prev = cur
    return pd.Series(
        out_vals, index=pd.DatetimeIndex(pd.to_datetime(out_dates)), dtype=float
    )


__all__ = [
    "ItemKey",
    "Form",
    "form_of",
    "known_at",
    "Quarter",
    "Revision",
    "Company",
    "quarter_label",
    "piotroski",
    "altman_z",
    "beneish_m",
    "Status",
    "Group",
    "Check",
    "Verdict",
    "Scorecard",
    "run",
    "MoveLabel",
    "PriceMove",
    "price_vs_report",
    "equal_weight_index",
    "TOTAL_ASSETS",
    "CURRENT_ASSETS",
    "RECEIVABLES",
    "INVENTORY",
    "FIXED_ASSETS",
    "LIABILITIES",
    "CURRENT_LIAB",
    "SHORT_DEBT",
    "LONG_DEBT",
    "EQUITY",
    "CONTRIBUTED_CAP",
    "RETAINED_EARNINGS",
    "REVENUE",
    "COGS",
    "GROSS_PROFIT",
    "SELLING_EXP",
    "ADMIN_EXP",
    "INTEREST_EXP",
    "PRETAX_INCOME",
    "NET_INCOME",
    "CFO",
    "DEPRECIATION",
]
