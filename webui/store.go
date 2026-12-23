package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Store keeps readings in plain text files:
//
//	history/2026-12-23.txt  one "unixtime key value" per line, 40 days
//	hours/2026-12.txt       one "unixtime key average min max" per line, forever
//	days.json               burner minutes and starts per day, forever
//	events.txt              faults and lost connections
type Store struct {
	mu      sync.Mutex
	dir     string
	file    *os.File
	fileDay string
	last    map[string]lastReading
	status  status
}

type lastReading struct {
	value float64
	at    int64
}

type status struct {
	HourDone int64                 `json:"hour"` // hourly values are calculated up to here
	Meters   map[string]meterState `json:"meter"`
	Days     map[string]*DayTotal  `json:"days"`
}

type meterState struct {
	Reading   float64 `json:"value"`
	Timestamp int64   `json:"time"`
}

// DayTotal is how much the burner ran on one day.
type DayTotal struct {
	Minutes float64 `json:"minutes"`
	Starts  float64 `json:"starts"`
}

// Point in the history. NaN means a gap.
type Point struct {
	T             int64
	Avg, Min, Max float64
	hasRange      bool
}

const (
	minInterval = 10      // seconds between two entries per reading
	heartbeat   = 300     // unchanged readings are still written every 5 minutes
	rawDays     = 40      // how long raw readings are kept
	maxHours    = 24 * 45 // how far back to catch up at most
	dayFormat   = "2006-01-02"
	gapAfter    = heartbeat + 90
)

func NewStore(dir string) (*Store, error) {
	for _, d := range []string{"history", "hours"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o700); err != nil {
			return nil, err
		}
	}
	s := &Store{dir: dir, last: map[string]lastReading{}}
	if err := readJSON(filepath.Join(dir, "days.json"), &s.status); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("days.json: %w", err)
	}
	if s.status.Meters == nil {
		s.status.Meters = map[string]meterState{}
	}
	if s.status.Days == nil {
		s.status.Days = map[string]*DayTotal{}
	}
	return s, nil
}

func (s *Store) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.save()
	if s.file != nil {
		s.file.Close()
		s.file = nil
	}
}

// Record writes a reading unless the last one is too recent.
func (s *Store) Record(t time.Time, key string, w float64, immediate bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u := t.Unix()
	l, exists := s.last[key]
	same := exists && (l.value == w || (math.IsNaN(l.value) && math.IsNaN(w)))
	switch {
	case !exists, u-l.at >= heartbeat, u < l.at:
	case same:
		return
	case !immediate && !math.IsNaN(w) && !math.IsNaN(l.value) && u-l.at < minInterval:
		return
	}
	s.last[key] = lastReading{w, u}
	s.appendRaw(t, fmt.Sprintf("%d %s %s\n", u, key, formatNumber(w)))
}

// MarkGap notes for all readings that nothing follows from here on.
func (s *Store) MarkGap(t time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, l := range s.last {
		if !math.IsNaN(l.value) {
			s.appendRaw(t, fmt.Sprintf("%d %s -\n", t.Unix(), k))
		}
	}
	clear(s.last)
}

func (s *Store) appendRaw(t time.Time, z string) {
	day := t.Format(dayFormat)
	if s.file == nil || s.fileDay != day {
		if s.file != nil {
			s.file.Close()
		}
		f, err := os.OpenFile(filepath.Join(s.dir, "history", day+".txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err != nil {
			logf("cannot write history: %v", err)
			s.file = nil
			return
		}
		s.file, s.fileDay = f, day
	}
	if _, err := s.file.WriteString(z); err != nil {
		logf("cannot write history: %v", err)
	}
}

// CountMeter spreads the increase of a running meter over the days,
// even if the web interface was off in between.
func (s *Store) CountMeter(t time.Time, key string, w float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	prev, exists := s.status.Meters[key]
	s.status.Meters[key] = meterState{w, t.Unix()}
	if !exists {
		return
	}
	delta := w - prev.Reading
	duration := float64(t.Unix() - prev.Timestamp)
	// Jumped back or impossibly far ahead: different boiler or meter, do not count
	if delta <= 0 || duration <= 0 || delta > duration/60+3 {
		return
	}
	from := time.Unix(prev.Timestamp, 0)
	for from.Before(t) {
		end := time.Date(from.Year(), from.Month(), from.Day()+1, 0, 0, 0, 0, from.Location())
		if end.After(t) {
			end = t
		}
		part := delta * end.Sub(from).Seconds() / duration
		if end.Equal(t) && from.Unix() == prev.Timestamp {
			part = delta
		}
		day := from.Format(dayFormat)
		sum := s.status.Days[day]
		if sum == nil {
			sum = &DayTotal{}
			s.status.Days[day] = sum
		}
		if key == kRuntime {
			sum.Minutes += part
		} else {
			sum.Starts += part
		}
		from = end
	}
}

// MeterReading returns the last known value.
func (s *Store) MeterReading(key string) (float64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	z, ok := s.status.Meters[key]
	return z.Reading, ok
}

// DayOf returns the total of one day.
func (s *Store) DayOf(t time.Time) (DayTotal, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d := s.status.Days[t.Format(dayFormat)]; d != nil {
		return *d, true
	}
	return DayTotal{}, false
}

// FirstDay with burner data.
func (s *Store) FirstDay() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	first := ""
	for t := range s.status.Days {
		if first == "" || t < first {
			first = t
		}
	}
	return first
}

