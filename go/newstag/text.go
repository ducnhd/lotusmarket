package newstag

import (
	"html"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Text helpers shared by the news tagger and the material-event classifier.

var htmlTagRe = regexp.MustCompile(`<[^>]*>`)

// plainNewsText turns an RSS title or description into plain text: tags
// removed, entities decoded (some feeds double-encode them), NFC form.
func plainNewsText(s string) string {
	s = htmlTagRe.ReplaceAllString(s, " ")
	s = html.UnescapeString(html.UnescapeString(s))
	return nfcVN(strings.TrimSpace(s))
}

// Vietnamese Unicode normalisation without golang.org/x/text.
//
// nfcVN and nfdVN implement canonical composition and decomposition for the
// precomposed letters of Vietnamese (vnnorm_table.go, generated from Python's
// unicodedata) and leave every other character as it is. They agree with full
// NFC/NFD on any text whose accented letters are Vietnamese; a non-Vietnamese
// precomposed letter ("ü", "ç") is not decomposed, and a decomposed one is not
// composed.

func combiningClass(r rune) uint8 { return vnCombiningClass[r] }

// decomposeVN returns the canonical decomposition of s, with runs of known
// combining marks in canonical order.
func decomposeVN(s string) []rune {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if d, ok := vnDecomp[r]; ok {
			out = append(out, []rune(d)...)
		} else {
			out = append(out, r)
		}
	}
	for i := 0; i < len(out); {
		if combiningClass(out[i]) == 0 {
			i++
			continue
		}
		j := i
		for j < len(out) && combiningClass(out[j]) != 0 {
			j++
		}
		run := out[i:j]
		sort.SliceStable(run, func(a, b int) bool { return combiningClass(run[a]) < combiningClass(run[b]) })
		i = j
	}
	return out
}

// nfdVN is NFD for Vietnamese text.
func nfdVN(s string) string {
	if isASCII(s) {
		return s
	}
	return string(decomposeVN(s))
}

// nfcVN is NFC for Vietnamese text: decompose, then recompose with the
// standard blocking rule (a mark composes with the last starter unless a
// character in between has combining class 0 or one at least as high).
func nfcVN(s string) string {
	if isASCII(s) {
		return s
	}
	d := decomposeVN(s)
	out := make([]rune, 0, len(d))
	starter, last := -1, -1 // index of the last starter; class of the last kept rune after it
	for _, r := range d {
		cc := int(combiningClass(r))
		if starter >= 0 && (last == -1 || (last < cc && cc != 0)) {
			if c, ok := vnCompose[[2]rune{out[starter], r}]; ok {
				out[starter] = c
				continue
			}
		}
		if cc == 0 {
			starter, last = len(out), -1
		} else {
			last = cc
		}
		out = append(out, r)
	}
	return string(out)
}

var blockGapRe = regexp.MustCompile(`\s{3,}`)

// leadBlock returns the first block of an RSS description as plain text.
//
// Several feeds (Tin nhanh chứng khoán, VietnamPlus) append the headlines of
// related articles to the description. Once the tags are gone those sit after
// a run of blank space, and reading them as part of the summary linked an
// article about a foreign IPO to two Vietnamese banks named in the list.
func leadBlock(summary string) string {
	s := strings.TrimSpace(html.UnescapeString(html.UnescapeString(htmlTagRe.ReplaceAllString(summary, "   "))))
	if loc := blockGapRe.FindStringIndex(s); loc != nil {
		s = s[:loc[0]]
	}
	return nfcVN(strings.TrimSpace(s))
}

// toneStyle maps the "old" Vietnamese tone placement to the "new" one, so
// "Hoà Phát" and "Hòa Phát", "huỷ" and "hủy" compare equal. It is applied to
// both sides of every comparison, so it only has to be consistent.
var toneStyle = strings.NewReplacer(
	"oà", "òa", "oá", "óa", "oả", "ỏa", "oã", "õa", "oạ", "ọa",
	"oè", "òe", "oé", "óe", "oẻ", "ỏe", "oẽ", "õe", "oẹ", "ọe",
	"uỳ", "ùy", "uý", "úy", "uỷ", "ủy", "uỹ", "ũy", "uỵ", "ụy",
)

// normVN lowercases and normalises Vietnamese text for comparison.
func normVN(s string) string {
	return toneStyle.Replace(strings.ToLower(nfcVN(s)))
}

// foldASCII removes Vietnamese diacritics from already-lowercased text
// ("hòa phát" -> "hoa phat"), for matching names in English-language copy.
func foldASCII(s string) string {
	var b strings.Builder
	for _, r := range nfdVN(s) {
		switch {
		case r == 'đ':
			b.WriteRune('d')
		case unicode.Is(unicode.Mn, r):
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// newsToken is one word of an article. sep is the text between the previous
// token and this one, which is how the matchers see parentheses and colons.
type newsToken struct {
	raw  string // as written
	low  string // normVN(raw)
	fold string // foldASCII(low)
	sep  string
}

func (t newsToken) capitalised() bool {
	for _, r := range t.raw {
		return unicode.IsUpper(r) || unicode.IsDigit(r)
	}
	return false
}

// isSymbolShape reports whether the token is written like a ticker: three to
// eight ASCII capitals or digits, starting with a letter or digit, at least
// one letter.
func (t newsToken) isSymbolShape() bool {
	if len(t.raw) < 3 || len(t.raw) > 8 {
		return false
	}
	letter := false
	for _, r := range t.raw {
		switch {
		case r >= 'A' && r <= 'Z':
			letter = true
		case r >= '0' && r <= '9':
		default:
			return false
		}
	}
	return letter
}

func tokenizeNews(text string) []newsToken {
	var out []newsToken
	runes := []rune(text)
	start, sepStart := -1, 0
	for i := 0; i <= len(runes); i++ {
		isTok := i < len(runes) && (unicode.IsLetter(runes[i]) || unicode.IsDigit(runes[i]))
		if isTok {
			if start < 0 {
				start = i
			}
			continue
		}
		if start >= 0 {
			raw := string(runes[start:i])
			low := normVN(raw)
			out = append(out, newsToken{raw: raw, low: low, fold: foldASCII(low), sep: string(runes[sepStart:start])})
			sepStart = i
			start = -1
		}
	}
	return out
}

// splitSentences cuts text at sentence ends. A full stop between two digits
// ("1.000 tỷ") or inside an abbreviation such as "TP.HCM" is not an end: the
// cut needs whitespace after the mark.
func splitSentences(text string) []string {
	var out []string
	runes := []rune(text)
	start := 0
	for i, r := range runes {
		end := false
		switch r {
		case '!', '?', ';', '\n', '…':
			end = true
		case '.':
			end = i+1 >= len(runes) || unicode.IsSpace(runes[i+1])
		}
		if end {
			if s := strings.TrimSpace(string(runes[start : i+1])); s != "" {
				out = append(out, s)
			}
			start = i + 1
		}
	}
	if s := strings.TrimSpace(string(runes[start:])); s != "" {
		out = append(out, s)
	}
	return out
}
