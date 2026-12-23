package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/MarcelSchindel/brenner-io/webui/esphome"
)

//go:embed ui
var uiFiles embed.FS

type Server struct {
	k           *Core
	w           *Workshop
	noLogin     bool
	haSeen      atomic.Int64 // when the integration last fetched values
	httpsPort   string       // as seen from outside, empty without https
	mu          sync.Mutex
	failures    int
	lockedUntil time.Time
}

const (
	cookieBase    = "brenner_io"
	sessionLength = 60 * 24 * time.Hour
	pbkdfRounds   = 600000
)

func NewWebServer(k *Core, w *Workshop, noLogin bool, httpsPort string) http.Handler {
	s := &Server{k: k, w: w, noLogin: noLogin, httpsPort: httpsPort}
	m := http.NewServeMux()
	ui, _ := fs.Sub(uiFiles, "ui")
	file := http.FileServerFS(ui)
	// Tag derived from the content, so browsers load the new interface after an update
	h := sha256.New()
	fs.WalkDir(ui, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := fs.ReadFile(ui, p)
			h.Write(b)
		}
		return nil
	})
	clientID := fmt.Sprintf(`"%x"`, h.Sum(nil)[:8])
	m.HandleFunc("GET /", func(rw http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/fonts/") {
			rw.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			rw.Header().Set("Cache-Control", "no-cache")
			rw.Header().Set("ETag", clientID)
		}
		file.ServeHTTP(rw, r)
	})
	m.HandleFunc("GET /healthz", func(rw http.ResponseWriter, _ *http.Request) { rw.Write([]byte("ok")) })
	m.HandleFunc("GET /api/session", s.session)
	m.HandleFunc("POST /api/login", s.login)
	m.HandleFunc("POST /api/logout", func(rw http.ResponseWriter, r *http.Request) {
		http.SetCookie(rw, &http.Cookie{Name: cookieName(r), Path: "/", MaxAge: -1})
		reply(rw, true)
	})
	// Everything else requires a login
	g := func(pattern string, f func(http.ResponseWriter, *http.Request) (any, error)) {
		m.HandleFunc(pattern, func(rw http.ResponseWriter, r *http.Request) {
			if !s.loggedIn(r) {
				writeError(rw, http.StatusUnauthorized, "Please log in")
				return
			}
			z, err := f(rw, r)
			if err != nil {
				writeError(rw, http.StatusBadRequest, capitalize(err.Error()))
			} else if z != nil {
				reply(rw, z)
			}
		})
	}
	g("POST /api/password", s.password)
	g("GET /api/live", s.live)
	g("GET /api/settings", func(http.ResponseWriter, *http.Request) (any, error) { return s.settings(), nil })
	g("POST /api/settings", s.saveSettings)
	g("POST /api/mqtt", s.saveMQTT)
	g("GET /api/ha", s.haData)
	g("POST /api/ha/token", s.haRenewToken)
	g("POST /api/device", s.device)
	g("POST /api/device/test", s.deviceTest)
	g("GET /api/device/log", s.deviceLog)
	g("POST /api/mode", s.mode)
	g("DELETE /api/recording", func(http.ResponseWriter, *http.Request) (any, error) { return true, s.k.DeleteRecording() })
	g("GET /api/history", s.history)
	g("GET /api/burner-runs", s.burnerRuns)
	g("GET /api/days", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		return s.k.Days(number(r, "n", 30, 1, 800)), nil
	})
	g("GET /api/days.csv", s.csv)
	g("GET /api/events", func(http.ResponseWriter, *http.Request) (any, error) {
		if store := s.k.activeStore(); store != nil {
			return store.Events(60), nil
		}
		return []Event{}, nil
	})
	g("GET /api/tank", func(http.ResponseWriter, *http.Request) (any, error) {
		s.k.mu.Lock()
		defer s.k.mu.Unlock()
		return append([]TankEntry{}, s.k.tank...), nil
	})
	g("GET /api/market-price", func(http.ResponseWriter, *http.Request) (any, error) {
		return map[string]any{"enabled": s.k.CurrentSettings().MarketPriceEnabled, "market": s.k.Market()}, nil
	})
	g("POST /api/tank", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		var t TankEntry
		if err := read(r, &t); err != nil {
			return nil, err
		}
		return s.k.AddTankEntry(t)
	})
	g("DELETE /api/tank/{id}", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		return true, s.k.DeleteTankEntry(id)
	})
	g("GET /api/firmware", s.firmware)
	g("POST /api/firmware", s.saveFirmware)
	g("POST /api/firmware/build", s.firmwareBuild)
	g("POST /api/firmware/cancel", func(http.ResponseWriter, *http.Request) (any, error) { s.w.CancelJob(); return true, nil })
	g("GET /api/firmware/log", s.firmwareLog)
	g("GET /api/firmware/file", s.firmwareFile)
	g("GET /api/firmware/yaml", s.firmwareYAML)
	return securityHeaders(m)
}