func (s *Store) save() {
	if err := writeJSON(filepath.Join(s.dir, "days.json"), s.status); err != nil {
		logf("cannot write days.json: %v", err)
	}
}

// Maintain rolls up completed hours, cleans up and saves the daily totals.
func (s *Store) Maintain(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fullHours := now.Add(-20*time.Second).Unix() / 3600 * 3600
	if s.status.HourDone == 0 {
		s.status.HourDone = fullHours
		if days := s.rawDays(); len(days) > 0 {
			if t, err := time.ParseInLocation(dayFormat, days[0], time.Local); err == nil {
				s.status.HourDone = t.Unix() / 3600 * 3600
			}
		}
	}
	if fullHours-s.status.HourDone > maxHours*3600 {
		s.status.HourDone = fullHours - maxHours*3600
	}
	if s.status.HourDone < fullHours {
		s.rollUpHours(s.status.HourDone, fullHours)
		s.status.HourDone = fullHours
		limit := now.AddDate(0, 0, -rawDays).Format(dayFormat)
		for _, t := range s.rawDays() {
			if t < limit {
				os.Remove(filepath.Join(s.dir, "history", t+".txt"))
			}
		}
	}
	s.save()
}

func (s *Store) rawDays() []string {
	es, _ := os.ReadDir(filepath.Join(s.dir, "history"))
	var r []string
	for _, e := range es {
		if n, ok := strings.CutSuffix(e.Name(), ".txt"); ok {
			r = append(r, n)
		}
	}
	return r
}

