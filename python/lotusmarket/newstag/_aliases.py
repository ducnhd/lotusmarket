"""Curated company names and symbol lists.

The registered name ("Công ty Cổ phần Sữa Việt Nam") is rarely what a headline
says ("Vinamilk"), so the names the press actually uses are listed here by hand
for the companies that matter most. Rules for adding one:

- the name must point at exactly one listed company;
- it must not be an ordinary phrase once capitalised ("Phát Đạt", "Hoa Sen"
  and "Kinh Bắc" are a wish, a flower and a region: they are listed only with
  a qualifying word);
- a subsidiary with its own ticker gets its own, longer entry, so that
  "FPT Retail" is linked to FRT and not to FPT (the longest name wins and its
  words are not read again as symbols);
- an entry with an empty ticker is a name that must be skipped, such as a
  broker's research desk being quoted about someone else.

The third field marks a name that also appears in English copy; it is matched
there without diacritics.
"""

from __future__ import annotations

from typing import FrozenSet, Tuple

CURATED_ALIASES: Tuple[Tuple[str, str, bool], ...] = (
    # Banks
    ("VCB", "Vietcombank", True),
    ("BID", "BIDV", True),
    ("CTG", "VietinBank", True),
    ("TCB", "Techcombank", True),
    ("VPB", "VPBank", True),
    ("MBB", "MBBank", True),
    ("MBB", "MB Bank", True),
    ("MBB", "Ngân hàng Quân đội", False),
    ("ACB", "Ngân hàng Á Châu", False),
    ("STB", "Sacombank", True),
    ("HDB", "HDBank", True),
    ("TPB", "TPBank", True),
    ("LPB", "LPBank", True),
    ("EIB", "Eximbank", True),
    ("SSB", "SeABank", True),
    ("NAB", "Nam A Bank", True),
    ("OCB", "Ngân hàng Phương Đông", False),
    ("MSB", "Ngân hàng Hàng Hải", False),
    ("ABB", "ABBank", True),
    ("VAB", "VietABank", True),
    ("BVB", "BVBank", True),
    ("KLB", "KienlongBank", True),
    ("VBB", "VietBank", True),
    ("PGB", "PGBank", True),
    ("BAB", "Bac A Bank", True),
    ("SGB", "Saigonbank", True),
    # Vingroup family
    ("VIC", "Vingroup", True),
    ("VHM", "Vinhomes", True),
    ("VRE", "Vincom Retail", True),
    ("VPL", "Vinpearl", True),
    # Masan family
    ("MSN", "Masan", True),
    ("MSN", "Masan Group", True),
    ("MCH", "Masan Consumer", True),
    ("MML", "Masan MEATLife", True),
    ("MSR", "Masan High-Tech Materials", True),
    # FPT family
    ("FPT", "Tập đoàn FPT", False),
    ("FPT", "FPT Corporation", True),
    ("FPT", "FPT Corp", True),
    ("FRT", "FPT Retail", True),
    ("FRT", "FPT Shop", True),
    ("FRT", "FPT Long Châu", True),
    ("FOX", "FPT Telecom", True),
    ("FTS", "FPT Securities", True),
    ("FTS", "Chứng khoán FPT", False),
    ("", "FPT Capital", True),
    # Steel, materials, chemicals
    ("HPG", "Hòa Phát", True),
    ("HSG", "Tập đoàn Hoa Sen", False),
    ("HSG", "Tôn Hoa Sen", False),
    ("HSG", "Hoa Sen Group", True),
    ("NKG", "Thép Nam Kim", False),
    ("NKG", "Nam Kim Steel", True),
    ("DGC", "Hóa chất Đức Giang", False),
    ("DGC", "Duc Giang Chemicals", True),
    ("DPM", "Đạm Phú Mỹ", False),
    ("DCM", "Đạm Cà Mau", False),
    ("BMP", "Nhựa Bình Minh", False),
    ("NTP", "Nhựa Tiền Phong", False),
    ("GDA", "Tôn Đông Á", False),
    # Retail and consumer
    ("MWG", "Thế Giới Di Động", False),
    ("MWG", "Mobile World", True),
    ("VNM", "Vinamilk", True),
    ("SAB", "Sabeco", True),
    ("BHN", "Habeco", True),
    ("PNJ", "Vàng bạc Đá quý Phú Nhuận", False),
    ("DGW", "Digiworld", True),
    ("KDC", "KIDO", True),
    ("QNS", "Đường Quảng Ngãi", False),
    ("SBT", "Thành Thành Công - Biên Hòa", False),
    ("DBC", "Dabaco", True),
    ("HAG", "Hoàng Anh Gia Lai", True),
    ("HAG", "HAGL", True),
    ("HNG", "HAGL Agrico", True),
    ("VHC", "Vĩnh Hoàn", True),
    ("MPC", "Thủy sản Minh Phú", False),
    ("TLG", "Tập đoàn Thiên Long", False),
    # Property and industrial parks
    ("NVL", "Novaland", True),
    ("KDH", "Nhà Khang Điền", False),
    ("KDH", "Khang Điền", False),
    ("NLG", "Đầu tư Nam Long", False),
    ("NLG", "Nam Long Group", True),
    ("DXG", "Tập đoàn Đất Xanh", False),
    ("DXG", "Dat Xanh Group", True),
    ("PDR", "Bất động sản Phát Đạt", False),
    ("DIG", "DIC Corp", True),
    ("KBC", "Đô thị Kinh Bắc", False),
    ("VGC", "Viglacera", True),
    ("VIT", "Viglacera Tiên Sơn", False),
    ("VHL", "Viglacera Hạ Long", False),
    ("BCM", "Becamex IDC", True),
    ("IDC", "IDICO", True),
    ("HDG", "Tập đoàn Hà Đô", False),
    ("HDC", "Hodeco", True),
    ("CRE", "Cen Land", True),
    ("QCG", "Quốc Cường Gia Lai", True),
    # Construction and infrastructure
    ("VCG", "Vinaconex", True),
    ("CTD", "Coteccons", True),
    ("HBC", "Xây dựng Hòa Bình", False),
    ("HHV", "Giao thông Đèo Cả", False),
    # Energy and utilities
    ("GAS", "PV Gas", True),
    ("PLX", "Petrolimex", True),
    ("POW", "PV Power", True),
    ("PVD", "PV Drilling", True),
    ("PVS", "PTSC", True),
    ("PVT", "PVTrans", True),
    ("BSR", "Lọc hóa dầu Bình Sơn", False),
    ("BSR", "Binh Son Refining", True),
    ("OIL", "PVOIL", True),
    ("PET", "Petrosetco", True),
    ("GEX", "Gelex", True),
    ("REE", "Cơ điện lạnh REE", False),
    ("PC1", "Tập đoàn PC1", False),
    # Transport and logistics
    ("VJC", "Vietjet", True),
    ("VJC", "Vietjet Air", True),
    ("HVN", "Vietnam Airlines", True),
    ("ACV", "Airports Corporation of Vietnam", True),
    ("GMD", "Gemadept", True),
    ("VTP", "Viettel Post", True),
    ("VGI", "Viettel Global", True),
    ("CTR", "Viettel Construction", True),
    # Insurance and finance
    ("BVH", "Tập đoàn Bảo Việt", False),
    ("BVH", "Bao Viet Holdings", True),
    ("BMI", "Bảo hiểm Bảo Minh", False),
    ("MIG", "Bảo hiểm Quân đội", False),
    ("EVF", "EVNFinance", True),
    # Securities companies (the symbol alone is not enough for these: they are
    # quoted as analysts far more often than they are the subject)
    ("SSI", "Chứng khoán SSI", False),
    ("SSI", "SSI Securities", True),
    ("", "SSI Research", True),
    ("VND", "Chứng khoán VNDirect", False),
    ("VND", "VNDirect Securities", True),
    ("VCI", "Chứng khoán Vietcap", False),
    ("VCI", "Vietcap Securities", True),
    ("HCM", "Chứng khoán HSC", False),
    ("VIX", "Chứng khoán VIX", False),
    ("SHS", "Chứng khoán Sài Gòn - Hà Nội", False),
    ("MBS", "Chứng khoán MB", False),
    ("VDS", "Chứng khoán Rồng Việt", False),
    ("BSI", "Chứng khoán BIDV", False),
    ("CTS", "Chứng khoán VietinBank", False),
    ("TCX", "Chứng khoán Kỹ Thương", False),
    ("TCX", "TCBS", True),
    ("", "Chứng khoán Vietcombank", False),
    ("BIC", "Bảo hiểm BIDV", False),
    ("VPX", "VPBankS", True),
    ("VPX", "Chứng khoán VPBank", False),
    ("TCX", "Chứng khoán Techcombank", False),
    # Technology
    ("CMG", "Tập đoàn Công nghệ CMC", False),
    ("CMG", "CMC Corp", True),
    ("VNZ", "Tập đoàn VNG", False),
    ("VNZ", "VNG Corporation", True),
    ("YEG", "Yeah1", True),
)