func securityHeaders(h http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		k := rw.Header()
		k.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'self'; base-uri 'none'; form-action 'self'")
		k.Set("X-Content-Type-Options", "nosniff")
		k.Set("Referrer-Policy", "same-origin")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			k.Set("Cache-Control", "no-store")
		}
		// Other sites cannot send JSON with its own content type without a preflight request
		if r.Method != http.MethodGet && r.Method != http.MethodHead && !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			writeError(rw, http.StatusUnsupportedMediaType, "Only JSON is allowed")
			return
		}
		r.Body = http.MaxBytesReader(rw, r.Body, 64<<10)
		h.ServeHTTP(rw, r)
	})
}

func reply(rw http.ResponseWriter, z any) {
	rw.Header().Set("Content-Type", "application/json")
	json.NewEncoder(rw).Encode(z)
}

func writeError(rw http.ResponseWriter, code int, text string) {
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(code)
	json.NewEncoder(rw).Encode(map[string]string{"error": text})
}

func capitalize(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	return strings.ToUpper(string(r[:1])) + string(r[1:])
}

func read(r *http.Request, z any) error {
	if err := json.NewDecoder(r.Body).Decode(z); err != nil {
		return errors.New("the input could not be read")
	}
	return nil
}

func number(r *http.Request, name string, fallback, from, to int) int {
	n, err := strconv.Atoi(r.URL.Query().Get(name))
	if err != nil {
		return fallback
	}
	return min(max(n, from), to)
}

// --- Login

func hashPassword(pw string) string {
	salt := randomString(16)
	h, _ := pbkdf2.Key(sha256.New, pw, []byte(salt), pbkdfRounds, 32)
	return salt + "$" + base64.StdEncoding.EncodeToString(h)
}

func passwordMatches(pw, hash string) bool {
	salt, target, ok := strings.Cut(hash, "$")
	if !ok {
		return false
	}
	h, _ := pbkdf2.Key(sha256.New, pw, []byte(salt), pbkdfRounds, 32)
	return subtle.ConstantTimeCompare([]byte(base64.StdEncoding.EncodeToString(h)), []byte(target)) == 1
}

// signCookie signs the expiry date. A new password invalidates old cookies.
func (s *Server) signCookie(expiry int64) string {
	e := s.k.CurrentSettings()
	m := hmac.New(sha256.New, []byte(e.SecretKey))
	fmt.Fprintf(m, "%d|%s", expiry, e.Password)
	return fmt.Sprintf("%d.%s", expiry, base64.RawURLEncoding.EncodeToString(m.Sum(nil)))
}

func (s *Server) loggedIn(r *http.Request) bool {
	if s.noLogin || s.haAuthorized(r) {
		return true
	}
	if s.k.CurrentSettings().Password == "" {
		// First run: only the password may be set
		return r.URL.Path == "/api/password"
	}
	c, err := r.Cookie(cookieName(r))
	if err != nil {
		return false
	}
	a, _, _ := strings.Cut(c.Value, ".")
	expiry, err := strconv.ParseInt(a, 10, 64)
	return err == nil && expiry > time.Now().Unix() && hmac.Equal([]byte(c.Value), []byte(s.signCookie(expiry)))
}

