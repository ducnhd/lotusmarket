"""Link Vietnamese news articles to listed tickers and label material company events.

Rules only (no model calls, no network). Precision is the design priority: a
wrong link is worse than a missing one.

Example::

    from lotusmarket.newstag import default_tagger

    tg = default_tagger()
    tickers = tg.tag("CafeF Chứng khoán", "Novaland chậm trả lãi trái phiếu")  # ["NVL"]
    label = tg.classify("CafeF Chứng khoán", title, summary, tickers)  # page label or None
    alert = tg.alert_for("CafeF Chứng khoán", title, tickers)  # stricter, headline only
"""

from ._data import MID_CAP_LIQUID, UNCLASSIFIED_LIQUID, default_liquid, ticker_names
from .material import (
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
    CLASSIFIER_VERSION,
    Material,
)
from .tagger import SOURCE_KINDS, SourceKind, Tagger, default_tagger, is_english, kind_of

__all__ = [
    "ALERT_CATEGORIES",
    "CAT_AUDIT",
    "CAT_CAPITAL",
    "CAT_DEBT",
    "CAT_LEADERSHIP",
    "CAT_LEGAL",
    "CAT_LISTING",
    "CAT_RESULTS",
    "CATEGORY_LABEL_VI",
    "CATEGORY_ORDER",
    "CLASSIFIER_VERSION",
    "MID_CAP_LIQUID",
    "Material",
    "SOURCE_KINDS",
    "SourceKind",
    "Tagger",
    "UNCLASSIFIED_LIQUID",
    "default_liquid",
    "default_tagger",
    "is_english",
    "kind_of",
    "ticker_names",
]
