package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const marketResponse = `{"Values":[{"date":1797897600000,"value":157.13231013371393},{"date":1797984000000,"value":156.57384667029748}],"Currency":"€","ProductName":"Heizöl Standard Schwefelarm","ChartName":"Heizöl","ChartUnit":"100 Liter","CurrentPrice":156.57769188514123,"ChangePercent":-0.35}`

func TestParseMarketPrice(t *testing.T) {
	m, err := parseMarketPrice(strings.NewReader(marketResponse), time.Unix(1797984000, 0))
	if err != nil || m.Price != 1.5658 || len(m.History) != 2 || m.History[1] != [2]float64{1797984000, 1.5657} {
		t.Fatal(m, err)
	}
	for _, s := range []string{"<html>", "{}", strings.Replace(marketResponse, "100 Liter", "Liter", 1), strings.Replace(marketResponse, "156.57769", "0.0", 1)} {
		if _, err := parseMarketPrice(strings.NewReader(s), time.Now()); err == nil {
			t.Fatal("should have been rejected:", s)
		}
	}
}

func TestMarketPriceIsOptIn(t *testing.T) {
	n := make(chan string, 9)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n <- r.URL.RawQuery
		w.Write([]byte(marketResponse))
	}))
	defer s.Close()
	k, err := NewCore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancelFn := context.WithCancel(context.Background())
	finished := make(chan struct{})
	go func() { k.RunMarketPrice(ctx, s.URL); close(finished) }()
	time.Sleep(200 * time.Millisecond)
	if len(n) != 0 || k.Market() != nil {
		t.Fatal("fetched without consent")
	}
	k.Update(func(e *Settings) { e.MarketPriceEnabled = true })
	for i := 0; k.Market() == nil && i < 50; i++ {
		time.Sleep(100 * time.Millisecond)
	}
	time.Sleep(1200 * time.Millisecond)
	if k.Market() == nil || len(n) != 1 {
		t.Fatal("requests:", len(n))
	}
	cancelFn()
	<-finished
}

func TestPriceIsBlended(t *testing.T) {
	k, err := NewCore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	k.store = fresh(t)
	refill := func(e TankEntry) {
		if _, err := k.AddTankEntry(e); err != nil {
			t.Fatal(err)
		}
	}
	refill(TankEntry{Kind: "refuel", Amount: 1000, Price: 1.10, Level: 1000})
	if k.e.Price != 1.10 {
		t.Fatal(k.e.Price)
	}
	refill(TankEntry{Kind: "refuel", Amount: 1000, Price: 1.50})
	if k.e.Price != 1.3 {
		t.Fatal(k.e.Price)
	}
}