func isSecure(r *http.Request) bool {
	return r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
}

// cookieName separates http and https, otherwise a login over https would lock out http.
func cookieName(r *http.Request) string {
	if isSecure(r) {
		return cookieBase + "_s"
	}
	return cookieBase
}

func (s *Server) setCookie(rw http.ResponseWriter, r *http.Request) {
	expiry := time.Now().Add(sessionLength)
	http.SetCookie(rw, &http.Cookie{Name: cookieName(r), Value: s.signCookie(expiry.Unix()), Path: "/", Expires: expiry, HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: isSecure(r)})
}

func (s *Server) session(rw http.ResponseWriter, r *http.Request) {
	e := s.k.CurrentSettings()
	reply(rw, map[string]any{
		"password_missing": e.Password == "" && !s.noLogin,
		"logged_in":        s.loggedIn(r) && (e.Password != "" || s.noLogin),
		"no_login":         s.noLogin,
		"version":          version,
	})
}

// checkPassword slows down guessing: a one-minute pause after five failures.
func (s *Server) checkPassword(pw string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Now().Before(s.lockedUntil) {
		return errors.New("too many attempts, please wait a minute")
	}
	if passwordMatches(pw, s.k.CurrentSettings().Password) {
		s.failures = 0
		return nil
	}
	if s.failures++; s.failures >= 5 {
		s.failures, s.lockedUntil = 0, time.Now().Add(time.Minute)
	}
	return errors.New("wrong password")
}

func (s *Server) login(rw http.ResponseWriter, r *http.Request) {
	var z struct{ Password string }
	if read(r, &z) != nil || s.k.CurrentSettings().Password == "" {
		writeError(rw, http.StatusBadRequest, "Please set a password first")
		return
	}
	if err := s.checkPassword(z.Password); err != nil {
		writeError(rw, http.StatusForbidden, capitalize(err.Error()))
		return
	}
	s.setCookie(rw, r)
	reply(rw, true)
}

func (s *Server) password(rw http.ResponseWriter, r *http.Request) (any, error) {
	var z struct {
		Old     string `json:"old"`
		Updated string `json:"new"`
	}
	if err := read(r, &z); err != nil {
		return nil, err
	}
	if len([]rune(z.Updated)) < 8 {
		return nil, errors.New("the password needs at least 8 characters")
	}
	if s.k.CurrentSettings().Password != "" {
		if err := s.checkPassword(z.Old); err != nil {
			return nil, err
		}
	}
	h, previous := hashPassword(z.Updated), s.k.CurrentSettings().Password
	raced := false
	if err := s.k.Update(func(e *Settings) {
		if e.Password != previous {
			raced = true
			return
		}
		e.Password = h
	}); err != nil {
		return nil, err
	}
	if raced {
		return nil, errors.New("the password has just been changed already")
	}
	s.setCookie(rw, r)
	return true, nil
}

// --- Live values

type state struct {
	Mode        string             `json:"mode"`
	Connection  ConnectionStatus   `json:"connection"`
	Readings    map[string]Reading `json:"values"`
	Oil         *OilStatus         `json:"oil"`
	Timestamp   int64              `json:"time"`
	BurnerSince int64              `json:"burner_since"`
	HA          HAStatus           `json:"ha"`
	Integration bool               `json:"integration"` // Home Assistant is fetching values
}

