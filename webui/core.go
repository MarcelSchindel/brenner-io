package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/MarcelSchindel/brenner-io/webui/esphome"
)

// Keys of the readings used in calculations. They are derived from the names in packages/sensors.yaml.
const (
	kBurner  = "burner"
	kRuntime = "burner_runtime"
	kStarts  = "burner_starts"
	kFault   = "fault"
	kBus     = "ems_bus"
	kOutdoor = "outdoor_temperature"
)

// Settings are stored in settings.json.
type Settings struct {
	Mode               string          `json:"mode"` // "", "device" or "demo"
	Host               string          `json:"host"`
	APIKey             string          `json:"api_key"`
	Password           string          `json:"password"`
	SecretKey          string          `json:"secret"`
	FlowRate           float64         `json:"flow_rate"` // liters per burner hour
	Price              float64         `json:"price"`     // euros per liter, blended price of the oil in the tank
	MarketPriceEnabled bool            `json:"market_price_enabled"`
	Tank               float64         `json:"tank"`          // capacity in liters, 0 = unknown
	LowOilLimit        float64         `json:"low_oil_limit"` // warn when less than this is left
	Firmware           FirmwareOptions `json:"firmware"`
	MQTT               MQTTAccess      `json:"mqtt"`
	HAToken            string          `json:"ha_token"` // read-only access for the integration
	SimulatedBuild     string          `json:"simulated_build,omitempty"`
	TestRecording      bool            `json:"test_recording,omitempty"` // the recording contains made-up values from a test
}

// Reading is a current value.
type Reading struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Unit      string `json:"unit,omitempty"`
	Decimals  int    `json:"decimals"`
	Reading   any    `json:"value"` // number, boolean, text or null
	Timestamp int64  `json:"time"`  // last change
	number    float64
}

type ConnectionStatus struct {
	State     string `json:"state"` // off, connecting, connected, disconnected, demo
	Text      string `json:"text"`
	SinceTime int64  `json:"since"`
	Name      string `json:"name,omitempty"`
	Version   string `json:"version,omitempty"`
	Model     string `json:"model,omitempty"`
	Simulated bool   `json:"simulated,omitempty"` // the device makes its values up
	TestData  bool   `json:"test_data,omitempty"` // real values, but the recording still contains made-up ones
}

// Core ties everything together: settings, readings, store and the active source.
type Core struct {
	dir string

	mu        sync.Mutex
	e         Settings
	readings  map[string]*Reading
	link      ConnectionStatus
	store     *Store
	tank      []TankEntry
	cancel    context.CancelFunc
	finished  chan struct{}
	nr        uint64
	wakeup    chan struct{}
	switching sync.Mutex

	lastFault string
	market    *MarketPrice
	ha        HAStatus
}

func NewCore(dir string) (*Core, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	k := &Core{dir: dir, readings: map[string]*Reading{}, wakeup: make(chan struct{}), link: ConnectionStatus{State: "off"}}
	k.e = Settings{FlowRate: 2, Price: 1, Firmware: defaultFirmware()}
	if err := readJSON(filepath.Join(dir, "settings.json"), &k.e); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("settings.json is damaged: %w", err)
	}
	if k.e.SecretKey == "" || k.e.HAToken == "" {
		if k.e.SecretKey == "" {
			k.e.SecretKey = randomString(32)
		}
		k.e.HAToken = newHAToken()
		if err := k.save(); err != nil {
			return nil, fmt.Errorf("the folder %s is not writable: %w", dir, err)
		}
	}
	return k, k.Restart()
}

func (k *Core) save() error { return writeJSON(filepath.Join(k.dir, "settings.json"), k.e) }

// CurrentSettings returns a copy of the settings.
func (k *Core) CurrentSettings() Settings {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.e
}

// Update changes settings and saves them.
func (k *Core) Update(f func(*Settings)) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	prev := k.e
	f(&k.e)
	if err := k.save(); err != nil {
		k.e = prev
		return err
	}
	k.notify()
	return nil
}

// notify wakes everyone waiting for changes. Call it with mu held.
func (k *Core) notify() {
	k.nr++
	close(k.wakeup)
	k.wakeup = make(chan struct{})
}

// Changed returns the channel that is closed on the next change.
func (k *Core) Changed() <-chan struct{} {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.wakeup
}

