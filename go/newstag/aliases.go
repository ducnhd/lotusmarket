package newstag

// Curated company names.
//
// The registered name ("Công ty Cổ phần Sữa Việt Nam") is rarely what a
// headline says ("Vinamilk"), so the names the press actually uses are listed
// here by hand for the companies that matter most. Rules for adding one:
//
//   - the name must point at exactly one listed company;
//   - it must not be an ordinary phrase once capitalised ("Phát Đạt", "Hoa Sen"
//     and "Kinh Bắc" are a wish, a flower and a region: they are listed only
//     with a qualifying word);
//   - a subsidiary with its own ticker gets its own, longer entry, so that
//     "FPT Retail" is linked to FRT and not to FPT (the longest name wins and
//     its words are not read again as symbols);
//   - an entry with an empty ticker is a name that must be skipped, such as a
//     broker's research desk being quoted about someone else.
//
// en marks a name that also appears in English copy; it is matched there
// without diacritics.
type alias struct {
	ticker string
	name   string
	en     bool
}

var curatedAliases = []alias{
	// Banks
	{"VCB", "Vietcombank", true},
	{"BID", "BIDV", true},
	{"CTG", "VietinBank", true},
	{"TCB", "Techcombank", true},
	{"VPB", "VPBank", true},
	{"MBB", "MBBank", true},
	{"MBB", "MB Bank", true},
	{"MBB", "Ngân hàng Quân đội", false},
	{"ACB", "Ngân hàng Á Châu", false},
	{"STB", "Sacombank", true},
	{"HDB", "HDBank", true},
	{"TPB", "TPBank", true},
	{"LPB", "LPBank", true},
	{"EIB", "Eximbank", true},
	{"SSB", "SeABank", true},
	{"NAB", "Nam A Bank", true},
	{"OCB", "Ngân hàng Phương Đông", false},
	{"MSB", "Ngân hàng Hàng Hải", false},
	{"ABB", "ABBank", true},
	{"VAB", "VietABank", true},
	{"BVB", "BVBank", true},
	{"KLB", "KienlongBank", true},
	{"VBB", "VietBank", true},
	{"PGB", "PGBank", true},
	{"BAB", "Bac A Bank", true},
	{"SGB", "Saigonbank", true},
	// Vingroup family
	{"VIC", "Vingroup", true},
	{"VHM", "Vinhomes", true},
	{"VRE", "Vincom Retail", true},
	{"VPL", "Vinpearl", true},
	// Masan family
	{"MSN", "Masan", true},
	{"MSN", "Masan Group", true},
	{"MCH", "Masan Consumer", true},
	{"MML", "Masan MEATLife", true},
	{"MSR", "Masan High-Tech Materials", true},
	// FPT family
	{"FPT", "Tập đoàn FPT", false},
	{"FPT", "FPT Corporation", true},
	{"FPT", "FPT Corp", true},
	{"FRT", "FPT Retail", true},
	{"FRT", "FPT Shop", true},
	{"FRT", "FPT Long Châu", true},
	{"FOX", "FPT Telecom", true},
	{"FTS", "FPT Securities", true},
	{"FTS", "Chứng khoán FPT", false},
	{"", "FPT Capital", true},
	// Steel, materials, chemicals
	{"HPG", "Hòa Phát", true},
	{"HSG", "Tập đoàn Hoa Sen", false},
	{"HSG", "Tôn Hoa Sen", false},
	{"HSG", "Hoa Sen Group", true},
	{"NKG", "Thép Nam Kim", false},
	{"NKG", "Nam Kim Steel", true},
	{"DGC", "Hóa chất Đức Giang", false},
	{"DGC", "Duc Giang Chemicals", true},
	{"DPM", "Đạm Phú Mỹ", false},
	{"DCM", "Đạm Cà Mau", false},
	{"BMP", "Nhựa Bình Minh", false},
	{"NTP", "Nhựa Tiền Phong", false},
	{"GDA", "Tôn Đông Á", false},
	// Retail and consumer
	{"MWG", "Thế Giới Di Động", false},
	{"MWG", "Mobile World", true},
	{"VNM", "Vinamilk", true},
	{"SAB", "Sabeco", true},
	{"BHN", "Habeco", true},
	{"PNJ", "Vàng bạc Đá quý Phú Nhuận", false},
	{"DGW", "Digiworld", true},
	{"KDC", "KIDO", true},
	{"QNS", "Đường Quảng Ngãi", false},
	{"SBT", "Thành Thành Công - Biên Hòa", false},
	{"DBC", "Dabaco", true},
	{"HAG", "Hoàng Anh Gia Lai", true},
	{"HAG", "HAGL", true},
	{"HNG", "HAGL Agrico", true},
	{"VHC", "Vĩnh Hoàn", true},
	{"MPC", "Thủy sản Minh Phú", false},
	{"TLG", "Tập đoàn Thiên Long", false},
	// Property and industrial parks
	{"NVL", "Novaland", true},
	{"KDH", "Nhà Khang Điền", false},
	{"KDH", "Khang Điền", false},
	{"NLG", "Đầu tư Nam Long", false},
	{"NLG", "Nam Long Group", true},
	{"DXG", "Tập đoàn Đất Xanh", false},
	{"DXG", "Dat Xanh Group", true},
	{"PDR", "Bất động sản Phát Đạt", false},
	{"DIG", "DIC Corp", true},
	{"KBC", "Đô thị Kinh Bắc", false},
	{"VGC", "Viglacera", true},
	{"VIT", "Viglacera Tiên Sơn", false},
	{"VHL", "Viglacera Hạ Long", false},
	{"BCM", "Becamex IDC", true},
	{"IDC", "IDICO", true},
	{"HDG", "Tập đoàn Hà Đô", false},
	{"HDC", "Hodeco", true},
	{"CRE", "Cen Land", true},
	{"QCG", "Quốc Cường Gia Lai", true},
	// Construction and infrastructure
	{"VCG", "Vinaconex", true},
	{"CTD", "Coteccons", true},
	{"HBC", "Xây dựng Hòa Bình", false},
	{"HHV", "Giao thông Đèo Cả", false},
	// Energy and utilities
	{"GAS", "PV Gas", true},
	{"PLX", "Petrolimex", true},
	{"POW", "PV Power", true},
	{"PVD", "PV Drilling", true},
	{"PVS", "PTSC", true},
	{"PVT", "PVTrans", true},
	{"BSR", "Lọc hóa dầu Bình Sơn", false},
	{"BSR", "Binh Son Refining", true},
	{"OIL", "PVOIL", true},
	{"PET", "Petrosetco", true},
	{"GEX", "Gelex", true},
	{"REE", "Cơ điện lạnh REE", false},
	{"PC1", "Tập đoàn PC1", false},
	// Transport and logistics
	{"VJC", "Vietjet", true},
	{"VJC", "Vietjet Air", true},
	{"HVN", "Vietnam Airlines", true},
	{"ACV", "Airports Corporation of Vietnam", true},
	{"GMD", "Gemadept", true},
	{"VTP", "Viettel Post", true},
	{"VGI", "Viettel Global", true},
	{"CTR", "Viettel Construction", true},
	// Insurance and finance
	{"BVH", "Tập đoàn Bảo Việt", false},
	{"BVH", "Bao Viet Holdings", true},
	{"BMI", "Bảo hiểm Bảo Minh", false},
	{"MIG", "Bảo hiểm Quân đội", false},
	{"EVF", "EVNFinance", true},
	// Securities companies (the symbol alone is not enough for these: they are
	// quoted as analysts far more often than they are the subject)
	{"SSI", "Chứng khoán SSI", false},
	{"SSI", "SSI Securities", true},
	{"", "SSI Research", true},
	{"VND", "Chứng khoán VNDirect", false},
	{"VND", "VNDirect Securities", true},
	{"VCI", "Chứng khoán Vietcap", false},
	{"VCI", "Vietcap Securities", true},
	{"HCM", "Chứng khoán HSC", false},
	{"VIX", "Chứng khoán VIX", false},
	{"SHS", "Chứng khoán Sài Gòn - Hà Nội", false},
	{"MBS", "Chứng khoán MB", false},
	{"VDS", "Chứng khoán Rồng Việt", false},
	{"BSI", "Chứng khoán BIDV", false},
	{"CTS", "Chứng khoán VietinBank", false},
	{"TCX", "Chứng khoán Kỹ Thương", false},
	{"TCX", "TCBS", true},
	{"", "Chứng khoán Vietcombank", false},
	{"BIC", "Bảo hiểm BIDV", false},
	{"VPX", "VPBankS", true},
	{"VPX", "Chứng khoán VPBank", false},
	{"TCX", "Chứng khoán Techcombank", false},
	// Technology
	{"CMG", "Tập đoàn Công nghệ CMC", false},
	{"CMG", "CMC Corp", true},
	{"VNZ", "Tập đoàn VNG", false},
	{"VNZ", "VNG Corporation", true},
	{"YEG", "Yeah1", true},
}