func (s *Store) rollUpHours(from, to int64) {
	readings := map[string][]Point{}
	s.readRaw(from-gapAfter, to, "", func(k string, p Point) { readings[k] = append(readings[k], p) })
	keys := make([]string, 0, len(readings))
	for k := range readings {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	months := map[string]*strings.Builder{}
	for h := from; h < to; h += 3600 {
		m := time.Unix(h, 0).Format("2006-01")
		if months[m] == nil {
			months[m] = &strings.Builder{}
		}
		for _, k := range keys {
			if p := downsample(readings[k], h, h+3600, 1)[0]; !math.IsNaN(p.Avg) {
				fmt.Fprintf(months[m], "%d %s %s %s %s\n", h, k, formatNumber(p.Avg), formatNumber(p.Min), formatNumber(p.Max))
			}
		}
	}
	for m, b := range months {
		if b.Len() == 0 {
			continue
		}
		f, err := os.OpenFile(filepath.Join(s.dir, "hours", m+".txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err == nil {
			_, err = f.WriteString(b.String())
			f.Close()
		}
		if err != nil {
			logf("cannot write hourly values: %v", err)
		}
	}
}

func (s *Store) readRaw(from, to int64, key string, f func(string, Point)) {
	for t := time.Unix(from, 0); ; t = t.AddDate(0, 0, 1) {
		day := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
		if day.Unix() >= to {
			return
		}
		readLines(filepath.Join(s.dir, "history", day.Format(dayFormat)+".txt"), from, to, key, f)
	}
}

func readLines(file string, from, to int64, key string, f func(string, Point)) {
	d, err := os.Open(file)
	if err != nil {
		return
	}
	defer d.Close()
	sc := bufio.NewScanner(d)
	for sc.Scan() {
		t := strings.Fields(sc.Text())
		if len(t) != 3 && len(t) != 5 || key != "" && t[1] != key {
			continue
		}
		u, err := strconv.ParseInt(t[0], 10, 64)
		if err != nil || u < from || u >= to {
			continue
		}
		p := Point{T: u, Avg: parseNumber(t[2])}
		p.Min, p.Max = p.Avg, p.Avg
		if len(t) == 5 {
			p.Min, p.Max, p.hasRange = parseNumber(t[3]), parseNumber(t[4]), true
		}
		f(t[1], p)
	}
}

// History returns at most n buckets of equal width. Up to 8 days come from raw
// readings, longer ranges from hourly values.
func (s *Store) History(key string, from, to int64, n int) []Point {
	s.mu.Lock()
	defer s.mu.Unlock()
	if to <= from || n < 1 {
		return nil
	}
	var ps []Point
	collect := func(_ string, p Point) { ps = append(ps, p) }
	if to-from <= 8*86400 {
		n = min(n, int((to-from+59)/60))
		s.readRaw(from-gapAfter, to, key, collect)
		return downsample(ps, from, to, n)
	}
	n = min(n, int((to-from)/3600))
	for m := time.Unix(from, 0); ; m = m.AddDate(0, 1, 0) {
		first := time.Date(m.Year(), m.Month(), 1, 0, 0, 0, 0, m.Location())
		m = first
		if first.Unix() >= to {
			break
		}
		readLines(filepath.Join(s.dir, "hours", first.Format("2006-01")+".txt"), from, to, key, collect)
	}
	// Hourly values are averages already: simply average them per bucket
	out := emptyBuckets(from, to, n)
	number := make([]float64, n)
	for _, p := range ps {
		i := int((p.T - from) * int64(n) / (to - from))
		o := &out[i]
		if number[i] == 0 {
			*o = Point{T: o.T, Avg: 0, Min: p.Min, Max: p.Max}
		}
		o.Avg += p.Avg
		o.Min, o.Max = math.Min(o.Min, p.Min), math.Max(o.Max, p.Max)
		number[i]++
	}
	for i := range out {
		if number[i] > 0 {
			out[i].Avg = round(out[i].Avg/number[i], 3)
		}
	}
	return out
}

func emptyBuckets(from, to int64, n int) []Point {
	out := make([]Point, n)
	for i := range out {
		nan := math.NaN()
		out[i] = Point{T: from + (to-from)*int64(i)/int64(n), Avg: nan, Min: nan, Max: nan}
	}
	return out
}

// downsample averages weighted by time: a reading is valid until the next one arrives,
// but no longer than gapAfter seconds.
func downsample(ps []Point, from, to int64, n int) []Point {
	out := emptyBuckets(from, to, n)
	sums, duration := make([]float64, n), make([]float64, n)
	width := float64(to-from) / float64(n)
	for i, p := range ps {
		if math.IsNaN(p.Avg) {
			continue
		}
		end := p.T + gapAfter
		if i+1 < len(ps) && ps[i+1].T < end {
			end = ps[i+1].T
		}
		a, e := float64(max(p.T, from)-from), float64(min(end, to)-from)
		if e < a || p.T >= to {
			continue
		}
		for j := int(a / width); j < n; j++ {
			x, y := math.Max(a, float64(j)*width), math.Min(e, float64(j+1)*width)
			if y < x || j > int(a/width) && y <= x {
				break
			}
			d := math.Max(y-x, 0.001)
			sums[j] += p.Avg * d
			duration[j] += d
			if o := &out[j]; math.IsNaN(o.Min) {
				o.Min, o.Max = p.Avg, p.Avg
			} else {
				o.Min, o.Max = math.Min(o.Min, p.Avg), math.Max(o.Max, p.Avg)
			}
		}
	}
	for j := range out {
		if duration[j] > 0 {
			out[j].Avg = round(sums[j]/duration[j], 3)
		}
	}
	return out
}

// BurnerRun is one burner run. End 0: still running.
type BurnerRun struct {
	Start int64 `json:"start"`
	End   int64 `json:"end"`
}

// BurnerRuns derives burner runs from the raw readings.
func (s *Store) BurnerRuns(from, to int64) []BurnerRun {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []BurnerRun{}
	var on, lastSeen int64
	s.readRaw(from-6*3600, to, kBurner, func(_ string, p Point) {
		switch {
		case p.Avg == 1 && on == 0:
			on = p.T
		case p.Avg != 1 && on != 0:
			if p.T > from {
				out = append(out, BurnerRun{max(on, from), p.T})
			}
			on = 0
		}
		lastSeen = p.T
	})
	if on != 0 {
		l := BurnerRun{max(on, from), 0}
		if time.Now().Unix()-lastSeen > gapAfter {
			l.End = lastSeen
		}
		out = append(out, l)
	}
	return out
}

// Event is one log entry.
type Event struct {
	Timestamp int64  `json:"time"`
	Kind      string `json:"kind"`
	Text      string `json:"text"`
}

func (s *Store) Event(t time.Time, kind, text string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.OpenFile(filepath.Join(s.dir, "events.txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		logf("cannot write event: %v", err)
		return
	}
	defer f.Close()
	b, _ := json.Marshal(Event{t.Unix(), kind, text})
	f.Write(append(b, '\n'))
}

func (s *Store) Events(n int) []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Event{}
	b, _ := os.ReadFile(filepath.Join(s.dir, "events.txt"))
	z := strings.Split(strings.TrimSpace(string(b)), "\n")
	for i := len(z) - 1; i >= 0 && len(out) < n; i-- {
		var e Event
		if json.Unmarshal([]byte(z[i]), &e) == nil {
			out = append(out, e)
		}
	}
	return out
}

func formatNumber(w float64) string {
	if math.IsNaN(w) {
		return "-"
	}
	return strconv.FormatFloat(w, 'f', -1, 64)
}

func parseNumber(s string) float64 {
	w, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return math.NaN()
	}
	return w
}

func round(w float64, n int) float64 {
	p := math.Pow10(n)
	return math.Round(w*p) / p
}

func readJSON(file string, z any) error {
	b, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, z)
}

// writeJSON replaces the file in one step, so it survives a power failure.
func writeJSON(file string, z any) error {
	b, err := json.MarshalIndent(z, "", " ")
	if err != nil {
		return err
	}
	f, err := os.OpenFile(file+".new", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(file+".new", file)
}
