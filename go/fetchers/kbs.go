package fetchers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/ducnhd/lotusmarket/go/types"
)

// KBS fundamentals used to come from kbbuddywts.kbsec.com.vn, which now
// blocks public requests (issue #1). The data is now read from Vietcap
// IQ-Insight, the same free backend as VCIDividends. The function name and
// return type are kept so existing callers keep working.
const vciIQCompanyURL = "https://iq.vietcap.com.vn/api/iq-insight-service/v1/company"

type vciRatioRow struct {
	YearReport    int     `json:"yearReport"`
	Quarter       int     `json:"quarter"`
	MarketCap     float64 `json:"marketCap"`
	PE            float64 `json:"pe"`
	PB            float64 `json:"pb"`
	DividendYield float64 `json:"dividendYield"` // fraction: 0.073 = 7.3%
}

type vciPriceBar struct {
	Open        float64 `json:"openPrice"`
	High        float64 `json:"highPrice"`
	Low         float64 `json:"lowPrice"`
	Close       float64 `json:"closingPrice"`
	TradingTime int64   `json:"tradingTime"` // unix seconds, 00:00 UTC of the trading day
}

// KBS returns the latest fundamentals for a ticker: P/E, P/B, EPS, BVPS,
// market cap, dividend yield (%) and the latest daily OHLC in VND.
// EPS and BVPS are derived as Close/PE and Close/PB. Beta and Volume are not
// provided by the source and are left at 0.
func KBS(ctx context.Context, ticker string) (*types.KBSQuote, error) {
	ticker = strings.ToUpper(ticker)
	client := &http.Client{Timeout: 15 * time.Second}

	ratioBody, err := vciGet(ctx, client, fmt.Sprintf("%s/%s/statistics-financial", vciIQCompanyURL, ticker))
	if err != nil {
		return nil, fmt.Errorf("fundamentals %s ratios: %w", ticker, err)
	}
	priceBody, err := vciGet(ctx, client, fmt.Sprintf("%s/%s/price-chart?lengthReport=1", vciIQCompanyURL, ticker))
	if err != nil {
		return nil, fmt.Errorf("fundamentals %s price: %w", ticker, err)
	}
	return parseVCIFundamentals(ratioBody, priceBody, ticker)
}

func vciGet(ctx context.Context, client *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 lotusmarket")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	return body, nil
}

func parseVCIFundamentals(ratioBody, priceBody []byte, ticker string) (*types.KBSQuote, error) {
	var ratios struct {
		Data []vciRatioRow `json:"data"`
	}
	if err := json.Unmarshal(ratioBody, &ratios); err != nil {
		return nil, fmt.Errorf("parse ratios: %w", err)
	}
	var prices struct {
		Data []vciPriceBar `json:"data"`
	}
	if err := json.Unmarshal(priceBody, &prices); err != nil {
		return nil, fmt.Errorf("parse price: %w", err)
	}
	if len(ratios.Data) == 0 || len(prices.Data) == 0 {
		return nil, fmt.Errorf("no fundamentals data for %s", ticker)
	}

	r := ratios.Data[0]
	for _, row := range ratios.Data[1:] {
		if row.YearReport > r.YearReport || (row.YearReport == r.YearReport && row.Quarter > r.Quarter) {
			r = row
		}
	}
	p := prices.Data[0]
	for _, bar := range prices.Data[1:] {
		if bar.TradingTime > p.TradingTime {
			p = bar
		}
	}

	q := &types.KBSQuote{
		Date:          time.Unix(p.TradingTime, 0).UTC().Format("2006-01-02"),
		Open:          p.Open,
		High:          p.High,
		Low:           p.Low,
		Close:         p.Close,
		MarketCap:     r.MarketCap,
		PE:            r.PE,
		PB:            r.PB,
		DividendYield: r.DividendYield * 100,
	}
	if r.PE > 0 {
		q.EPS = p.Close / r.PE
	}
	if r.PB > 0 {
		q.BVPS = p.Close / r.PB
	}
	return q, nil
}
