package newstag

import (
	_ "embed"
	"encoding/json"
	"sync"

	"github.com/ducnhd/lotusmarket/go/types"
)

// tickerNamesJSON is the ticker -> registered company name map (1,600+ listed
// companies and funds on HOSE, HNX and UPCoM).
//
//go:embed ticker_names.json
var tickerNamesJSON []byte

var (
	tickerNamesOnce sync.Once
	tickerNames     map[string]string
)

// TickerNames returns ticker -> registered company name, from the copy
// embedded in the package. The map is shared: callers must not modify it.
func TickerNames() map[string]string {
	tickerNamesOnce.Do(func() {
		tickerNames = map[string]string{}
		// The file is embedded and covered by a test; a decode error leaves an
		// empty map, which makes the tagger match nothing (fail closed).
		_ = json.Unmarshal(tickerNamesJSON, &tickerNames)
	})
	return tickerNames
}

// MidCapLiquid lists liquid mid-caps beyond types.VN30 and types.Sectors
// (sector peers that trade enough for a bare symbol in a headline to be
// trusted).
var MidCapLiquid = []string{
	"AAA", "AAS", "ABB", "ACV", "AGG", "AGR", "ANV", "APH", "APS", "BAF", "BCC", "BCM",
	"BFC", "BHN", "BIC", "BMI", "BMP", "BSI", "BSR", "BVB", "BVH", "BVS", "C32", "C4G",
	"CEO", "CHP", "CII", "CKG", "CMG", "CSM", "CSV", "CTD", "CTF", "CTR", "CTS", "DAH",
	"DBC", "DBD", "DCL", "DCM", "DDV", "DGW", "DHA", "DHC", "DHG", "DHT", "DIG", "DMC",
	"DPG", "DPM", "DPR", "DRC", "DRI", "DSE", "DXG", "DXS", "EIB", "ELC", "EVF", "F88",
	"FCN", "FOX", "FRT", "FTS", "GEE", "GEG", "GEX", "GMD", "HAG", "HAH", "HAX", "HBC",
	"HCM", "HDC", "HDG", "HHP", "HHS", "HHV", "HOT", "HPX", "HQC", "HSG", "HT1", "HUT",
	"HVN", "ICT", "IDC", "IJC", "IMP", "ITC", "ITD", "KBC", "KDC", "KDH", "KHG", "KLB",
	"KSB", "KSV", "L18", "LAS", "LCG", "LDG", "LHG", "MBS", "MCH", "MIG", "MML", "MSB",
	"MSH", "MSR", "MVN", "NAB", "NAF", "NKG", "NLG", "NT2", "NTL", "NTP", "NVB", "NVL",
	"OCB", "OCH", "OIL", "ORS", "PAC", "PAN", "PC1", "PDR", "PET", "PHP", "PHR", "PLC",
	"PME", "PNJ", "POM", "POW", "PTB", "PVB", "PVC", "PVD", "PVI", "PVP", "PVS", "PVT",
	"QCG", "QNS", "REE", "SAM", "SBS", "SBT", "SCR", "SCS", "SHS", "SIP", "SMC", "SZC",
	"TAL", "TBC", "TCD", "TCH", "TCM", "TDP", "TIP", "TLG", "TLH", "TNG", "TRA", "TRC",
	"TV2", "TVN", "VAB", "VBB", "VC3", "VCG", "VCI", "VCK", "VDS", "VEA", "VFS", "VGC",
	"VGI", "VGS", "VGT", "VHC", "VHL", "VIX", "VND", "VOC", "VOS", "VPI", "VSC", "VSH",
	"VTP",
}

// UnclassifiedLiquid lists liquid tickers with no sector assigned: two ETFs and
// companies whose business is not classified.
var UnclassifiedLiquid = []string{
	"E1VFVN30", "FUEVFVND", // ETFs
	"C69", "CRC", "CTI", "DLG", "EVG", "GEL", "HGT", "HNG", "KOS", "MST",
	"MZG", "NRC", "PPT", "TCX", "TIG", "VPX", "VTZ", "VVS", "YEG",
}

// DefaultLiquid returns the tickers whose bare symbol NewDefault trusts:
// types.VN30, every ticker in types.Sectors, MidCapLiquid and
// UnclassifiedLiquid. Duplicates are harmless.
func DefaultLiquid() []string {
	var out []string
	out = append(out, types.VN30...)
	for _, ts := range types.Sectors {
		out = append(out, ts...)
	}
	out = append(out, MidCapLiquid...)
	out = append(out, UnclassifiedLiquid...)
	return out
}
