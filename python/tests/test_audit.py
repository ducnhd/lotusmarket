import os

os.environ["LOTUSMARKET_QUIET"] = "1"

import calendar
import math
from datetime import date, datetime, timedelta, timezone

import pandas as pd
import pytest

from lotusmarket import audit
from lotusmarket.audit import (
    ADMIN_EXP,
    CFO,
    COGS,
    CONTRIBUTED_CAP,
    CURRENT_ASSETS,
    CURRENT_LIAB,
    DEPRECIATION,
    EQUITY,
    FIXED_ASSETS,
    GROSS_PROFIT,
    INTEREST_EXP,
    INVENTORY,
    LIABILITIES,
    LONG_DEBT,
    NET_INCOME,
    PRETAX_INCOME,
    RECEIVABLES,
    RETAINED_EARNINGS,
    REVENUE,
    SELLING_EXP,
    SHORT_DEBT,
    TOTAL_ASSETS,
    Check,
    Company,
    Form,
    Group,
    MoveLabel,
    PriceMove,
    Quarter,
    Revision,
    Status,
    Verdict,
)


# --- fixtures -------------------------------------------------------------


def near(a, b):
    return abs(a - b) < 1e-4


def qend(y, m):
    """Last day of month m in year y (m may overflow either way)."""
    y, m0 = divmod(y * 12 + m - 1, 12)
    return date(y, m0 + 1, calendar.monthrange(y, m0 + 1)[1])


def flat_items():
    """A healthy, unchanging non-finance company (one quarter's numbers)."""
    return {
        TOTAL_ASSETS: 1000,
        CURRENT_ASSETS: 400,
        RECEIVABLES: 50,
        INVENTORY: 100,
        FIXED_ASSETS: 400,
        LIABILITIES: 400,
        CURRENT_LIAB: 200,
        SHORT_DEBT: 100,
        LONG_DEBT: 100,
        EQUITY: 600,
        CONTRIBUTED_CAP: 300,
        RETAINED_EARNINGS: 200,
        REVENUE: 250,
        COGS: 175,
        GROSS_PROFIT: 75,
        SELLING_EXP: 10,
        ADMIN_EXP: 15,
        INTEREST_EXP: 5,
        PRETAX_INCOME: 45,
        NET_INCOME: 36,
        CFO: 40,
        DEPRECIATION: 10,
    }


def series(n, mod=None):
    """n consecutive quarters ending 2025-12-31; mod(k, items) edits quarter k (0 = oldest)."""
    qs = []
    for k in range(n):
        fd = qend(2025, 12 - 3 * (n - 1 - k))
        it = flat_items()
        if mod is not None:
            mod(k, it)
        qs.append(
            Quarter(fiscal_date=fd, items=it, created_date=fd + timedelta(days=30))
        )
    return qs


def at(k, **vals):
    """mod that sets vals on quarter k only."""

    def mod(i, it):
        if i == k:
            for name, v in vals.items():
                it[getattr(audit, name)] = v

    return mod


def daily_closes(start, end, switch_at, v1, v2):
    """One close per day: v1 before switch_at, v2 from it on."""
    idx, vals = [], []
    d = start
    while d <= end:
        idx.append(d)
        vals.append(v1 if d < switch_at else v2)
        d += timedelta(days=1)
    return pd.Series(vals, index=pd.to_datetime(idx))


# --- model ----------------------------------------------------------------


@pytest.mark.parametrize(
    "created,lag",
    [
        (28, 28),  # real publication date
        (date(2019, 12, 1), 45),  # backfill date years earlier
        (None, 45),  # missing
        (-1, 45),  # before quarter end
        (120, 120),  # exactly 120 days
    ],
)
def test_known_at(created, lag):
    fiscal = qend(2025, 6)
    if isinstance(created, int):
        created = fiscal + timedelta(days=created)
    assert audit.known_at(fiscal, created) == fiscal + timedelta(days=lag)


@pytest.mark.parametrize(
    "mt,want",
    [
        (1, Form.NON_FINANCE),
        (3, Form.NON_FINANCE),
        (91, Form.SECURITIES),
        (101, Form.BANK),
        (104, Form.BANK),
        (411, Form.INSURANCE),
        (7, Form.UNKNOWN),
        (1100, Form.UNKNOWN),
        (89, Form.SECURITIES),
        (90, Form.SECURITIES),
        (92, Form.SECURITIES),
        (201, Form.SECURITIES),
        (202, Form.SECURITIES),
        (203, Form.SECURITIES),
        (211, Form.SECURITIES),
        (221, Form.SECURITIES),
        (200, Form.UNKNOWN),
        (204, Form.UNKNOWN),
    ],
)
def test_form_of(mt, want):
    assert audit.form_of(mt) == want