// cueOnlySymbols are tickers whose bare symbol is not enough: the same three
// letters are an ordinary word, a unit, an institution, or a firm that is
// usually quoted rather than reported on. They are linked only when the text
// says "cổ phiếu X", "mã X" or "(HOSE: X)". Every entry was seen colliding in
// fetched headlines or is an obvious unit or abbreviation.
var cueOnlySymbols = map[string]bool{
	// units, indicators, abbreviations
	"USD": true, "VND": true, "CPI": true, "GDP": true, "BTC": true, "NAV": true,
	"NDT": true, "PPP": true, "BOT": true, "BCC": true, "MST": true, "PPT": true,
	"CSV": true, "PHP": true, "PVC": true, "PLC": true, "PET": true, "GAS": true,
	"OIL": true, "ICT": true, "API": true, "SMS": true, "POS": true, "ATM": true,
	"VAT": true, "IPO": true, "ETF": true, "SMA": true, "EMA": true, "RSI": true,
	"ADX": true, "ATR": true, "CNG": true, "LPG": true, "LNG": true, "DTT": true,
	"CAR": true, "NIM": true, "ROE": true, "ROA": true, "EPS": true, "TTF": true,
	"TOP": true, "VIP": true, "HOT": true, "TIP": true, "MAX": true, "PRO": true,
	"ART": true, "SEA": true, "DIY": true, "MOP": true, "PAN": true, "SAM": true,
	"FOX": true, "TET": true, "DAT": true, "THU": true, "CAN": true, "CAT": true,
	// institutions, places and other companies with the same letters
	"HCM": true, "MTV": true, "CEO": true, "RBC": true, "SEC": true, "SBV": true,
	"BCA": true, "CNN": true, "VNA": true, "EVN": true, "SJC": true, "GSM": true,
	"SCG": true, "MIC": true, "VPS": true, "TTC": true, "CMC": true, "AAA": true,
	"PGS": true, "VMS": true, "TNI": true, "SMB": true, "APT": true, "ASP": true,
	"ALC": true, "SGC": true, "DTG": true, "PCB": true, "BIC": true, "TCD": true,
	// liquid symbols that are also a well-known foreign company or acronym:
	// ABB (the Swiss group), IDC (the research firm), MSN, CMG, EIB (European
	// Investment Bank), NAB (National Australia Bank), SIP, CTR, DRC (Congo),
	// ITC, TCM, PAC, SCS (South China Sea), CRC, GEL, IMP, LAS. Their company
	// names (ABBank, IDICO, Masan, Eximbank, …) still link them.
	"ABB": true, "IDC": true, "MSN": true, "CMG": true, "EIB": true, "NAB": true,
	"SIP": true, "CTR": true, "DRC": true, "ITC": true, "TCM": true, "PAC": true,
	"SCS": true, "CRC": true, "GEL": true, "IMP": true, "LAS": true,
}

// brokerSymbols are securities companies. They are quoted as analysts far
// more often than they are the subject, so their symbol needs a cue and a
// mention in a summary alone never links the article.
var brokerSymbols = map[string]bool{
	"SSI": true, "VCI": true, "MBS": true, "SHS": true, "BSI": true, "VDS": true,
	"FTS": true, "CTS": true, "AGR": true, "BVS": true, "VIX": true, "ORS": true,
	"VFS": true, "DSE": true, "SBS": true, "APS": true, "AAS": true, "TCX": true,
	"TVS": true, "EVS": true, "DSC": true, "TCI": true, "PSI": true, "IVS": true,
	"HBS": true, "WSS": true, "APG": true, "BMS": true, "VIG": true, "PHS": true,
	"TVB": true, "CSI": true, "VUA": true, "HAC": true, "ABW": true, "LPS": true,
	"VND": true, "HCM": true, "VPX": true, "VCK": true,
}

// neverSymbols are tickers whose letters name a different, better-known
// company, so even "cổ phiếu VNG" points the wrong way (VNG Corporation trades
// as VNZ; the ticker VNG is a tourism company).
var neverSymbols = map[string]bool{
	"VNG": true,
}
