package main

import (
	"context"
	"math"
	"math/rand/v2"
	"time"
)

// Demo mode: a made-up boiler, so everything can be explored without hardware.

type demoBoiler struct {
	boiler, exhaust, hotWater float64
	minutes, starts           float64
	on, dhw                   bool
	since                     time.Time
	r                         *rand.Rand
}

var demoReadings = []Reading{
	{Name: "EMS bus", Kind: "binary"}, {Name: "Burner", Kind: "binary"}, {Name: "Fan", Kind: "binary"},
	{Name: "Ignition", Kind: "binary"}, {Name: "Oil preheater", Kind: "binary"}, {Name: "Boiler pump", Kind: "binary"},
	{Name: "Circulation pump", Kind: "binary"}, {Name: "Hot water heating", Kind: "binary"},
	{Name: "Status code", Kind: "text"}, {Name: "Fault", Kind: "text"},
	{Name: "Boiler temperature", Kind: "number", Unit: "°C", Decimals: 1}, {Name: "Boiler target temperature", Kind: "number", Unit: "°C"},
	{Name: "Exhaust temperature", Kind: "number", Unit: "°C", Decimals: 1}, {Name: "Flame current", Kind: "number", Unit: "µA", Decimals: 1},
	{Name: "Burner starts", Kind: "number"}, {Name: "Burner runtime", Kind: "number", Unit: "min"},
	{Name: "Outdoor temperature", Kind: "number", Unit: "°C", Decimals: 1}, {Name: "Hot water temperature", Kind: "number", Unit: "°C", Decimals: 1},
	{Name: "Hot water target temperature", Kind: "number", Unit: "°C"}, {Name: "Flow target circuit 1", Kind: "number", Unit: "°C"},
	{Name: "Room target circuit 1", Kind: "number", Unit: "°C", Decimals: 1}, {Name: "Receive errors", Kind: "number"},
}

func demoOutdoor(t time.Time) float64 {
	day := float64(t.Unix()) / 86400
	hours := float64(t.Hour()) + float64(t.Minute())/60
	return round(4+4.5*math.Sin(day/5.3)+2*math.Sin(day/1.9)+3*math.Sin((hours-9)/24*2*math.Pi), 1)
}

func (d *demoBoiler) step(t time.Time, seconds float64) map[string]any {
	a := demoOutdoor(t)
	night := t.Hour() < 6 || t.Hour() >= 22
	room := 21.0
	if night {
		room = 17
	}
	flow := math.Round(room + (room-a)*1.35 + 4)
	target := flow + 8
	if d.hotWater < 46 && !night {
		d.dhw = true
	} else if d.hotWater > 55 {
		d.dhw = false
	}
	if d.dhw {
		target = 68
	}
	m := seconds / 60
	draw := 0.02
	if h := t.Hour(); h == 6 || h == 7 || h == 19 {
		draw = 0.11
	}
	d.hotWater -= draw * m
	loss := 0.012 * (d.boiler - a) * (room - a) / 18
	if d.dhw {
		loss += 0.5
		d.hotWater += 0.55 * m
	}
	d.boiler -= loss * m
	exhaustTarget := math.Max(a, 45)
	if d.on {
		d.boiler += 1.75 * m
		exhaustTarget = 150 + d.boiler*0.15
		d.minutes += m
	}
	d.exhaust += (exhaustTarget - d.exhaust) * (1 - math.Exp(-m/2.2))
	if !d.on && d.boiler < target-5 {
		d.on, d.since = true, t
		d.starts++
	} else if d.on && d.boiler > target+5 {
		d.on, d.since = false, t
	}
	code := "0Y"
	if d.on {
		code = "-H"
	}
	stream := 0.0
	if d.on {
		stream = round(42+d.r.Float64()*3, 1)
	}
	return map[string]any{
		"ems_bus": true, kBurner: d.on, "fan": d.on, "ignition": d.on && t.Sub(d.since) < 15*time.Second,
		"oil_preheater": d.on, "boiler_pump": !night || a < 3, "circulation_pump": t.Hour() == 6 || t.Hour() == 18,
		"hot_water_heating": d.dhw, "status_code": code, kFault: "none",
		"boiler_temperature": round(d.boiler, 1), "boiler_target_temperature": target, "exhaust_temperature": round(d.exhaust, 1), "flame_current": stream,
		kStarts: d.starts, kRuntime: math.Floor(d.minutes), kOutdoor: a, "hot_water_temperature": round(d.hotWater, 1),
		"hot_water_target_temperature": 55.0, "flow_target_circuit_1": flow, "room_target_circuit_1": room, "receive_errors": 0.0,
	}
}

func newDemoBoiler(t time.Time) *demoBoiler {
	return &demoBoiler{boiler: 52, exhaust: 60, hotWater: 50, minutes: 148210, starts: 18090, since: t, r: rand.New(rand.NewPCG(1, 2))}
}

var demoLast *demoBoiler

// demoBackfill makes up 60 days of history, the last 8 of them with raw readings.
func demoBackfill(store *Store, now time.Time) []TankEntry {
	start := now.AddDate(0, 0, -60)
	start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, start.Location())
	d := newDemoBoiler(start)
	initial := d.minutes
	for t := start; t.Before(now); t = t.Add(time.Minute) {
		for k, w := range d.step(t, 60) {
			switch v := w.(type) {
			case bool:
				z := 0.0
				if v {
					z = 1
				}
				if k == kBurner || now.Sub(t) < 8*24*time.Hour {
					store.Record(t, k, z, true)
				}
			case float64:
				store.Record(t, k, v, false)
			}
			if t.Minute()%10 == 0 && (k == kRuntime || k == kStarts) {
				store.CountMeter(t, k, w.(float64))
			}
		}
	}
	store.Maintain(now)
	store.Event(now.AddDate(0, 0, -12), "fault", "Fault 6A 577 (class 10)")
	store.Event(now.AddDate(0, 0, -12).Add(25*time.Minute), "resolved", "Fault 6A 577 (class 10) cleared")
	demoLast = d
	return []TankEntry{{ID: 1, Timestamp: start.Unix(), Kind: "refuel", Amount: 1500, Price: 1.02, Level: 2650, Meter: &initial}}
}

func (k *Core) demo(ctx context.Context) {
	k.mu.Lock()
	for _, w := range demoReadings {
		w.number = math.NaN()
		k.readings[slug(w.Name)] = &w
	}
	k.mu.Unlock()
	k.setConnection(ConnectionStatus{State: "demo", Text: "Made-up values", Name: "Demo boiler"})
	d := demoLast
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	for {
		now := time.Now()
		for key, w := range d.step(now, 2) {
			k.setReading(now, key, w)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