def test_ttm_and_back():
    qs = series(8)
    assert audit._ttm(qs, 7, NET_INCOME) == 144
    assert audit._ttm(qs, 2, NET_INCOME) is None  # only 3 quarters
    assert audit._back(qs, 7, 4) == 3
    gap = qs[:6] + [qs[7]]  # drop 2025-09-30
    assert audit._ttm(gap, 6, NET_INCOME) is None
    assert audit._back(gap, 6, 4) == -1


def test_as_of():
    c = Company(ticker="X", form=Form.NON_FINANCE, quarters=series(4))
    # Quarter 3 (2025-12-31) is known 2026-01-30; asking on 2026-01-29 must hide it.
    got = c.as_of(date(2026, 1, 29))
    assert len(got.quarters) == 3
    assert len(c.quarters) == 4


def test_as_of_unwinds_later_restatements():
    qs = series(4)  # index 2 = 2025-09-30, NI 36 (restated value)
    c = Company(
        ticker="X",
        form=Form.NON_FINANCE,
        quarters=qs,
        revisions=[
            Revision(
                qs[2].fiscal_date, NET_INCOME, old=30, new=36, seen_at=date(2026, 2, 10)
            )
        ],
    )
    assert c.as_of(date(2026, 2, 1)).quarters[2].get(NET_INCOME) == 30
    assert c.quarters[2].get(NET_INCOME) == 36  # receiver unchanged
    assert c.as_of(date(2026, 3, 1)).quarters[2].get(NET_INCOME) == 36
    # Chained revisions unwind to the earliest value.
    c.revisions = [
        Revision(
            qs[2].fiscal_date, NET_INCOME, old=30, new=33, seen_at=date(2026, 2, 5)
        ),
        Revision(
            qs[2].fiscal_date, NET_INCOME, old=33, new=36, seen_at=date(2026, 2, 10)
        ),
    ]
    assert c.as_of(date(2026, 2, 1)).quarters[2].get(NET_INCOME) == 30


# --- scores ---------------------------------------------------------------


def test_piotroski_flat():
    assert audit.piotroski(series(8), 7) == 5


def test_piotroski_improving():
    # Last four quarters: more profit, cash, margin, sales on the same assets,
    # higher current ratio -> all nine tests pass.
    def mod(k, it):
        if k >= 4:
            it.update(
                {
                    NET_INCOME: 50,
                    CFO: 60,
                    REVENUE: 300,
                    GROSS_PROFIT: 120,
                    CURRENT_ASSETS: 450,
                }
            )

    assert audit.piotroski(series(8, mod), 7) == 9


def test_piotroski_needs_eight_quarters():
    assert audit.piotroski(series(7), 6) is None


def test_altman_flat():
    assert near(audit.altman_z(series(4), 3), 4.883)


def test_beneish_flat_and_manipulated():
    assert near(audit.beneish_m(series(8), 7), -2.554864)
    assert near(audit.beneish_m(series(8, at(7, RECEIVABLES=150)), 7), -0.714864)


@pytest.mark.parametrize(
    "name,mod",
    [
        (
            "negative current gross margin",
            lambda k, it: it.update({COGS: 260}) if k >= 4 else None,
        ),
        (
            "negative prior gross margin",
            lambda k, it: it.update({COGS: 260}) if k <= 3 else None,
        ),
        ("zero prior receivables", at(3, RECEIVABLES=0)),
    ],
)
def test_beneish_undefined(name, mod):
    assert audit.beneish_m(series(8, mod), 7) is None, name


# --- checks ---------------------------------------------------------------

ALL_NINE = [
    audit._check_cfo_vs_ni,
    audit._check_accruals,
    audit._check_receivables,
    audit._check_inventory,
    audit._check_fscore,
    audit._check_altman,
    audit._check_debt_to_equity,
    audit._check_interest_cover,
    audit._check_beneish,
]


def test_checks_flat_all_pass():
    qs = series(8)
    for fn in ALL_NINE:
        c = fn(qs, 7)
        assert c.status == Status.PASS, (c.id, c.detail)


def _all_quarters(**vals):
    def mod(k, it):
        for name, v in vals.items():
            it[getattr(audit, name)] = v

    return mod


