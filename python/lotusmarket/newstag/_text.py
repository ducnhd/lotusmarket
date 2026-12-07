"""Text helpers shared by the news tagger and the material-event classifier."""

from __future__ import annotations

import html
import re
import unicodedata
from typing import List

_HTML_TAG_RE = re.compile(r"<[^>]*>")
# ASCII whitespace only, as in the Go port (RE2's \s).
_BLOCK_GAP_RE = re.compile(r"[\t\n\f\r ]{3,}")


def _nfc(s: str) -> str:
    return unicodedata.normalize("NFC", s)


def plain_news_text(s: str) -> str:
    """Turn an RSS title or description into plain text.

    Tags are removed, entities decoded (some feeds double-encode them), and
    the result is in NFC form.
    """
    s = _HTML_TAG_RE.sub(" ", s)
    s = html.unescape(html.unescape(s))
    return _nfc(s.strip())


def lead_block(summary: str) -> str:
    """Return the first block of an RSS description as plain text.

    Several feeds (Tin nhanh chứng khoán, VietnamPlus) append the headlines of
    related articles to the description. Once the tags are gone those sit after
    a run of blank space, and reading them as part of the summary linked an
    article about a foreign IPO to two Vietnamese banks named in the list.
    """
    s = html.unescape(html.unescape(_HTML_TAG_RE.sub("   ", summary))).strip()
    m = _BLOCK_GAP_RE.search(s)
    if m:
        s = s[: m.start()]
    return _nfc(s.strip())


# Maps the "old" Vietnamese tone placement to the "new" one, so "Hoà Phát" and
# "Hòa Phát", "huỷ" and "hủy" compare equal. It is applied to both sides of
# every comparison, so it only has to be consistent.
_TONE_STYLE = {
    "oà": "òa", "oá": "óa", "oả": "ỏa", "oã": "õa", "oạ": "ọa",
    "oè": "òe", "oé": "óe", "oẻ": "ỏe", "oẽ": "õe", "oẹ": "ọe",
    "uỳ": "ùy", "uý": "úy", "uỷ": "ủy", "uỹ": "ũy", "uỵ": "ụy",
}
_TONE_STYLE = {_nfc(k): _nfc(v) for k, v in _TONE_STYLE.items()}
_TONE_RE = re.compile("|".join(re.escape(k) for k in _TONE_STYLE))


def norm_vn(s: str) -> str:
    """Lowercase and normalise Vietnamese text for comparison."""
    return _TONE_RE.sub(lambda m: _TONE_STYLE[m.group(0)], _nfc(s).lower())


def fold_ascii(s: str) -> str:
    """Remove Vietnamese diacritics from already-lowercased text.

    "hòa phát" -> "hoa phat", for matching names in English-language copy.
    """
    out = []
    for c in unicodedata.normalize("NFD", s):
        if c == "đ":
            out.append("d")
        elif unicodedata.category(c) == "Mn":
            continue
        else:
            out.append(c)
    return "".join(out)


def _is_upper(c: str) -> bool:
    return unicodedata.category(c) == "Lu"


class NewsToken:
    """One word of an article.

    ``sep`` is the text between the previous token and this one, which is how
    the matchers see parentheses and colons.
    """

    __slots__ = ("raw", "low", "fold", "sep")

    def __init__(self, raw: str, sep: str) -> None:
        self.raw = raw  # as written
        self.low = norm_vn(raw)
        self.fold = fold_ascii(self.low)
        self.sep = sep

    def capitalised(self) -> bool:
        if not self.raw:
            return False
        c = self.raw[0]
        return _is_upper(c) or c.isdecimal()

    def is_symbol_shape(self) -> bool:
        """Whether the token is written like a ticker.

        Three to eight ASCII capitals or digits, at least one letter.
        """
        if len(self.raw) < 3 or len(self.raw) > 8:
            return False
        letter = False
        for c in self.raw:
            if "A" <= c <= "Z":
                letter = True
            elif "0" <= c <= "9":
                continue
            else:
                return False
        return letter

    def __repr__(self) -> str:
        return f"NewsToken({self.raw!r}, sep={self.sep!r})"


def _is_word_char(c: str) -> bool:
    return c.isalpha() or c.isdecimal()


def tokenize_news(text: str) -> List[NewsToken]:
    out: List[NewsToken] = []
    start, sep_start = -1, 0
    n = len(text)
    for i in range(n + 1):
        if i < n and _is_word_char(text[i]):
            if start < 0:
                start = i
            continue
        if start >= 0:
            out.append(NewsToken(text[start:i], text[sep_start:start]))
            sep_start = i
            start = -1
    return out


def split_sentences(text: str) -> List[str]:
    """Cut text at sentence ends.

    A full stop between two digits ("1.000 tỷ") or inside an abbreviation such
    as "TP.HCM" is not an end: the cut needs whitespace after the mark.
    """
    out: List[str] = []
    start = 0
    n = len(text)
    for i, c in enumerate(text):
        if c in "!?;\n…":
            end = True
        elif c == ".":
            end = i + 1 >= n or text[i + 1].isspace()
        else:
            end = False
        if end:
            s = text[start : i + 1].strip()
            if s:
                out.append(s)
            start = i + 1
    s = text[start:].strip()
    if s:
        out.append(s)
    return out


def contains_any(s: str, chars: str) -> bool:
    return any(c in s for c in chars)
