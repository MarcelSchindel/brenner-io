package main

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/MarcelSchindel/brenner-io/webui/esphome"
)

// The device allows only a few connections at a time, so the log must not use them up.
var logSlots = make(chan struct{}, 2)

var (
	colorCodes = regexp.MustCompile(`\x1b\[[0-9;]*m`)
	logPrefix  = regexp.MustCompile(`^\[[A-Z]+\]\[[^\]]*\]:?`)
)

type logLine struct {
	Time int64  `json:"time"` // milliseconds
	Text string `json:"text"`
}

// logLines splits a message into lines. Continuation lines get the prefix of the first one.
func logLines(message string) []string {
	var lines []string
	prefix := ""
	for i, z := range strings.Split(colorCodes.ReplaceAllString(message, ""), "\n") {
		z = strings.ToValidUTF8(strings.TrimRight(z, "\r\x00 "), "\uFFFD")
		if strings.TrimSpace(z) == "" {
			continue
		}
		if i == 0 {
			prefix = logPrefix.FindString(z)
		} else if prefix != "" && !logPrefix.MatchString(z) {
			z = prefix + " " + z
		}
		lines = append(lines, z)
	}
	return lines
}

// stateLine describes a new value the way the ESPHome command line does.
func stateLine(e esphome.Entity, z esphome.State) string {
	value := "unknown"
	switch {
	case z.Missing, z.Kind == esphome.Number && math.IsNaN(z.Number):
	case z.Kind == esphome.Binary:
		value = map[bool]string{true: "on", false: "off"}[z.Enabled]
	case z.Kind == esphome.TextKind:
		value = "'" + z.Text + "'"
	default:
		value = strings.TrimSpace(strconv.FormatFloat(z.Number, 'f', e.Decimals, 64) + " " + e.Unit)
	}
	return "[S][value]: '" + e.Name + "' >> " + value
}

// deviceLog passes the log output of the device on, over a connection of its own that only exists while someone watches.
func (s *Server) deviceLog(rw http.ResponseWriter, r *http.Request) (any, error) {
	return nil, stream(rw, r, func(send func(string, []byte) error) error {
		err := s.followDevice(r.Context(), func(lines []string) error {
			list := make([]logLine, len(lines))
			now := time.Now().UnixMilli()
			for i, z := range lines {
				list[i] = logLine{now, z}
			}
			b, _ := json.Marshal(list)
			return send("", b)
		})
		if r.Context().Err() != nil {
			return nil
		}
		b, _ := json.Marshal(capitalize(err.Error()))
		return send("end", b)
	})
}

func (s *Server) followDevice(ctx context.Context, f func([]string) error) error {
	e := s.k.CurrentSettings()
	if e.Mode != "device" || e.Host == "" {
		return errors.New("no device is connected")
	}
	select {
	case logSlots <- struct{}{}:
		defer func() { <-logSlots }()
	default:
		return errors.New("the device log is already open in other windows")
	}
	v, err := esphome.Connect(ctx, e.Host, e.APIKey)
	if err != nil {
		return err
	}
	defer v.Close()
	stop := context.AfterFunc(ctx, v.Close)
	defer stop()
	_, list, err := v.Introduce()
	if err != nil {
		return errors.New("lost connection to the device")
	}
	entities := map[uint32]esphome.Entity{}
	for _, z := range list {
		entities[z.Key] = z
	}
	if err := f(nil); err != nil { // tells the page that the connection is up
		return err
	}
	if err := v.Logs(ctx, func(message string) error {
		if lines := logLines(message); len(lines) > 0 {
			return f(lines)
		}
		return nil
	}, func(z esphome.State) error {
		return f([]string{stateLine(entities[z.Key], z)})
	}); err != nil {
		return errors.New("lost connection to the device")
	}
	return nil
}
