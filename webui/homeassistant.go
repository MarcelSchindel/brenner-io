package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// MQTTAccess describes the broker through which Home Assistant receives tank level, days left and cost.
// Boiler readings are independent of this, Home Assistant gets them directly from the device.
type MQTTAccess struct {
	Enabled  bool   `json:"enabled"`
	Address  string `json:"address"` // name or IP, optionally with a port
	Username string `json:"username"`
	Password string `json:"password"`
}

type HAStatus struct {
	State string `json:"state"` // off, waiting, connected, disconnected
	Text  string `json:"text"`
}

// haID tells installations apart and stays the same across restarts.
func (k *Core) haID() string {
	return fmt.Sprintf("brennerio_%x", sha256.Sum256([]byte("ha|"+k.CurrentSettings().SecretKey)))[:18]
}

type haTopics struct{ device, state, availability string }

func topicsFor(id string) haTopics {
	return haTopics{"homeassistant/device/" + id + "/config", "brennerio/" + id + "/state", "brennerio/" + id + "/availability"}
}

type haValue struct {
	name, icon, unit, class, kind string // kind: state_class
	decimals                      int
	value                         any
	exists                        bool // otherwise it does not show up in Home Assistant
}

// haValues collects what only the web interface knows. ok is false until a real boiler is set up.
func (k *Core) haValues(includeDemo bool) (map[string]haValue, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	// Made-up demo values have no place in Home Assistant unless they are clearly marked as a demo there
	if k.store == nil || k.e.Mode != "device" && !(includeDemo && k.e.Mode == "demo") {
		return nil, false
	}
	o := k.oilStatus(time.Now())
	orNil := func(p *float64) any {
		if p == nil {
			return nil
		}
		return *p
	}
	w := map[string]haValue{
		"tank":         {"Oil in tank", "mdi:storage-tank", "L", "volume_storage", "measurement", 0, orNil(o.TankL), true},
		"days_left":    {"Oil lasts for", "mdi:calendar-clock", "d", "duration", "measurement", 0, nil, true},
		"today":        {"Oil used today", "mdi:oil", "L", "volume", "total_increasing", 1, o.TodayL, true},
		"month":        {"Oil used this month", "mdi:oil", "L", "volume", "total_increasing", 1, o.MonthL, true},
		"month_cost":   {"Heating cost this month", "mdi:cash", "EUR", "monetary", "", 2, o.MonthCost, o.Price > 0},
		"average":      {"Average oil use per day", "mdi:chart-line", "L/d", "", "measurement", 1, nil, true},
		"price":        {"Price of oil in tank", "mdi:currency-eur", "EUR/L", "", "measurement", 2, o.Price, o.Price > 0},
		"market_price": {"Heating oil price today", "mdi:tag", "EUR/L", "", "measurement", 2, nil, k.e.MarketPriceEnabled},
		"fill_level":   {"Tank fill level", "mdi:gauge", "%", "", "measurement", 0, nil, o.TankSize > 0},
		"low_oil":      {"Oil running low", "", "", "problem", "", 0, nil, k.e.LowOilLimit > 0},
	}
	assign := func(n string, x any) { v := w[n]; v.value = x; w[n] = v }
	if o.DaysLeft != nil {
		assign("days_left", *o.DaysLeft)
	}
	if o.AverageDays > 0 {
		assign("average", o.Average)
	}
	if k.market != nil && k.market.Price > 0 {
		assign("market_price", k.market.Price)
	}
	if o.TankL != nil {
		if o.TankSize > 0 {
			assign("fill_level", round(*o.TankL/o.TankSize*100, 0))
		}
		assign("low_oil", o.Low)
	}
	return w, true
}

// haDiscovery describes the device for MQTT discovery, haState carries its values.
func haDiscovery(id string, w map[string]haValue) []byte {
	t, parts := topicsFor(id), map[string]any{}
	for n, x := range w {
		p := "sensor"
		if n == "low_oil" {
			p = "binary_sensor"
		}
		if !x.exists {
			parts[n] = map[string]any{"platform": p} // platform only: Home Assistant removes the entity
			continue
		}
		c := map[string]any{"platform": p, "name": x.name, "unique_id": id + "_" + n, "value_template": "{{ value_json." + n + " }}"}
		if p == "binary_sensor" {
			c["value_template"] = "{{ 'None' if value_json.low_oil is none else 'ON' if value_json.low_oil else 'OFF' }}"
		} else {
			c["unit_of_measurement"], c["suggested_display_precision"] = x.unit, x.decimals
		}
		for field, s := range map[string]string{"icon": x.icon, "device_class": x.class, "state_class": x.kind} {
			if s != "" {
				c[field] = s
			}
		}
		parts[n] = c
	}
	b, _ := json.Marshal(map[string]any{
		"device": map[string]any{"identifiers": []string{id}, "name": "Brenner:IO", "manufacturer": "Marcel Schindel", "model": "Web interface", "sw_version": version},
		"origin": map[string]any{"name": "Brenner:IO", "sw_version": version}, "components": parts,
		"state_topic": t.state, "availability_topic": t.availability, "payload_available": "online", "payload_not_available": "offline",
	})
	return b
}

func haState(w map[string]haValue) []byte {
	m := map[string]any{}
	for n, x := range w {
		if x.exists {
			m[n] = x.value
		}
	}
	b, _ := json.Marshal(m)
	return b
}

