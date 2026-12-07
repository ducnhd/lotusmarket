package fetchers

import (
	"math"
	"testing"
)

func TestParseVCIFundamentals_Valid(t *testing.T) {
	// Rows deliberately out of order: the latest quarter and bar must win.
	ratios := `{"data":[
		{"yearReport":2026,"quarter":3,"marketCap":116668881335700,"pe":7.25,"pb":1.125,"dividendYield":0.0734},
		{"yearReport":2026,"quarter":2,"marketCap":1,"pe":99,"pb":99,"dividendYield":0}]}`
	prices := `{"data":[
		{"openPrice":19850,"highPrice":20100,"lowPrice":19750,"closingPrice":20300,"tradingTime":1796342400},
		{"openPrice":1,"highPrice":1,"lowPrice":1,"closingPrice":1,"tradingTime":1796256000}]}`
	q, err := parseVCIFundamentals([]byte(ratios), []byte(prices), "ACB")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if q.Date != "2026-12-04" {
		t.Errorf("Date = %q, want 2026-12-04", q.Date)
	}
	if q.Close != 20300 || q.PE != 7.25 || q.PB != 1.125 {
		t.Errorf("Close/PE/PB = %v/%v/%v", q.Close, q.PE, q.PB)
	}
	if math.Abs(q.EPS-2800) > 1e-6 {
		t.Errorf("EPS = %v, want 2800", q.EPS)
	}
	if math.Abs(q.BVPS-20300/1.125) > 1e-6 {
		t.Errorf("BVPS = %v", q.BVPS)
	}
	if math.Abs(q.DividendYield-7.34) > 1e-9 {
		t.Errorf("DividendYield = %v, want 7.34", q.DividendYield)
	}
}

func TestParseVCIFundamentals_Empty(t *testing.T) {
	// Vietcap answers an unknown ticker with HTTP 200 and an empty list.
	_, err := parseVCIFundamentals([]byte(`{"data":[]}`), []byte(`{"data":[]}`), "ZZZZ")
	if err == nil {
		t.Fatal("want error for empty data")
	}
}

func TestParseVCIFundamentals_ZeroPE(t *testing.T) {
	q, err := parseVCIFundamentals(
		[]byte(`{"data":[{"yearReport":2026,"quarter":3,"pe":0,"pb":0}]}`),
		[]byte(`{"data":[{"closingPrice":10000,"tradingTime":1796342400}]}`), "XYZ")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if q.EPS != 0 || q.BVPS != 0 {
		t.Errorf("EPS/BVPS = %v/%v, want 0/0", q.EPS, q.BVPS)
	}
}