def _weak(k, it):
    if k >= 4:
        it.update({NET_INCOME: -10, CFO: -20, CONTRIBUTED_CAP: 400})


@pytest.mark.parametrize(
    "name,mod,fn",
    [
        ("cash far below profit", at(7, CFO=-100), audit._check_cfo_vs_ni),
        ("accruals above 10%", at(7, CFO=-100), audit._check_accruals),
        ("receivables outgrow sales", at(7, RECEIVABLES=80), audit._check_receivables),
        ("inventory outgrows COGS", at(7, INVENTORY=130), audit._check_inventory),
        ("debt 4x equity", at(7, EQUITY=50), audit._check_debt_to_equity),
        ("negative equity", at(7, EQUITY=-10), audit._check_debt_to_equity),
        (
            "interest barely covered",
            _all_quarters(INTEREST_EXP=30, PRETAX_INCOME=5),
            audit._check_interest_cover,
        ),
        (
            "distress zone",
            _all_quarters(
                CURRENT_ASSETS=150,
                RETAINED_EARNINGS=-300,
                PRETAX_INCOME=0,
                EQUITY=100,
                LIABILITIES=900,
            ),
            audit._check_altman,
        ),
        ("weak F-score", _weak, audit._check_fscore),
        ("manipulation pattern", at(7, RECEIVABLES=150), audit._check_beneish),
    ],
)
def test_checks_flag(name, mod, fn):
    got = fn(series(8, mod), 7)
    assert got.status == Status.FLAG, (name, got.id, got.detail)


def test_checks_no_data():
    qs = series(4)  # no year-ago quarter
    for fn in (
        audit._check_accruals,
        audit._check_receivables,
        audit._check_inventory,
        audit._check_fscore,
        audit._check_beneish,
    ):
        assert fn(qs, 3).status == Status.NO_DATA
    loss = series(4, _all_quarters(NET_INCOME=-5))
    assert audit._check_cfo_vs_ni(loss, 3).status == Status.NO_DATA


def test_interest_cover_no_debt_passes():
    def mod(k, it):
        for key in (INTEREST_EXP, SHORT_DEBT, LONG_DEBT):
            del it[key]

    assert audit._check_interest_cover(series(4, mod), 3).status == Status.PASS


def test_interest_cover_debt_but_no_interest_line():
    qs = series(4, lambda k, it: it.pop(INTEREST_EXP))
    assert audit._check_interest_cover(qs, 3).status == Status.NO_DATA


def test_judged_nan_is_no_data():
    c = Check("x", Group.HEALTH, "x", "x")._judged(True, math.nan, "d")
    assert c.status == Status.NO_DATA and c.value is None
    assert (
        Check("x", Group.HEALTH, "x", "x")._judged(False, math.inf, "d").status
        == Status.NO_DATA
    )


def test_revision_from_zero_flags():
    qs = series(8)
    c = Company(
        ticker="X",
        form=Form.NON_FINANCE,
        quarters=qs,
        revisions_tracked_since=date(2025, 1, 1),
        revisions=[Revision(qs[6].fiscal_date, CFO, old=0, new=40)],
    )
    assert audit._check_revisions(c, 7).status == Status.FLAG


def test_revision_check():
    qs = series(8)
    c = Company(
        ticker="X",
        form=Form.NON_FINANCE,
        quarters=qs,
        revisions_tracked_since=date(2025, 1, 1),
    )
    assert audit._check_revisions(c, 7).status == Status.PASS  # no revisions
    c.revisions = [
        Revision(
            qs[6].fiscal_date, NET_INCOME, old=36, new=30, seen_at=date(2025, 11, 20)
        )
    ]
    assert audit._check_revisions(c, 7).status == Status.FLAG  # NI cut 17%
    c.revisions = [Revision(qs[6].fiscal_date, INVENTORY, old=100, new=50)]
    assert audit._check_revisions(c, 7).status == Status.PASS  # non-core
    c.revisions = [Revision(qs[6].fiscal_date, REVENUE, old=250, new=255)]
    assert audit._check_revisions(c, 7).status == Status.PASS  # 2% revenue revision

    # Tracking that does not cover the latest publication is no evidence.
    c.revisions = []
    c.revisions_tracked_since = None
    assert audit._check_revisions(c, 7).status == Status.NO_DATA
    c.revisions_tracked_since = date(2026, 2, 15)  # after 2026-01-30
    assert audit._check_revisions(c, 7).status == Status.NO_DATA
    # A real revision still flags regardless of tracking start.
    c.revisions = [
        Revision(
            qs[6].fiscal_date, NET_INCOME, old=36, new=30, seen_at=date(2026, 3, 1)
        )
    ]
    assert audit._check_revisions(c, 7).status == Status.FLAG


