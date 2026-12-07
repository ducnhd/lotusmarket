package newstag

import (
	"testing"
	"unicode/utf8"
)

// vnNormCases were produced by Python's unicodedata.normalize: every
// precomposed Vietnamese letter (given decomposed), then strings in NFD, in
// non-canonical mark order, and with marks that do not compose.
// Columns: input, NFC(input), NFD(input).
var vnNormCases = []struct{ in, nfc, nfd string }{
	{"A\u0300", "\u00C0", "A\u0300"},
	{"A\u0301", "\u00C1", "A\u0301"},
	{"A\u0302", "\u00C2", "A\u0302"},
	{"A\u0303", "\u00C3", "A\u0303"},
	{"E\u0300", "\u00C8", "E\u0300"},
	{"E\u0301", "\u00C9", "E\u0301"},
	{"E\u0302", "\u00CA", "E\u0302"},
	{"I\u0300", "\u00CC", "I\u0300"},
	{"I\u0301", "\u00CD", "I\u0301"},
	{"O\u0300", "\u00D2", "O\u0300"},
	{"O\u0301", "\u00D3", "O\u0301"},
	{"O\u0302", "\u00D4", "O\u0302"},
	{"O\u0303", "\u00D5", "O\u0303"},
	{"U\u0300", "\u00D9", "U\u0300"},
	{"U\u0301", "\u00DA", "U\u0301"},
	{"Y\u0301", "\u00DD", "Y\u0301"},
	{"a\u0300", "\u00E0", "a\u0300"},
	{"a\u0301", "\u00E1", "a\u0301"},
	{"a\u0302", "\u00E2", "a\u0302"},
	{"a\u0303", "\u00E3", "a\u0303"},
	{"e\u0300", "\u00E8", "e\u0300"},
	{"e\u0301", "\u00E9", "e\u0301"},
	{"e\u0302", "\u00EA", "e\u0302"},
	{"i\u0300", "\u00EC", "i\u0300"},
	{"i\u0301", "\u00ED", "i\u0301"},
	{"o\u0300", "\u00F2", "o\u0300"},
	{"o\u0301", "\u00F3", "o\u0301"},
	{"o\u0302", "\u00F4", "o\u0302"},
	{"o\u0303", "\u00F5", "o\u0303"},
	{"u\u0300", "\u00F9", "u\u0300"},
	{"u\u0301", "\u00FA", "u\u0301"},
	{"y\u0301", "\u00FD", "y\u0301"},
	{"A\u0306", "\u0102", "A\u0306"},
	{"a\u0306", "\u0103", "a\u0306"},
	{"I\u0303", "\u0128", "I\u0303"},
	{"i\u0303", "\u0129", "i\u0303"},
	{"U\u0303", "\u0168", "U\u0303"},
	{"u\u0303", "\u0169", "u\u0303"},
	{"O\u031B", "\u01A0", "O\u031B"},
	{"o\u031B", "\u01A1", "o\u031B"},
	{"U\u031B", "\u01AF", "U\u031B"},
	{"u\u031B", "\u01B0", "u\u031B"},
	{"A\u0323", "\u1EA0", "A\u0323"},
	{"a\u0323", "\u1EA1", "a\u0323"},
	{"A\u0309", "\u1EA2", "A\u0309"},
	{"a\u0309", "\u1EA3", "a\u0309"},
	{"A\u0302\u0301", "\u1EA4", "A\u0302\u0301"},
	{"a\u0302\u0301", "\u1EA5", "a\u0302\u0301"},
	{"A\u0302\u0300", "\u1EA6", "A\u0302\u0300"},
	{"a\u0302\u0300", "\u1EA7", "a\u0302\u0300"},
	{"A\u0302\u0309", "\u1EA8", "A\u0302\u0309"},
	{"a\u0302\u0309", "\u1EA9", "a\u0302\u0309"},
	{"A\u0302\u0303", "\u1EAA", "A\u0302\u0303"},
	{"a\u0302\u0303", "\u1EAB", "a\u0302\u0303"},
	{"A\u0323\u0302", "\u1EAC", "A\u0323\u0302"},
	{"a\u0323\u0302", "\u1EAD", "a\u0323\u0302"},
	{"A\u0306\u0301", "\u1EAE", "A\u0306\u0301"},
	{"a\u0306\u0301", "\u1EAF", "a\u0306\u0301"},
	{"A\u0306\u0300", "\u1EB0", "A\u0306\u0300"},
	{"a\u0306\u0300", "\u1EB1", "a\u0306\u0300"},
	{"A\u0306\u0309", "\u1EB2", "A\u0306\u0309"},
	{"a\u0306\u0309", "\u1EB3", "a\u0306\u0309"},
	{"A\u0306\u0303", "\u1EB4", "A\u0306\u0303"},
	{"a\u0306\u0303", "\u1EB5", "a\u0306\u0303"},
	{"A\u0323\u0306", "\u1EB6", "A\u0323\u0306"},
	{"a\u0323\u0306", "\u1EB7", "a\u0323\u0306"},
	{"E\u0323", "\u1EB8", "E\u0323"},
	{"e\u0323", "\u1EB9", "e\u0323"},
	{"E\u0309", "\u1EBA", "E\u0309"},
	{"e\u0309", "\u1EBB", "e\u0309"},
	{"E\u0303", "\u1EBC", "E\u0303"},
	{"e\u0303", "\u1EBD", "e\u0303"},
	{"E\u0302\u0301", "\u1EBE", "E\u0302\u0301"},
	{"e\u0302\u0301", "\u1EBF", "e\u0302\u0301"},
	{"E\u0302\u0300", "\u1EC0", "E\u0302\u0300"},
	{"e\u0302\u0300", "\u1EC1", "e\u0302\u0300"},
	{"E\u0302\u0309", "\u1EC2", "E\u0302\u0309"},
	{"e\u0302\u0309", "\u1EC3", "e\u0302\u0309"},
	{"E\u0302\u0303", "\u1EC4", "E\u0302\u0303"},
	{"e\u0302\u0303", "\u1EC5", "e\u0302\u0303"},
	{"E\u0323\u0302", "\u1EC6", "E\u0323\u0302"},
	{"e\u0323\u0302", "\u1EC7", "e\u0323\u0302"},
	{"I\u0309", "\u1EC8", "I\u0309"},
	{"i\u0309", "\u1EC9", "i\u0309"},
	{"I\u0323", "\u1ECA", "I\u0323"},
	{"i\u0323", "\u1ECB", "i\u0323"},
	{"O\u0323", "\u1ECC", "O\u0323"},
	{"o\u0323", "\u1ECD", "o\u0323"},
	{"O\u0309", "\u1ECE", "O\u0309"},
	{"o\u0309", "\u1ECF", "o\u0309"},
	{"O\u0302\u0301", "\u1ED0", "O\u0302\u0301"},
	{"o\u0302\u0301", "\u1ED1", "o\u0302\u0301"},
	{"O\u0302\u0300", "\u1ED2", "O\u0302\u0300"},
	{"o\u0302\u0300", "\u1ED3", "o\u0302\u0300"},
	{"O\u0302\u0309", "\u1ED4", "O\u0302\u0309"},
	{"o\u0302\u0309", "\u1ED5", "o\u0302\u0309"},
	{"O\u0302\u0303", "\u1ED6", "O\u0302\u0303"},
	{"o\u0302\u0303", "\u1ED7", "o\u0302\u0303"},
	{"O\u0323\u0302", "\u1ED8", "O\u0323\u0302"},
	{"o\u0323\u0302", "\u1ED9", "o\u0323\u0302"},
	{"O\u031B\u0301", "\u1EDA", "O\u031B\u0301"},
	{"o\u031B\u0301", "\u1EDB", "o\u031B\u0301"},
	{"O\u031B\u0300", "\u1EDC", "O\u031B\u0300"},
	{"o\u031B\u0300", "\u1EDD", "o\u031B\u0300"},
	{"O\u031B\u0309", "\u1EDE", "O\u031B\u0309"},
	{"o\u031B\u0309", "\u1EDF", "o\u031B\u0309"},
	{"O\u031B\u0303", "\u1EE0", "O\u031B\u0303"},
	{"o\u031B\u0303", "\u1EE1", "o\u031B\u0303"},
	{"O\u031B\u0323", "\u1EE2", "O\u031B\u0323"},
	{"o\u031B\u0323", "\u1EE3", "o\u031B\u0323"},
	{"U\u0323", "\u1EE4", "U\u0323"},
	{"u\u0323", "\u1EE5", "u\u0323"},
	{"U\u0309", "\u1EE6", "U\u0309"},
	{"u\u0309", "\u1EE7", "u\u0309"},
	{"U\u031B\u0301", "\u1EE8", "U\u031B\u0301"},
	{"u\u031B\u0301", "\u1EE9", "u\u031B\u0301"},
	{"U\u031B\u0300", "\u1EEA", "U\u031B\u0300"},
	{"u\u031B\u0300", "\u1EEB", "u\u031B\u0300"},
	{"U\u031B\u0309", "\u1EEC", "U\u031B\u0309"},
	{"u\u031B\u0309", "\u1EED", "u\u031B\u0309"},
	{"U\u031B\u0303", "\u1EEE", "U\u031B\u0303"},
	{"u\u031B\u0303", "\u1EEF", "u\u031B\u0303"},
	{"U\u031B\u0323", "\u1EF0", "U\u031B\u0323"},
	{"u\u031B\u0323", "\u1EF1", "u\u031B\u0323"},
	{"Y\u0300", "\u1EF2", "Y\u0300"},
	{"y\u0300", "\u1EF3", "y\u0300"},
	{"Y\u0323", "\u1EF4", "Y\u0323"},
	{"y\u0323", "\u1EF5", "y\u0323"},
	{"Y\u0309", "\u1EF6", "Y\u0309"},
	{"y\u0309", "\u1EF7", "y\u0309"},
	{"Y\u0303", "\u1EF8", "Y\u0303"},
	{"y\u0303", "\u1EF9", "y\u0303"},
	{"H\u00F2a Ph\u00E1t", "H\u00F2a Ph\u00E1t", "Ho\u0300a Pha\u0301t"},
	{"Ho\u00E0 Ph\u00E1t", "Ho\u00E0 Ph\u00E1t", "Hoa\u0300 Pha\u0301t"},
	{"Ng\u00E2n h\u00E0ng Th\u01B0\u01A1ng m\u1EA1i C\u1ED5 ph\u1EA7n Ngo\u1EA1i th\u01B0\u01A1ng Vi\u1EC7t Nam", "Ng\u00E2n h\u00E0ng Th\u01B0\u01A1ng m\u1EA1i C\u1ED5 ph\u1EA7n Ngo\u1EA1i th\u01B0\u01A1ng Vi\u1EC7t Nam", "Nga\u0302n ha\u0300ng Thu\u031Bo\u031Bng ma\u0323i Co\u0302\u0309 pha\u0302\u0300n Ngoa\u0323i thu\u031Bo\u031Bng Vie\u0323\u0302t Nam"},
	{"\u0110\u1EA1m Ph\u00FA M\u1EF9 hu\u1EF7 ni\u00EAm y\u1EBFt", "\u0110\u1EA1m Ph\u00FA M\u1EF9 hu\u1EF7 ni\u00EAm y\u1EBFt", "\u0110a\u0323m Phu\u0301 My\u0303 huy\u0309 nie\u0302m ye\u0302\u0301t"},
	{"T\u1EACP \u0110O\u00C0N H\u00D2A PH\u00C1T", "T\u1EACP \u0110O\u00C0N H\u00D2A PH\u00C1T", "TA\u0323\u0302P \u0110OA\u0300N HO\u0300A PHA\u0301T"},
	{"Ch\u1EE9ng kho\u00E1n R\u1ED3ng Vi\u1EC7t", "Ch\u1EE9ng kho\u00E1n R\u1ED3ng Vi\u1EC7t", "Chu\u031B\u0301ng khoa\u0301n Ro\u0302\u0300ng Vie\u0323\u0302t"},
	{"e\u0302\u0323", "\u1EC7", "e\u0323\u0302"},
	{"e\u0323\u0302", "\u1EC7", "e\u0323\u0302"},
	{"\u00EA\u0323", "\u1EC7", "e\u0323\u0302"},
	{"\u01A1\u0301", "\u1EDB", "o\u031B\u0301"},
	{"o\u0301\u031B", "\u1EDB", "o\u031B\u0301"},
	{"a\u031B\u0301", "\u00E1\u031B", "a\u031B\u0301"},
	{"u\u0323\u0302", "\u1EE5\u0302", "u\u0323\u0302"},
	{"a\u0302\u0300\u0301", "\u1EA7\u0301", "a\u0302\u0300\u0301"},
	{"\u1EC7\u0301", "\u1EC7\u0301", "e\u0323\u0302\u0301"},
	{"x\u0301", "x\u0301", "x\u0301"},
	{"1\u0323", "1\u0323", "1\u0323"},
	{"Nestle\u0301 to\u0301m ta\u0306\u0301t", "Nestl\u00E9 t\u00F3m t\u1EAFt", "Nestle\u0301 to\u0301m ta\u0306\u0301t"},
}