func (k *Core) setHAStatus(state, text string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if n := (HAStatus{state, text}); k.ha != n {
		k.ha = n
		k.notify()
	}
}

// RunHA keeps Home Assistant up to date while the connection is enabled.
func (k *Core) RunHA(ctx context.Context) {
	id := k.haID()
	sleep := func(d time.Duration, fresh <-chan struct{}) {
		select {
		case <-ctx.Done():
		case <-fresh:
		case <-time.After(d):
		}
	}
	pause := time.Duration(0)
	for ctx.Err() == nil {
		fresh, z := k.Changed(), k.CurrentSettings().MQTT
		if !z.Enabled {
			k.setHAStatus("off", "")
			pause = 0
			sleep(time.Hour, fresh)
			continue
		}
		v, err := mqttConnect(z, id, topicsFor(id).availability, "offline")
		if err != nil {
			k.setHAStatus("disconnected", err.Error())
			pause = min(pause*2+5*time.Second, 2*time.Minute)
			for to := time.Now().Add(pause); ctx.Err() == nil && time.Now().Before(to) && k.CurrentSettings().MQTT == z; {
				sleep(time.Second, nil)
			}
			continue
		}
		pause = 0
		k.haSession(ctx, v, z, id)
	}
}

func (k *Core) haSession(ctx context.Context, v *mqttConn, z MQTTAccess, id string) {
	defer v.Close()
	t := topicsFor(id)
	var loggedIn, status []byte
	exists := ""
	logf := func(s string) {
		if exists != s && v.PublishRetained(t.availability, []byte(s)) == nil {
			exists = s
		}
	}
	for {
		fresh := k.Changed()
		if j := k.CurrentSettings().MQTT; j != z {
			if !j.Enabled || j.Address != z.Address {
				// Empty messages remove the device from Home Assistant and its remains from the broker
				for _, x := range []string{t.device, t.state, t.availability} {
					v.PublishRetained(x, nil)
				}
			}
			v.Disconnect()
			return
		}
		if w, ok := k.haValues(false); ok {
			if a := haDiscovery(id, w); !bytes.Equal(a, loggedIn) && v.PublishRetained(t.device, a) == nil {
				loggedIn = a
			}
			if s := haState(w); !bytes.Equal(s, status) && v.PublishRetained(t.state, s) == nil {
				status = s
			}
			logf("online")
			k.setHAStatus("connected", "")
		} else {
			logf("offline")
			k.setHAStatus("waiting", "Connected. Values will arrive once your real boiler is set up, demo values are kept out.")
		}
		select {
		case <-ctx.Done():
			logf("offline")
			v.Disconnect()
			return
		case <-v.done:
			return
		case <-fresh:
		case <-time.After(5 * time.Minute): // midnight and end of month
			continue
		}
		// At most every five seconds, unless the credentials change
		for i := 0; i < 10 && ctx.Err() == nil && k.CurrentSettings().MQTT == z; i++ {
			time.Sleep(500 * time.Millisecond)
		}
	}
}

func newHAToken() string {
	return "bio_" + strings.NewReplacer("+", "", "/", "", "=", "").Replace(randomString(40))
}

// haPaths are the only routes the integration may read with its key.
var haPaths = map[string]bool{"/api/ha": true, "/api/history": true, "/api/burner-runs": true, "/api/days": true, "/api/market-price": true}

func (s *Server) haAuthorized(r *http.Request) bool {
	t, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	target := s.k.CurrentSettings().HAToken
	return ok && r.Method == http.MethodGet && haPaths[r.URL.Path] && target != "" && subtle.ConstantTimeCompare([]byte(t), []byte(target)) == 1
}

// haData is everything the integration needs for entities and dashboard.
func (s *Server) haData(http.ResponseWriter, *http.Request) (any, error) {
	k := s.k
	s.haSeen.Store(time.Now().Unix())
	oil, _ := k.haValues(true)
	type value struct {
		Name     string `json:"name"`
		Icon     string `json:"icon"`
		Unit     string `json:"unit"`
		Class    string `json:"class"`
		Kind     string `json:"kind"`
		Decimals int    `json:"decimals"`
		Reading  any    `json:"value"`
	}
	o := map[string]value{}
	for n, w := range oil {
		if w.exists {
			o[n] = value{w.name, w.icon, w.unit, w.class, w.kind, w.decimals, w.value}
		}
	}
	id := k.haID()
	k.mu.Lock()
	defer k.mu.Unlock()
	readings := map[string]Reading{}
	for n, w := range k.readings {
		readings[n] = *w
	}
	z := map[string]any{"id": id, "version": version, "mode": k.e.Mode, "connection": k.link, "values": readings, "oil": o, "tank_size": 0.0, "time": time.Now().Unix(), "burner_since": 0}
	if st := k.oilStatus(time.Now()); st != nil {
		z["tank_size"] = st.TankSize
	}
	if b := k.readings[kBurner]; b != nil {
		z["burner_since"] = b.Timestamp
	}
	return z, nil
}

func (s *Server) haRenewToken(http.ResponseWriter, *http.Request) (any, error) {
	err := s.k.Update(func(e *Settings) { e.HAToken = newHAToken() })
	return s.settings(), err
}
