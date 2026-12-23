package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"
)

// MarketPrice is the average heating oil price in Germany including its history.
type MarketPrice struct {
	FetchedAt int64        `json:"fetched_at"` // last successful request
	Price     float64      `json:"price"`      // euros per liter
	History   [][2]float64 `json:"history"`    // Unix time, euros per liter
	Failure   string       `json:"error,omitempty"`
}

// The endpoint behind the price chart of HeizOel24. It is undocumented and may change,
// hence opt-in, one request per day and strict validation.
const marketURL = "https://www.heizoel24.de/api/chartapi/GetAveragePriceHistory"

func fetchMarketPrice(ctx context.Context, sourceURL string, now time.Time) (*MarketPrice, error) {
	ctx, cancelFn := context.WithTimeout(ctx, 20*time.Second)
	defer cancelFn()
	q := url.Values{"countryId": {"1"}, "minDate": {now.AddDate(-1, 0, 0).Format(dayFormat)}, "maxDate": {now.Format(dayFormat)}}
	r, err := http.NewRequestWithContext(ctx, "GET", sourceURL+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	r.Header.Set("User-Agent", "Brenner-IO/"+version+" (private display, one request per day)")
	r.Header.Set("Accept", "application/json")
	a, err := http.DefaultClient.Do(r)
	if err != nil {
		return nil, errors.New("HeizOel24 cannot be reached")
	}
	defer a.Body.Close()
	if a.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HeizOel24 answered with error %d", a.StatusCode)
	}
	return parseMarketPrice(io.LimitReader(a.Body, 1<<20), now)
}

func parseMarketPrice(r io.Reader, now time.Time) (*MarketPrice, error) {
	var z struct {
		Values []struct {
			Date  int64
			Value float64
		}
		CurrentPrice float64
		ChartUnit    string
		Currency     string
	}
	changedFormat := errors.New("HeizOel24 no longer delivers prices in the known format")
	if json.NewDecoder(r).Decode(&z) != nil || !strings.HasPrefix(z.ChartUnit, "100 L") || z.Currency != "€" {
		return nil, changedFormat
	}
	valid := func(p float64) bool { return p >= 20 && p <= 500 }
	m := &MarketPrice{FetchedAt: now.Unix(), Price: round(z.CurrentPrice/100, 4)}
	for _, v := range z.Values {
		if valid(v.Value) {
			m.History = append(m.History, [2]float64{float64(v.Date / 1000), round(v.Value/100, 4)})
		}
	}
	if !valid(z.CurrentPrice) || len(m.History) == 0 {
		return nil, changedFormat
	}
	return m, nil
}

// RunMarketPrice fetches the price once a day while enabled. After an error it waits three hours.
func (k *Core) RunMarketPrice(ctx context.Context, sourceURL string) {
	file := filepath.Join(k.dir, "market_price.json")
	var m MarketPrice
	if readJSON(file, &m) == nil {
		k.setMarketPrice(&m)
	}
	var next time.Time
	if m.FetchedAt > 0 {
		next = time.Unix(m.FetchedAt, 0).Add(24 * time.Hour)
	}
	for ctx.Err() == nil {
		fresh := k.Changed()
		if k.CurrentSettings().MarketPriceEnabled && !time.Now().Before(next) {
			f, err := fetchMarketPrice(ctx, sourceURL, time.Now())
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				logf("heating oil price: %v", err)
				m.Failure, next = err.Error(), time.Now().Add(3*time.Hour)
			} else {
				m, next = *f, time.Now().Add(24*time.Hour)
				if err := writeJSON(file, m); err != nil {
					logf("heating oil price: %v", err)
				}
			}
			c := m
			k.setMarketPrice(&c)
			continue
		}
		select {
		case <-ctx.Done():
		case <-fresh: // may just have been enabled
			select {
			case <-ctx.Done():
			case <-time.After(time.Second):
			}
		case <-time.After(time.Hour):
		}
	}
}

func (k *Core) setMarketPrice(m *MarketPrice) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.market = m
	k.notify()
}

// Market returns the price, nil if disabled or not available yet.
func (k *Core) Market() *MarketPrice {
	k.mu.Lock()
	defer k.mu.Unlock()
	if !k.e.MarketPriceEnabled {
		return nil
	}
	return k.market
}
