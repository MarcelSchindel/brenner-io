package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMQTTPacketLength(t *testing.T) {
	for _, n := range []int{0, 127, 128, 16383, 16384, 60000} {
		k, b, err := mqttRead(bufio.NewReader(bytes.NewReader(mqttPacket(0x31, make([]byte, n)))))
		if err != nil || k != 0x31 || len(b) != n {
			t.Fatal(n, len(b), err)
		}
	}
}

func TestDemoStaysOut(t *testing.T) {
	k, err := NewCore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	k.store, k.e.Mode = fresh(t), "demo"
	if _, ok := k.haValues(false); ok {
		t.Fatal("demo values would reach Home Assistant")
	}
	k.e.Mode = "device"
	w, ok := k.haValues(false)
	if !ok || w["tank"].value != nil || w["market_price"].exists {
		t.Fatal(w)
	}
	var a struct{ Components map[string]map[string]any }
	if err := json.Unmarshal(haDiscovery("x", w), &a); err != nil || len(a.Components["market_price"]) != 1 || a.Components["tank"]["unique_id"] != "x_tank" {
		t.Fatal(a, err)
	}
}

func TestIntegrationIsReadOnly(t *testing.T) {
	k, err := NewCore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	k.Update(func(e *Settings) { e.Password = "x$y" })
	h := NewWebServer(k, NewWorkshop(t.TempDir(), "", "does-not-exist"), false, "")
	for _, f := range []struct {
		kind, dir, token string
		code             int
	}{
		{"GET", "/api/ha", k.CurrentSettings().HAToken, 200}, {"GET", "/api/ha", "wrong", 401}, {"GET", "/api/ha", "", 401},
		{"GET", "/api/days", k.CurrentSettings().HAToken, 200}, {"GET", "/api/settings", k.CurrentSettings().HAToken, 401},
		{"GET", "/api/firmware", k.CurrentSettings().HAToken, 401}, {"POST", "/api/ha/token", k.CurrentSettings().HAToken, 401}, {"POST", "/api/tank", k.CurrentSettings().HAToken, 401},
	} {
		r := httptest.NewRequest(f.kind, f.dir, strings.NewReader("{}"))
		r.Header.Set("Content-Type", "application/json")
		if f.token != "" {
			r.Header.Set("Authorization", "Bearer "+f.token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != f.code {
			t.Errorf("%s %s with %q: got %d, want %d", f.kind, f.dir, f.token, w.Code, f.code)
		}
	}
}
