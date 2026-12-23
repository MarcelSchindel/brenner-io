package main

import (
	"math"
	"testing"
	"time"
)

func fresh(t *testing.T) *Store {
	t.Helper()
	s, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func TestMeterIsSpreadOverDays(t *testing.T) {
	s := fresh(t)
	a := time.Date(2026, 12, 20, 22, 0, 0, 0, time.Local)
	s.CountMeter(a, kRuntime, 1000)
	s.CountMeter(a.Add(4*time.Hour), kRuntime, 1080) // two hours on each day
	for _, day := range []int{20, 21} {
		if d, _ := s.DayOf(time.Date(2026, 12, day, 12, 0, 0, 0, time.Local)); math.Abs(d.Minutes-40) > 0.01 {
			t.Errorf("day %d: got %v, want 40 minutes", day, d.Minutes)
		}
	}
	s.CountMeter(a.Add(5*time.Hour), kRuntime, 5)      // jumped back
	s.CountMeter(a.Add(6*time.Hour), kRuntime, 900000) // impossible
	if d, _ := s.DayOf(a.Add(12 * time.Hour)); math.Abs(d.Minutes-40) > 0.01 {
		t.Errorf("jumps were counted: %v", d.Minutes)
	}
}

func TestHistoryAndGaps(t *testing.T) {
	s := fresh(t)
	a := time.Date(2026, 12, 20, 10, 0, 0, 0, time.Local)
	s.Record(a, "x", 10, false)
	s.Record(a.Add(30*time.Second), "x", 20, false)
	s.MarkGap(a.Add(60 * time.Second))
	ps := s.History("x", a.Unix(), a.Unix()+600, 10)
	if len(ps) != 10 || ps[0].Avg != 15 || ps[0].Min != 10 || ps[0].Max != 20 {
		t.Fatalf("wrong average: %+v", ps[0])
	}
	for _, p := range ps[1:] {
		if !math.IsNaN(p.Avg) {
			t.Fatalf("nothing may follow the interruption: %+v", p)
		}
	}
}

func TestHourlyValuesAfterRestart(t *testing.T) {
	dir := t.TempDir()
	a := time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)
	s, _ := NewStore(dir)
	for m := range 60 * 24 * 12 {
		s.Record(a.Add(time.Duration(m)*time.Minute), "x", float64(m/60%24), false)
	}
	s.Maintain(a.AddDate(0, 0, 6))
	s.Close()
	s, _ = NewStore(dir)
	s.Maintain(a.AddDate(0, 0, 12).Add(time.Hour))
	ps := s.History("x", a.Unix(), a.AddDate(0, 0, 12).Unix(), 12*24)
	for i, p := range ps {
		if math.Abs(p.Avg-float64(i%24)) > 0.2 {
			t.Fatalf("hour %d: %v", i, p.Avg)
		}
	}
	s.Maintain(a.AddDate(0, 0, 60))
	if n := len(s.rawDays()); n != 0 {
		t.Errorf("%d old days not deleted", n)
	}
	s.Close()
}

func TestBurnerRuns(t *testing.T) {
	s := fresh(t)
	a := time.Now().Add(-3 * time.Hour)
	s.Record(a, kBurner, 0, true)
	s.Record(a.Add(10*time.Minute), kBurner, 1, true)
	s.Record(a.Add(18*time.Minute), kBurner, 0, true)
	s.Record(time.Now().Add(-time.Minute), kBurner, 1, true)
	l := s.BurnerRuns(a.Unix(), time.Now().Unix())
	if len(l) != 2 || l[0].End-l[0].Start != 480 || l[1].End != 0 {
		t.Errorf("wrong runs: %+v", l)
	}
}

func TestFirmwareOptions(t *testing.T) {
	valid := defaultFirmware()
	if err := valid.validate(); err != nil {
		t.Fatal(err)
	}
	for _, f := range []func(*FirmwareOptions){
		func(f *FirmwareOptions) { f.Name = "../x" }, func(f *FirmwareOptions) { f.Name = "Upper" },
		func(f *FirmwareOptions) { f.DisplayName = "a\"\nb: c" }, func(f *FirmwareOptions) { f.StaticIP = "192.168.1.500" },
	} {
		x := defaultFirmware()
		f(&x)
		if x.validate() == nil {
			t.Errorf("should have been rejected: %+v", x)
		}
	}
}

func TestPassword(t *testing.T) {
	h := hashPassword("Pässword1")
	if !passwordMatches("Pässword1", h) || passwordMatches("Pässword2", h) || passwordMatches("", "") {
		t.Error("password check is wrong")
	}
}
