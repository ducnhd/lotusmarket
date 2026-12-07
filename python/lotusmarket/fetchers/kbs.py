"""Fundamentals fetcher (no API key needed).

KBS (kbbuddywts.kbsec.com.vn) now blocks public requests (issue #1), so the
data is read from Vietcap IQ-Insight. ``kbs()`` keeps its name and return
type so existing code keeps working.
"""

from __future__ import annotations

from datetime import datetime, timezone
from typing import Any, Dict

from lotusmarket.types import KBSQuote

VCI_IQ_COMPANY_URL = "https://iq.vietcap.com.vn/api/iq-insight-service/v1/company"
_HEADERS = {"User-Agent": "Mozilla/5.0 lotusmarket", "Accept": "application/json"}


def parse_vci_fundamentals(
    ratio_json: Dict[str, Any], price_json: Dict[str, Any], ticker: str
) -> KBSQuote:
    """Build a KBSQuote from Vietcap statistics-financial + price-chart payloads."""
    ratios = ratio_json.get("data") or []
    prices = price_json.get("data") or []
    if not ratios or not prices:
        raise ValueError(f"No fundamentals data for {ticker}")

    r = max(ratios, key=lambda x: (x.get("yearReport") or 0, x.get("quarter") or 0))
    p = max(prices, key=lambda x: x.get("tradingTime") or 0)

    close = p.get("closingPrice") or 0.0
    pe = r.get("pe") or 0.0
    pb = r.get("pb") or 0.0
    return KBSQuote(
        date=datetime.fromtimestamp(
            p.get("tradingTime") or 0, tz=timezone.utc
        ).strftime("%Y-%m-%d"),
        open=p.get("openPrice") or 0.0,
        high=p.get("highPrice") or 0.0,
        low=p.get("lowPrice") or 0.0,
        close=close,
        market_cap=r.get("marketCap") or 0.0,
        pe=pe,
        pb=pb,
        eps=close / pe if pe > 0 else 0.0,
        bvps=close / pb if pb > 0 else 0.0,
        dividend_yield=(r.get("dividendYield") or 0.0) * 100,
    )


def kbs(ticker: str) -> KBSQuote:
    """Fetch latest fundamentals: P/E, P/B, EPS, BVPS, market cap, dividend yield (%).

    Prices are in VND. EPS and BVPS are derived as close/PE and close/PB.
    Beta and volume are not provided by the source and stay 0.
    """
    import httpx

    ticker = ticker.upper()
    with httpx.Client(timeout=15, headers=_HEADERS) as client:
        ratio_resp = client.get(f"{VCI_IQ_COMPANY_URL}/{ticker}/statistics-financial")
        ratio_resp.raise_for_status()
        price_resp = client.get(
            f"{VCI_IQ_COMPANY_URL}/{ticker}/price-chart", params={"lengthReport": 1}
        )
        price_resp.raise_for_status()
    return parse_vci_fundamentals(ratio_resp.json(), price_resp.json(), ticker)
