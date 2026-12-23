package main

import (
	"errors"
	"math"
	"path/filepath"
	"slices"
	"time"
)

// TankEntry records how much oil was in the tank or was delivered.
type TankEntry struct {
	ID        int64    `json:"id"`
	Timestamp int64    `json:"time"`
	Kind      string   `json:"kind"` // refuel or reading
	Amount    float64  `json:"amount,omitempty"`
	Price     float64  `json:"price,omitempty"` // euros per liter
	Level     float64  `json:"level"`           // liters in the tank afterwards
	Meter     *float64 `json:"meter"`           // burner minutes at that time
	Rate      float64  `json:"rate,omitempty"`  // flow rate derived from the reading
}

// OilStatus is the summary for the web interface.
type OilStatus struct {
	TodayL       float64  `json:"today"`
	TodayMinutes float64  `json:"today_minutes"`
	TodayStarts  float64  `json:"today_starts"`
	YesterdayL   float64  `json:"yesterday"`
	MonthL       float64  `json:"month"`
	MonthCost    float64  `json:"month_cost"`
	Average      float64  `json:"average"` // liters per day, last 14 full days
	TankL        *float64 `json:"tank_liters"`
	TankSize     float64  `json:"tank_size"`
	DaysLeft     *int     `json:"days_left"` // days
	Low          bool     `json:"low"`
	FlowRate     float64  `json:"flow_rate"`
	Price        float64  `json:"price"`
	AverageDays  int      `json:"average_days"`
}

// oilStatus expects mu to be held.
func (k *Core) oilStatus(now time.Time) *OilStatus {
	if k.store == nil {
		return nil
	}
	rate := k.e.FlowRate / 60
	o := &OilStatus{FlowRate: k.e.FlowRate, Price: k.e.Price, TankSize: k.e.Tank}
	if k.e.Mode == "demo" && o.TankSize == 0 {
		o.TankSize = 3000
	}
	noon := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, now.Location())
	d, _ := k.store.DayOf(noon)
	o.TodayL, o.TodayMinutes, o.TodayStarts = round(d.Minutes*rate, 2), math.Round(d.Minutes), math.Round(d.Starts)
	d, _ = k.store.DayOf(noon.AddDate(0, 0, -1))
	o.YesterdayL = round(d.Minutes*rate, 2)
	for t := noon; t.Month() == noon.Month(); t = t.AddDate(0, 0, -1) {
		d, _ := k.store.DayOf(t)
		o.MonthL += d.Minutes * rate
	}
	o.MonthL, o.MonthCost = round(o.MonthL, 1), round(o.MonthL*k.e.Price, 2)
	first := k.store.FirstDay()
	for i := 1; i <= 14; i++ {
		t := noon.AddDate(0, 0, -i)
		// The first day is usually incomplete
		if first == "" || t.Format(dayFormat) <= first {
			break
		}
		d, _ := k.store.DayOf(t)
		o.Average += d.Minutes * rate
		o.AverageDays++
	}
	if o.AverageDays > 0 {
		o.Average = round(o.Average/float64(o.AverageDays), 2)
	}
	if l, ok := k.tankLiters(); ok {
		l = round(l, 1)
		o.TankL = &l
		o.Low = k.e.LowOilLimit > 0 && l <= k.e.LowOilLimit
		if o.Average > 0.05 {
			r := int(l / o.Average)
			o.DaysLeft = &r
		}
	}
	return o
}

// tankLiters calculates from the last entry with a known meter reading.
func (k *Core) tankLiters() (float64, bool) {
	z, ok := k.store.MeterReading(kRuntime)
	if len(k.tank) == 0 {
		return 0, false
	}
	t := k.tank[len(k.tank)-1]
	if t.Meter == nil || !ok || z < *t.Meter {
		return t.Level, true
	}
	return max(0, t.Level-(z-*t.Meter)/60*k.e.FlowRate), true
}