# --- format ---------------------------------------------------------------


@pytest.mark.parametrize(
    "v,dec,want",
    [
        (1.0675, 2, "1,07"),
        (-0.007 * 100, 1, "−0,7"),
        (3.05, 2, "3,05"),
        (0, 0, "0"),
        (-5, 0, "−5"),
        (-2.26, 2, "−2,26"),
    ],
)
def test_vn_num(v, dec, want):
    assert audit._vn_num(v, dec) == want


def test_change():
    assert audit._change(0.12) == "tăng 12%"
    assert audit._change(-0.05) == "giảm 5%"
    assert audit._change(0) == "đi ngang"


def test_change_rounds_to_flat():
    assert audit._change(-0.004) == "đi ngang"


def test_growth_gap_detail_says_giam():
    # Receivables were 200 a year ago and are 50 now while revenue is flat.
    qs = series(8, lambda k, it: it.update({RECEIVABLES: 200}) if k < 4 else None)
    got = audit._check_receivables(qs, 7)
    assert got.detail == "Phải thu giảm 75%, doanh thu đi ngang so với cùng kỳ."


def test_move_text_tiny_excess_return():
    m = PriceMove(
        quarter=date(2025, 12, 31),
        quarter_label="Q4/2025",
        known_at=date(2026, 1, 30),
        end=date(2026, 3, 1),
        profit_change=10,
        excess_return=0.0004,
        label=MoveLabel.NOT_YET,
        profit_growth=0.2,
    )
    got = audit._move_text(m)
    assert "giá ngang rổ VN100" in got and "0,0%" not in got
    m.excess_return = -0.05
    assert "kém hơn rổ VN100 5,0%" in audit._move_text(m)


# --- price vs report ------------------------------------------------------

NOW = date(2026, 3, 1)
FROM = date(2024, 1, 1)
KNOWN = date(2026, 1, 30)  # 2025-12-31 + 30 days


def _company(ni_last=None):
    mod = at(7, NET_INCOME=ni_last) if ni_last is not None else None
    return Company(form=Form.NON_FINANCE, quarters=series(8, mod))


@pytest.mark.parametrize(
    "name,ni_last,price_after,want",
    [
        ("profit up, price up", 50, 110, MoveLabel.WITH),
        ("profit down, price up", 20, 110, MoveLabel.AGAINST),
        ("profit up, price flat", 50, 101, MoveLabel.NOT_YET),
    ],
)
def test_price_vs_report(name, ni_last, price_after, want):
    bench = daily_closes(FROM, NOW, NOW, 1, 1)  # flat benchmark
    stock = daily_closes(FROM, NOW, KNOWN + timedelta(days=1), 100, price_after)
    got = audit.price_vs_report(_company(ni_last), stock, bench, NOW, 1)
    assert len(got) == 1, name
    assert got[0].label == want and got[0].quarter_label == "Q4/2025" and got[0].text, (
        name
    )


def test_price_vs_report_benchmark_rises_too():
    stock = daily_closes(FROM, NOW, KNOWN + timedelta(days=1), 100, 110)
    bench = daily_closes(FROM, NOW, KNOWN + timedelta(days=1), 1, 1.2)
    got = audit.price_vs_report(_company(50), stock, bench, NOW, 1)
    assert len(got) == 1 and got[0].label == MoveLabel.AGAINST
    assert near(got[0].excess_return, 0.10 - 0.20)


def test_price_vs_report_skips_nan_profit():
    stock = daily_closes(FROM, NOW, NOW, 100, 100)
    for m in audit.price_vs_report(_company(math.nan), stock, stock, NOW, 4):
        assert m.quarter_label != "Q4/2025"


def test_price_vs_report_ends_at_next_publication():
    stock = daily_closes(FROM, NOW, NOW, 100, 100)
    got = audit.price_vs_report(_company(), stock, stock, NOW, 2)
    assert len(got) == 2
    # The older report's window ends when the newer one became public.
    assert got[1].end == got[0].known_at