func (s *Server) state() []byte {
	k := s.k
	k.mu.Lock()
	defer k.mu.Unlock()
	z := state{Mode: k.e.Mode, Connection: k.link, Readings: map[string]Reading{}, Oil: k.oilStatus(time.Now()), Timestamp: time.Now().Unix(), HA: k.ha,
		Integration: time.Now().Unix()-s.haSeen.Load() < 60}
	if k.store == nil && z.Mode != "" {
		z.Mode = "starting"
	}
	for n, w := range k.readings {
		z.Readings[n] = *w
	}
	if b := k.readings[kBurner]; b != nil {
		z.BurnerSince = b.Timestamp
	}
	b, _ := json.Marshal(z)
	return b
}

// live sends the state as server-sent events, at most once per second.
func (s *Server) live(rw http.ResponseWriter, r *http.Request) (any, error) {
	return nil, stream(rw, r, func(send func(string, []byte) error) error {
		var prev []byte
		keepAlive := time.NewTicker(20 * time.Second)
		defer keepAlive.Stop()
		for {
			fresh := s.k.Changed()
			z := s.state()
			if !bytes.Equal(withoutTime(z), prev) {
				if err := send("", z); err != nil {
					return err
				}
				prev = withoutTime(z)
			}
			select {
			case <-r.Context().Done():
				return nil
			case <-keepAlive.C:
				prev = nil
			case <-fresh:
			}
			select {
			case <-r.Context().Done():
				return nil
			case <-time.After(time.Second):
			}
		}
	})
}

var timeField = regexp.MustCompile(`,"time":\d+,"burner_since"`)

func withoutTime(b []byte) []byte { return timeField.ReplaceAll(b, nil) }

var streamKeepAlive, streamWriteTimeout = 20 * time.Second, 15 * time.Second

// stream sends server-sent events for as long as f runs.
func stream(rw http.ResponseWriter, r *http.Request, f func(func(string, []byte) error) error) error {
	c := http.NewResponseController(rw)
	rw.Header().Set("Content-Type", "text/event-stream")
	rw.Header().Set("X-Accel-Buffering", "no")
	var mu sync.Mutex
	write := func(text string) error {
		mu.Lock()
		defer mu.Unlock()
		// With HTTP/2 a deadline also ends a stream that is merely idle, so it only applies while writing
		c.SetWriteDeadline(time.Now().Add(streamWriteTimeout))
		defer c.SetWriteDeadline(time.Time{})
		if _, err := io.WriteString(rw, text); err != nil {
			return err
		}
		return c.Flush()
	}
	// Comments keep the connection open when there is nothing to report
	finished, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		t := time.NewTicker(streamKeepAlive)
		defer t.Stop()
		for {
			select {
			case <-finished:
				return
			case <-t.C:
				if write(":\n\n") != nil {
					return
				}
			}
		}
	}()
	defer func() { close(finished); <-stopped }()
	f(func(kind string, b []byte) error {
		if kind != "" {
			kind = "event: " + kind + "\n"
		}
		return write(kind + "data: " + string(b) + "\n\n")
	})
	return nil
}

// --- Settings

func (s *Server) settings() any {
	e := s.k.CurrentSettings()
	return map[string]any{"mode": e.Mode, "host": e.Host, "api_key_set": e.APIKey != "", "flow_rate": e.FlowRate, "price": e.Price, "tank": e.Tank, "low_oil_limit": e.LowOilLimit, "market_price_enabled": e.MarketPriceEnabled,
		"key_from_firmware": e.APIKey != "" && e.APIKey == e.Firmware.APIKey,
		"mqtt":              map[string]any{"enabled": e.MQTT.Enabled, "address": e.MQTT.Address, "username": e.MQTT.Username, "password_set": e.MQTT.Password != ""},
		"ha_token":          e.HAToken, "no_login": s.noLogin}
}