// AddTankEntry records a delivery or a reading.
func (k *Core) AddTankEntry(t TankEntry) (TankEntry, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.store == nil {
		return t, errors.New("set up a device or the demo first")
	}
	valid := func(x float64) bool { return x >= 0 && x <= 100000 }
	if !valid(t.Amount) || !valid(t.Level) || !valid(t.Price) {
		return t, errors.New("these numbers are out of range")
	}
	before, known := k.tankLiters()
	switch t.Kind {
	case "refuel":
		if t.Amount == 0 {
			return t, errors.New("please enter the amount delivered")
		}
		if t.Level == 0 {
			t.Level = round(before+t.Amount, 1)
		}
		if t.Price > 0 && k.e.Mode != "demo" {
			// New oil mixes with the rest in the tank, which may have cost a different price
			previous := k.e.Price != 1 || slices.ContainsFunc(k.tank, func(x TankEntry) bool { return x.Price > 0 })
			if rest := t.Level - t.Amount; rest > 0 && known && previous && k.e.Price > 0 {
				k.e.Price = round((rest*k.e.Price+t.Amount*t.Price)/t.Level, 3)
			} else {
				k.e.Price = t.Price
			}
			if err := k.save(); err != nil {
				return t, err
			}
		}
	case "reading":
		t.Amount, t.Price = 0, 0
	default:
		return t, errors.New("unknown kind")
	}
	if k.e.Tank > 0 && t.Level > k.e.Tank {
		return t, errors.New("according to the settings, that does not fit into the tank")
	}
	now := time.Now()
	t.ID, t.Timestamp, t.Rate, t.Meter = now.UnixMilli(), now.Unix(), 0, nil
	if z, ok := k.store.MeterReading(kRuntime); ok {
		t.Meter = &z
		// Two readings yield the actual flow rate
		if n := len(k.tank); t.Kind == "reading" && known && n > 0 && k.tank[n-1].Meter != nil {
			hours := (z - *k.tank[n-1].Meter) / 60
			if used := k.tank[n-1].Level - t.Level; hours >= 10 && used > 0 {
				if r := used / hours; r >= 0.5 && r <= 20 {
					t.Rate = round(r, 2)
				}
			}
		}
	}
	fresh := append(slices.Clone(k.tank), t)
	if err := writeJSON(filepath.Join(k.store.dir, "tank.json"), fresh); err != nil {
		return t, err
	}
	k.tank = fresh
	k.notify()
	return t, nil
}

// DeleteTankEntry removes an entry.
func (k *Core) DeleteTankEntry(id int64) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.store == nil {
		return errors.New("nothing is set up")
	}
	fresh := slices.DeleteFunc(slices.Clone(k.tank), func(t TankEntry) bool { return t.ID == id })
	if err := writeJSON(filepath.Join(k.store.dir, "tank.json"), fresh); err != nil {
		return err
	}
	k.tank = fresh
	k.notify()
	return nil
}

// DayValue is one bar in the consumption chart.
type DayValue struct {
	Date    string   `json:"day"`
	Liters  float64  `json:"liters"`
	Minutes float64  `json:"minutes"`
	Starts  float64  `json:"starts"`
	Outdoor *float64 `json:"outdoor"`
	HasData bool     `json:"has_data"`
}

// Days returns the last n days, oldest first.
func (k *Core) Days(n int) []DayValue {
	store, e := k.activeStore(), k.CurrentSettings()
	if store == nil {
		return []DayValue{}
	}
	now := time.Now()
	out := make([]DayValue, 0, n)
	from := time.Date(now.Year(), now.Month(), now.Day()-n+1, 0, 0, 0, 0, now.Location())
	sums, number := map[string]float64{}, map[string]float64{}
	hours := int((now.Unix() - from.Unix()) / 3600)
	if hours > 8*24 {
		for _, p := range store.History(kOutdoor, from.Unix(), from.Unix()+int64(hours)*3600, hours) {
			if !math.IsNaN(p.Avg) {
				t := time.Unix(p.T, 0).Format(dayFormat)
				sums[t] += p.Avg
				number[t]++
			}
		}
	}
	for t := from; !t.After(now); t = t.AddDate(0, 0, 1) {
		d, exists := store.DayOf(t)
		w := DayValue{Date: t.Format(dayFormat), Liters: round(d.Minutes/60*e.FlowRate, 2), Minutes: math.Round(d.Minutes), Starts: math.Round(d.Starts), HasData: exists}
		if n := number[w.Date]; n > 0 {
			a := round(sums[w.Date]/n, 1)
			w.Outdoor = &a
		}
		out = append(out, w)
	}
	return out
}