// Restart stops the active source and starts the configured one.
func (k *Core) Restart() error { return k.restart(false) }

// DeleteRecording removes history, consumption, events and tank entries of the boiler. Settings stay.
func (k *Core) DeleteRecording() error {
	if k.CurrentSettings().Mode != "device" {
		return errors.New("switch back from the demo to the device first")
	}
	return k.restart(true)
}

func (k *Core) restart(deleteRecording bool) error {
	k.switching.Lock()
	defer k.switching.Unlock()
	k.stopSource()
	if deleteRecording {
		if err := os.RemoveAll(filepath.Join(k.dir, "boiler")); err != nil {
			return err
		}
		if err := k.Update(func(e *Settings) { e.TestRecording = false }); err != nil {
			return err
		}
	}
	k.mu.Lock()
	e := k.e
	k.readings = map[string]*Reading{}
	k.link = ConnectionStatus{State: "off", SinceTime: time.Now().Unix()}
	k.store, k.tank, k.lastFault = nil, nil, ""
	k.notify()
	k.mu.Unlock()
	if e.Mode == "" {
		return nil
	}
	dir := filepath.Join(k.dir, "boiler")
	if e.Mode == "demo" {
		dir = filepath.Join(k.dir, "demo")
		os.RemoveAll(dir)
	}
	store, err := NewStore(dir)
	if err != nil {
		return err
	}
	var tank []TankEntry
	if e.Mode == "demo" {
		tank = demoBackfill(store, time.Now())
	} else if err := readJSON(filepath.Join(dir, "tank.json"), &tank); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("tank.json: %w", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	k.mu.Lock()
	k.store, k.tank, k.cancel, k.finished = store, tank, cancel, finished
	k.notify()
	k.mu.Unlock()
	go func() {
		defer close(finished)
		var wg sync.WaitGroup
		wg.Go(func() {
			t := time.NewTicker(time.Minute)
			defer t.Stop()
			for {
				store.Maintain(time.Now())
				select {
				case <-ctx.Done():
					return
				case <-t.C:
				}
			}
		})
		if e.Mode == "demo" {
			k.demo(ctx)
		} else {
			k.device(ctx, e.Host, e.APIKey)
		}
		wg.Wait()
		store.Close()
	}()
	return nil
}

func (k *Core) stopSource() {
	k.mu.Lock()
	cancel, finished := k.cancel, k.finished
	k.cancel, k.finished = nil, nil
	k.mu.Unlock()
	if cancel != nil {
		cancel()
		<-finished
	}
}

// Shutdown saves everything.
func (k *Core) Shutdown() {
	k.switching.Lock()
	defer k.switching.Unlock()
	k.stopSource()
}

func (k *Core) setConnection(v ConnectionStatus) {
	k.mu.Lock()
	defer k.mu.Unlock()
	v.SinceTime = k.link.SinceTime
	if v.State != k.link.State {
		v.SinceTime = time.Now().Unix()
	}
	k.link = v
	k.notify()
}

// device keeps the connection to the ESP32 and re-establishes it when it drops.
func (k *Core) device(ctx context.Context, host, apiKey string) {
	pause := 2 * time.Second
	wasConnected := false
	for ctx.Err() == nil {
		k.setConnection(ConnectionStatus{State: "connecting", Text: "Connecting to " + host})
		duration, err := k.connectOnce(ctx, host, apiKey, func() { wasConnected = true })
		if ctx.Err() != nil {
			break
		}
		if wasConnected {
			k.clearReadings()
			k.store.Event(time.Now(), "disconnected", "Lost connection to the device")
			wasConnected = false
		}
		text := "Lost connection to the device"
		if err != nil && duration == 0 {
			text = err.Error()
		}
		k.setConnection(ConnectionStatus{State: "disconnected", Text: text})
		if duration > time.Minute {
			pause = 2 * time.Second
		}
		select {
		case <-ctx.Done():
		case <-time.After(pause):
		}
		pause = min(pause*2, time.Minute)
	}
	if wasConnected {
		k.clearReadings()
	}
}

// clearReadings marks all readings as unknown.
func (k *Core) clearReadings() {
	k.mu.Lock()
	defer k.mu.Unlock()
	for _, w := range k.readings {
		w.Reading, w.number = nil, math.NaN()
	}
	k.store.MarkGap(time.Now())
	k.notify()
}

// isSimulated recognizes firmware that simulates a boiler and remembers that its values were recorded.
func (k *Core) isSimulated(inf esphome.Info) bool {
	e := k.CurrentSettings()
	simulated := inf.Project == simulationProject || inf.Built != "" && inf.Built == e.SimulatedBuild || builtWithSimulation(filepath.Join(k.dir, "firmware"), inf.Built)
	if simulated && (!e.TestRecording || e.SimulatedBuild != inf.Built) {
		if err := k.Update(func(e *Settings) { e.SimulatedBuild, e.TestRecording = inf.Built, true }); err != nil {
			logf("settings: %v", err)
		}
	}
	return simulated
}

func (k *Core) connectOnce(ctx context.Context, host, apiKey string, onConnect func()) (time.Duration, error) {
	v, err := esphome.Connect(ctx, host, apiKey)
	if err != nil {
		return 0, err
	}
	defer v.Close()
	stop := context.AfterFunc(ctx, v.Close)
	defer stop()
	inf, list, err := v.Introduce()
	if err != nil {
		return 0, err
	}
	start := time.Now()
	names := map[uint32]string{}
	k.mu.Lock()
	fresh := map[string]*Reading{}
	for _, e := range list {
		key := slug(e.Name)
		if fresh[key] != nil {
			key = fmt.Sprintf("%s_%d", key, e.Key)
		}
		names[e.Key] = key
		fresh[key] = &Reading{Name: e.Name, Kind: string(e.Kind), Unit: e.Unit, Decimals: e.Decimals, number: math.NaN()}
	}
	k.readings = fresh
	k.mu.Unlock()
	onConnect()
	simulated := k.isSimulated(inf)
	k.setConnection(ConnectionStatus{State: "connected", Text: "Connected to " + host, Name: inf.DisplayName, Version: inf.Version, Model: inf.Model,
		Simulated: simulated, TestData: !simulated && k.CurrentSettings().TestRecording})
	k.store.Event(start, "connected", "Connected to "+host)
	err = v.Receive(ctx, func(z esphome.State) {
		key, ok := names[z.Key]
		if !ok {
			return
		}
		switch {
		case z.Missing:
			k.setReading(time.Now(), key, nil)
		case z.Kind == esphome.Binary:
			k.setReading(time.Now(), key, z.Enabled)
		case z.Kind == esphome.TextKind:
			k.setReading(time.Now(), key, z.Text)
		default:
			k.setReading(time.Now(), key, z.Number)
		}
	})
	return time.Since(start), err
}

// setReading stores a reading. w is nil, bool, string or float64.
func (k *Core) setReading(t time.Time, key string, w any) {
	k.mu.Lock()
	defer k.mu.Unlock()
	x := k.readings[key]
	if x == nil {
		return
	}
	number := math.NaN()
	switch v := w.(type) {
	case float64:
		if math.IsNaN(v) {
			w = nil
		} else {
			w = round(v, 6)
			number = v
		}
	case bool:
		number = 0
		if v {
			number = 1
		}
	case string:
		if key == kFault && x.Reading != v {
			k.recordFault(t, v)
		}
	}
	if x.Reading != w {
		x.Timestamp = t.Unix()
	}
	x.Reading, x.number = w, number
	if x.Kind != "text" {
		k.store.Record(t, key, number, x.Kind == "binary")
	}
	if (key == kRuntime || key == kStarts) && !math.IsNaN(number) {
		k.store.CountMeter(t, key, number)
	}
	k.notify()
}

func (k *Core) recordFault(t time.Time, fresh string) {
	// After a reconnect the device reports the same fault again
	if fresh == k.lastFault {
		return
	}
	if isFault(fresh) {
		k.store.Event(t, "fault", "Fault "+fresh)
	} else if isFault(k.lastFault) {
		k.store.Event(t, "resolved", "Fault "+k.lastFault+" cleared")
	}
	k.lastFault = fresh
}

func isFault(s string) bool { return s != "" && !strings.EqualFold(s, "none") }

// activeStore returns the store of the active source.
func (k *Core) activeStore() *Store {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.store
}

var notAllowed = regexp.MustCompile(`[^a-z0-9]+`)

func slug(name string) string {
	s := strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss").Replace(strings.ToLower(name))
	return strings.Trim(notAllowed.ReplaceAllString(s, "_"), "_")
}