func (s *Server) saveSettings(_ http.ResponseWriter, r *http.Request) (any, error) {
	e := s.k.CurrentSettings()
	z := struct {
		FlowRate           float64 `json:"flow_rate"`
		Price              float64 `json:"price"`
		Tank               float64 `json:"tank"`
		LowOilLimit        float64 `json:"low_oil_limit"`
		MarketPriceEnabled bool    `json:"market_price_enabled"`
	}{e.FlowRate, e.Price, e.Tank, e.LowOilLimit, e.MarketPriceEnabled}
	if err := read(r, &z); err != nil {
		return nil, err
	}
	switch {
	case !(z.FlowRate >= 0.5 && z.FlowRate <= 20):
		return nil, errors.New("the flow rate must be between 0.5 and 20 liters per hour")
	case !(z.Price >= 0 && z.Price <= 20):
		return nil, errors.New("the price must be between 0 and 20 euros per liter")
	case !(z.Tank >= 0 && z.Tank <= 100000), !(z.LowOilLimit >= 0 && z.LowOilLimit <= 100000):
		return nil, errors.New("the tank size is out of range")
	}
	err := s.k.Update(func(e *Settings) {
		e.FlowRate, e.Price, e.Tank, e.LowOilLimit, e.MarketPriceEnabled = z.FlowRate, z.Price, z.Tank, z.LowOilLimit, z.MarketPriceEnabled
	})
	return s.settings(), err
}

var hostname = regexp.MustCompile(`^[A-Za-z0-9.\-:\[\]_]{1,253}$`)

func (s *Server) deviceInput(r *http.Request) (string, string, error) {
	var z struct {
		Host   string
		APIKey string `json:"api_key"`
	}
	if err := read(r, &z); err != nil {
		return "", "", err
	}
	z.Host, z.APIKey = strings.TrimSpace(z.Host), strings.TrimSpace(z.APIKey)
	if z.APIKey == "" {
		z.APIKey = s.k.CurrentSettings().APIKey
	}
	if !hostname.MatchString(z.Host) {
		return "", "", errors.New("please enter the IP address of the device, for example 192.168.1.50")
	}
	_, err := esphome.CheckKey(z.APIKey)
	return z.Host, z.APIKey, err
}

func (s *Server) tryDevice(ctx context.Context, host, key string) (any, error) {
	ctx, cancelFn := context.WithTimeout(ctx, 20*time.Second)
	defer cancelFn()
	v, err := esphome.Connect(ctx, host, key)
	if err != nil {
		return nil, err
	}
	defer v.Close()
	inf, list, err := v.Introduce()
	if err != nil {
		return nil, err
	}
	boiler := false
	for _, e := range list {
		boiler = boiler || slug(e.Name) == kRuntime
	}
	if !boiler {
		return nil, fmt.Errorf("%s responds, but is not a Brenner:IO device (burner runtime is missing)", inf.Name)
	}
	return map[string]any{"name": inf.DisplayName, "version": inf.Version, "values": len(list)}, nil
}

func (s *Server) deviceTest(_ http.ResponseWriter, r *http.Request) (any, error) {
	host, key, err := s.deviceInput(r)
	if err != nil {
		return nil, err
	}
	return s.tryDevice(r.Context(), host, key)
}

func (s *Server) device(_ http.ResponseWriter, r *http.Request) (any, error) {
	host, key, err := s.deviceInput(r)
	if err != nil {
		return nil, err
	}
	if err := s.k.Update(func(e *Settings) { e.Mode, e.Host, e.APIKey = "device", host, key }); err != nil {
		return nil, err
	}
	return true, s.k.Restart()
}

// saveMQTT tests the credentials before saving them.
func (s *Server) saveMQTT(_ http.ResponseWriter, r *http.Request) (any, error) {
	prev := s.k.CurrentSettings().MQTT
	var z MQTTAccess
	if err := read(r, &z); err != nil {
		return nil, err
	}
	if !z.Enabled {
		prev.Enabled = false
		z = prev
	} else {
		z.Address, z.Username = strings.TrimSpace(z.Address), strings.TrimSpace(z.Username)
		if !hostname.MatchString(z.Address) {
			return nil, errors.New("please enter the IP address of Home Assistant, for example 192.168.1.10")
		}
		if len(z.Username) > 200 || len(z.Password) > 500 {
			return nil, errors.New("username or password is too long")
		}
		// The stored password is only ever sent to the same broker
		if z.Password == "" && z.Address == prev.Address && z.Username == prev.Username {
			z.Password = prev.Password
		}
		v, err := mqttConnect(z, s.k.haID()+"_test", "brennerio/test", "")
		if err != nil {
			return nil, err
		}
		v.Disconnect()
	}
	err := s.k.Update(func(e *Settings) { e.MQTT = z })
	return s.settings(), err
}

