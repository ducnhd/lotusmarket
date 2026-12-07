"""Data compiled into the package: registered company names and liquid tickers."""

from __future__ import annotations

import json
from functools import lru_cache
from importlib.resources import files
from typing import Dict, List, Mapping

from lotusmarket.types import SECTORS, VN30

# Liquid mid-caps beyond types.VN30 and types.SECTORS (sector peers that trade
# enough for a bare symbol in a headline to be trusted).
MID_CAP_LIQUID: List[str] = [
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
]

# Liquid tickers with no sector assigned: two ETFs and companies whose
# business is not classified.
UNCLASSIFIED_LIQUID: List[str] = [
    "E1VFVN30", "FUEVFVND",  # ETFs
    "C69", "CRC", "CTI", "DLG", "EVG", "GEL", "HGT", "HNG", "KOS", "MST",
    "MZG", "NRC", "PPT", "TCX", "TIG", "VPX", "VTZ", "VVS", "YEG",
]


@lru_cache(maxsize=1)
def _load_ticker_names() -> Dict[str, str]:
    text = files(__package__).joinpath("ticker_names.json").read_text(encoding="utf-8")
    return json.loads(text)


def ticker_names() -> Mapping[str, str]:
    """Return ticker -> registered company name (1,600+ listed companies and funds).

    The mapping is shared: callers must not modify it.
    """
    return _load_ticker_names()


def default_liquid() -> List[str]:
    """Tickers whose bare symbol the default tagger trusts.

    types.VN30, every ticker in types.SECTORS, MID_CAP_LIQUID and
    UNCLASSIFIED_LIQUID. Duplicates are harmless.
    """
    out: List[str] = list(VN30)
    for tickers in SECTORS.values():
        out.extend(tickers)
    out.extend(MID_CAP_LIQUID)
    out.extend(UNCLASSIFIED_LIQUID)
    return out