# Tickers whose bare symbol is not enough: the same three letters are an
# ordinary word, a unit, an institution, or a firm that is usually quoted
# rather than reported on. They are linked only when the text says
# "cổ phiếu X", "mã X" or "(HOSE: X)".
CUE_ONLY_SYMBOLS: FrozenSet[str] = frozenset({
    # units, indicators, abbreviations
    "USD", "VND", "CPI", "GDP", "BTC", "NAV",
    "NDT", "PPP", "BOT", "BCC", "MST", "PPT",
    "CSV", "PHP", "PVC", "PLC", "PET", "GAS",
    "OIL", "ICT", "API", "SMS", "POS", "ATM",
    "VAT", "IPO", "ETF", "SMA", "EMA", "RSI",
    "ADX", "ATR", "CNG", "LPG", "LNG", "DTT",
    "CAR", "NIM", "ROE", "ROA", "EPS", "TTF",
    "TOP", "VIP", "HOT", "TIP", "MAX", "PRO",
    "ART", "SEA", "DIY", "MOP", "PAN", "SAM",
    "FOX", "TET", "DAT", "THU", "CAN", "CAT",
    # institutions, places and other companies with the same letters
    "HCM", "MTV", "CEO", "RBC", "SEC", "SBV",
    "BCA", "CNN", "VNA", "EVN", "SJC", "GSM",
    "SCG", "MIC", "VPS", "TTC", "CMC", "AAA",
    "PGS", "VMS", "TNI", "SMB", "APT", "ASP",
    "ALC", "SGC", "DTG", "PCB", "BIC", "TCD",
    # liquid symbols that are also a well-known foreign company or acronym:
    # ABB (the Swiss group), IDC (the research firm), MSN, CMG, EIB (European
    # Investment Bank), NAB (National Australia Bank), SIP, CTR, DRC (Congo),
    # ITC, TCM, PAC, SCS (South China Sea), CRC, GEL, IMP, LAS. Their company
    # names (ABBank, IDICO, Masan, Eximbank, …) still link them.
    "ABB", "IDC", "MSN", "CMG", "EIB", "NAB",
    "SIP", "CTR", "DRC", "ITC", "TCM", "PAC",
    "SCS", "CRC", "GEL", "IMP", "LAS",
})

# Securities companies. They are quoted as analysts far more often than they
# are the subject, so their symbol needs a cue and a mention in a summary alone
# never links the article.
BROKER_SYMBOLS: FrozenSet[str] = frozenset({
    "SSI", "VCI", "MBS", "SHS", "BSI", "VDS",
    "FTS", "CTS", "AGR", "BVS", "VIX", "ORS",
    "VFS", "DSE", "SBS", "APS", "AAS", "TCX",
    "TVS", "EVS", "DSC", "TCI", "PSI", "IVS",
    "HBS", "WSS", "APG", "BMS", "VIG", "PHS",
    "TVB", "CSI", "VUA", "HAC", "ABW", "LPS",
    "VND", "HCM", "VPX", "VCK",
})

# Tickers whose letters name a different, better-known company, so even
# "cổ phiếu VNG" points the wrong way (VNG Corporation trades as VNZ; the
# ticker VNG is a tourism company).
NEVER_SYMBOLS: FrozenSet[str] = frozenset({"VNG"})