func (s *Server) mode(_ http.ResponseWriter, r *http.Request) (any, error) {
	var z struct{ Mode string }
	if err := read(r, &z); err != nil {
		return nil, err
	}
	if z.Mode != "demo" && z.Mode != "device" && z.Mode != "" {
		return nil, errors.New("unknown mode")
	}
	if z.Mode == "device" && s.k.CurrentSettings().Host == "" {
		return nil, errors.New("no device has been set up yet")
	}
	if err := s.k.Update(func(e *Settings) { e.Mode = z.Mode }); err != nil {
		return nil, err
	}
	return true, s.k.Restart()
}

// --- History

func (s *Server) timeRange(r *http.Request) (int64, int64) {
	to := time.Now().Unix()
	if b, err := strconv.ParseInt(r.URL.Query().Get("to"), 10, 64); err == nil && b > 0 && b < to {
		to = b
	}
	return to - int64(number(r, "hours", 24, 1, 24*800))*3600, to
}

func (s *Server) history(_ http.ResponseWriter, r *http.Request) (any, error) {
	store := s.k.activeStore()
	key := r.URL.Query().Get("key")
	if store == nil || notAllowed.ReplaceAllString(key, "_") != key {
		return nil, errors.New("unknown value")
	}
	from, to := s.timeRange(r)
	ps := store.History(key, from, to, number(r, "n", 288, 10, 1000))
	out := make([][4]any, len(ps))
	f := func(w float64) any {
		if math.IsNaN(w) {
			return nil
		}
		return w
	}
	for i, p := range ps {
		out[i] = [4]any{p.T, f(p.Avg), f(p.Min), f(p.Max)}
	}
	return map[string]any{"from": from, "to": to, "points": out}, nil
}

func (s *Server) burnerRuns(_ http.ResponseWriter, r *http.Request) (any, error) {
	store := s.k.activeStore()
	if store == nil {
		return []BurnerRun{}, nil
	}
	from, to := s.timeRange(r)
	if to-from > 8*86400 {
		from = to - 8*86400
	}
	return store.BurnerRuns(from, to), nil
}

func (s *Server) csv(rw http.ResponseWriter, r *http.Request) (any, error) {
	rw.Header().Set("Content-Type", "text/csv; charset=utf-8")
	rw.Header().Set("Content-Disposition", `attachment; filename="brennerio-days.csv"`)
	// German spreadsheets expect semicolons and decimal commas
	sep, point, head := ",", ".", "Day,Liters,Burner minutes,Starts,Outdoor temperature"
	if r.URL.Query().Get("lang") == "de" {
		sep, point, head = ";", ",", "Tag;Liter;Brennerminuten;Starts;Außentemperatur"
	}
	d := func(w float64) string { return strings.Replace(strconv.FormatFloat(w, 'f', -1, 64), ".", point, 1) }
	fmt.Fprint(rw, "\ufeff"+head+"\r\n")
	for _, t := range s.k.Days(800) {
		if !t.HasData {
			continue
		}
		a := ""
		if t.Outdoor != nil {
			a = d(*t.Outdoor)
		}
		fmt.Fprint(rw, strings.Join([]string{t.Date, d(t.Liters), d(t.Minutes), d(t.Starts), a}, sep)+"\r\n")
	}
	return nil, nil
}

// --- Firmware