func TestVietnameseNormalisationMatchesUnicodedata(t *testing.T) {
	for _, c := range vnNormCases {
		if got := nfcVN(c.in); got != c.nfc {
			t.Errorf("nfcVN(%+q) = %+q, want %+q", c.in, got, c.nfc)
		}
		if got := nfdVN(c.in); got != c.nfd {
			t.Errorf("nfdVN(%+q) = %+q, want %+q", c.in, got, c.nfd)
		}
		// Both forms of the same text normalise to the same result.
		if got := nfcVN(c.nfd); got != c.nfc {
			t.Errorf("nfcVN(nfd %+q) = %+q, want %+q", c.nfd, got, c.nfc)
		}
		if got := nfdVN(c.nfc); got != c.nfd {
			t.Errorf("nfdVN(nfc %+q) = %+q, want %+q", c.nfc, got, c.nfd)
		}
	}
}

func TestVietnameseTableCoversEveryLetter(t *testing.T) {
	const want = 132 // 12 vowels x 5 tones + 6 marked bases, upper and lower case
	if len(vnDecomp) != want || len(vnCompose) != want {
		t.Fatalf("table sizes: decomp %d, compose %d, want %d", len(vnDecomp), len(vnCompose), want)
	}
	// The first want vectors are the letters themselves.
	for _, c := range vnNormCases[:want] {
		if utf8.RuneCountInString(c.nfc) != 1 {
			t.Fatalf("vector %+q is not a single letter", c.nfc)
		}
		if _, ok := vnDecomp[[]rune(c.nfc)[0]]; !ok {
			t.Errorf("%q missing from vnDecomp", c.nfc)
		}
	}
}

func TestNormVNAndFold(t *testing.T) {
	cases := []struct{ in, norm, fold string }{
		{"Hoà Phát", "hòa phát", "hoa phat"},
		{"Hòa Phát", "hòa phát", "hoa phat"},
		{"HUỶ NIÊM YẾT", "hủy niêm yết", "huy niem yet"},
		{"Đạm Cà Mau", "đạm cà mau", "dam ca mau"},
		{"Nestlé", "nestlé", "nestle"},
	}
	for _, c := range cases {
		n := normVN(c.in)
		if n != c.norm {
			t.Errorf("normVN(%q) = %q, want %q", c.in, n, c.norm)
		}
		if f := foldASCII(n); f != c.fold {
			t.Errorf("foldASCII(%q) = %q, want %q", n, f, c.fold)
		}
	}
}