def test_price_vs_report_skips_when_benchmark_lacks_stock_end_day():
    c = _company(50)
    stock = daily_closes(FROM, NOW, KNOWN + timedelta(days=1), 100, 110)
    bench = daily_closes(
        FROM, NOW - timedelta(days=1), NOW, 1, 1
    )  # no close on the stock's last day
    for m in audit.price_vs_report(c, stock, bench, NOW, 4):
        assert m.quarter_label != "Q4/2025"
    bench = daily_closes(FROM, NOW, NOW, 1, 1)
    assert len(audit.price_vs_report(c, stock, bench, NOW, 1)) == 1  # control


D0, D1, D2, D3 = date(2026, 1, 1), date(2026, 1, 2), date(2026, 1, 3), date(2026, 1, 4)


def s(pairs):
    return pd.Series([v for _, v in pairs], index=[d for d, _ in pairs])


def test_equal_weight_index():
    idx = audit.equal_weight_index(
        {
            "A": s([(D0, 100), (D1, 110), (D2, 121)]),
            "B": s([(D0, 100), (D1, 90)]),
        },
        1,
    )
    assert len(idx) == 3
    for got, want in zip(idx.to_numpy(), [1, 1, 1.1]):
        assert near(got, want)


def test_equal_weight_index_merges_timezones():
    ict = timezone(timedelta(hours=7))

    def at_ict(d):
        return datetime(d.year, d.month, d.day, tzinfo=ict)

    idx = audit.equal_weight_index(
        {
            "A": s([(D0, 100), (D1, 110), (D2, 121)]),
            "B": pd.Series([100, 90], index=pd.DatetimeIndex([at_ict(D0), at_ict(D1)])),
        },
        1,
    )
    assert len(idx) == 3  # days must merge
    for got, want in zip(idx.to_numpy(), [1, 1, 1.1]):
        assert near(got, want)


def test_equal_weight_index_min_coverage():
    idx = audit.equal_weight_index(
        {
            "A": s([(D0, 100), (D1, 110), (D2, 121), (D3, 133.1)]),
            "B": s([(D0, 100), (D2, 100), (D3, 100)]),  # missing d1
        },
        2,
    )
    # d1: only A has closes on d0 and d1 -> dropped. d2 is compared with the last
    # emitted day (d0), where both have closes: A +21%, B 0% -> +10.5%.
    assert len(idx) == 3
    assert pd.Timestamp(D1) not in idx.index
    assert near(idx.iloc[1], 1.105)
    # Day 0 needs min_n tickers too.
    thin = audit.equal_weight_index(
        {"A": s([(D0, 100), (D1, 110)]), "B": s([(D2, 100)])}, 2
    )
    assert len(thin) == 0


# --- verdict --------------------------------------------------------------


@pytest.mark.parametrize(
    "name,company,want,flags",
    [
        (
            "healthy",
            Company(form=Form.NON_FINANCE, quarters=series(8)),
            Verdict.HEALTHY,
            0,
        ),
        # CFO cut flags cfo_ni + accruals only (F-score 4, M -1.90)
        (
            "two flags",
            Company(form=Form.NON_FINANCE, quarters=series(8, at(7, CFO=-100))),
            Verdict.WATCH,
            2,
        ),
        # Beneish flag -> risk by itself
        (
            "beneish forces risk",
            Company(form=Form.NON_FINANCE, quarters=series(8, at(7, RECEIVABLES=150))),
            Verdict.RISK,
            2,
        ),
        (
            "too little history",
            Company(form=Form.NON_FINANCE, quarters=series(4)),
            Verdict.NOT_ENOUGH_DATA,
            0,
        ),
        ("no quarters", Company(form=Form.NON_FINANCE), Verdict.NOT_ENOUGH_DATA, 0),
        ("bank", Company(form=Form.BANK, quarters=series(8)), Verdict.UNSUPPORTED, 0),
    ],
)
def test_run_verdicts(name, company, want, flags):
    company.revisions_tracked_since = date(2025, 1, 1)
    sc = audit.run(company)
    assert sc.verdict == want and sc.flags == flags, (name, sc.checks)
    assert sc.verdict_text


def test_run_healthy_counts():
    sc = audit.run(
        Company(
            form=Form.NON_FINANCE,
            quarters=series(8),
            revisions_tracked_since=date(2025, 1, 1),
        )
    )
    assert len(sc.checks) == 10 and sc.with_data == 10
    assert sc.fscore == 5


def test_decide_order():
    # Risk wins over not-enough-data: a revision flag with little data is still risk.
    assert audit._decide(1, 3, True) == Verdict.RISK
    assert audit._decide(3, 10, False) == Verdict.RISK
    assert audit._decide(1, 6, False) == Verdict.NOT_ENOUGH_DATA