func (s *Server) firmware(http.ResponseWriter, *http.Request) (any, error) {
	e := s.k.CurrentSettings()
	if e.Firmware.APIKey == "" {
		if err := s.k.Update(func(x *Settings) {
			x.Firmware.APIKey, x.Firmware.OTAPassword = randomString(32), strings.NewReplacer("+", "", "/", "", "=", "").Replace(randomString(24))
		}); err != nil {
			return nil, err
		}
		e = s.k.CurrentSettings()
	}
	return map[string]any{"options": e.Firmware, "status": s.w.Status(e.Firmware.Name), "host": e.Host, "https_port": s.httpsPort, "http_port": env("BRENNERIO_HTTP_PORT", "8080")}, nil
}

func (s *Server) saveFirmware(rw http.ResponseWriter, r *http.Request) (any, error) {
	z := s.k.CurrentSettings().Firmware
	if err := read(r, &z); err != nil {
		return nil, err
	}
	if err := z.validate(); err != nil {
		return nil, err
	}
	if _, err := esphome.CheckKey(z.APIKey); err != nil {
		return nil, err
	}
	if len(z.OTAPassword) < 8 || strings.ContainsAny(z.OTAPassword, "\\\"$\n\r") {
		return nil, errors.New("the update password needs at least 8 characters without \\ \" and $")
	}
	if err := s.k.Update(func(e *Settings) { e.Firmware = z }); err != nil {
		return nil, err
	}
	return s.firmware(rw, r)
}

func (s *Server) firmwareBuild(_ http.ResponseWriter, r *http.Request) (any, error) {
	var z struct{ Host string }
	if err := read(r, &z); err != nil {
		return nil, err
	}
	if z.Host != "" && (!hostname.MatchString(z.Host) || z.Host[0] == '-') {
		return nil, errors.New("the device address is not valid")
	}
	e := s.k.CurrentSettings()
	if e.Firmware.APIKey == "" {
		return nil, errors.New("please save the options first")
	}
	return true, s.w.Start(e.Firmware, e.FlowRate, z.Host)
}

func (s *Server) firmwareLog(rw http.ResponseWriter, r *http.Request) (any, error) {
	return nil, stream(rw, r, func(send func(string, []byte) error) error {
		n := 0
		for {
			z, running, fresh := s.w.LinesFrom(n)
			n += len(z)
			if len(z) > 0 {
				b, _ := json.Marshal(z)
				if err := send("", b); err != nil {
					return err
				}
			}
			if !running {
				b, _ := json.Marshal(s.w.Status(s.k.CurrentSettings().Firmware.Name))
				return send("end", b)
			}
			select {
			case <-r.Context().Done():
				return nil
			case <-fresh:
				time.Sleep(150 * time.Millisecond)
			}
		}
	})
}

func (s *Server) firmwareFile(rw http.ResponseWriter, r *http.Request) (any, error) {
	name := s.k.CurrentSettings().Firmware.Name
	s.w.mu.Lock()
	d, _, err := s.w.file(name)
	s.w.mu.Unlock()
	if err != nil {
		return nil, errors.New("no firmware has been built yet")
	}
	b, err := os.ReadFile(d)
	if err != nil {
		return nil, errors.New("the firmware could not be read")
	}
	rw.Header().Set("Content-Disposition", `attachment; filename="`+name+`.factory.bin"`)
	rw.Header().Set("Content-Type", "application/octet-stream")
	// Lets the browser verify what was actually written to the chip
	rw.Header().Set("X-MD5", fmt.Sprintf("%x", md5.Sum(b)))
	rw.Write(b)
	return nil, nil
}

func (s *Server) firmwareYAML(rw http.ResponseWriter, _ *http.Request) (any, error) {
	e := s.k.CurrentSettings()
	rw.Header().Set("Content-Disposition", `attachment; filename="`+e.Firmware.Name+`.yaml"`)
	rw.Header().Set("Content-Type", "text/yaml; charset=utf-8")
	fmt.Fprint(rw, e.Firmware.yaml(e.FlowRate, ""))
	return nil, nil
}
