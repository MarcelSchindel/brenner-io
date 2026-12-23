// Package esphome speaks as much of the native ESPHome API as Brenner:IO needs:
// connect encrypted, list entities, receive states. Read-only.
package esphome

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/flynn/noise"
)

// Message types from ESPHome's api.proto
const (
	msgHelloRequest       = 1
	msgHelloResponse      = 2
	msgDisconnectRequest  = 5
	msgDisconnectResponse = 6
	msgPingRequest        = 7
	msgPingResponse       = 8
	msgDeviceInfoRequest  = 9
	msgDeviceInfoResponse = 10
	msgListEntities       = 11
	msgListBinary         = 12
	msgListSensor         = 16
	msgListText           = 18
	msgListDone           = 19
	msgSubscribeStates    = 20
	msgBinaryState        = 21
	msgSensorState        = 25
	msgTextState          = 27
	msgSubscribeLogs      = 28
	msgLog                = 29
	msgGetTimeRequest     = 36
	msgGetTimeResponse    = 37
)

type Kind string

const (
	Number   Kind = "number"
	Binary   Kind = "binary"
	TextKind Kind = "text"
)

// Entity describes a reading of the device.
type Entity struct {
	Key      uint32
	Name     string
	Kind     Kind
	Unit     string
	Decimals int
	Class    string
}

// State is a new value. Missing is set while the device has no value yet.
type State struct {
	Key     uint32
	Kind    Kind
	Number  float64
	Enabled bool
	Text    string
	Missing bool
}

// Info describes the device.
type Info struct {
	Name, DisplayName, MAC, Version, Model, Built, Project string
}

var (
	ErrKey          = errors.New("the API key does not match the device")
	ErrNotEncrypted = errors.New("the device is not encrypted, api: encryption is missing in its firmware")
	ErrNotESPHome   = errors.New("no ESPHome device responds at this address")
)

// Connection to a device. Only one goroutine may read, several may write.
type Connection struct {
	conn net.Conn
	name string
	rx   *noise.CipherState
	tx   *noise.CipherState
	wmu  sync.Mutex
}

// CheckKey reports whether s is a valid key (32 bytes, Base64).
func CheckKey(s string) ([]byte, error) {
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil || len(b) != 32 {
		return nil, errors.New("the API key must be 32 bytes in Base64 (44 characters, ending in =)")
	}
	return b, nil
}

// Connect establishes the encrypted connection.
func Connect(ctx context.Context, host, apiKey string) (*Connection, error) {
	psk, err := CheckKey(apiKey)
	if err != nil {
		return nil, err
	}
	if _, _, err := net.SplitHostPort(host); err != nil {
		host = net.JoinHostPort(strings.Trim(host, "[]"), "6053")
	}
	d := net.Dialer{Timeout: 8 * time.Second, KeepAlive: 20 * time.Second}
	c, err := d.DialContext(ctx, "tcp", host)
	if err != nil {
		return nil, connectError(host, err)
	}
	v := &Connection{conn: c}
	c.SetDeadline(time.Now().Add(12 * time.Second))
	if err := v.handshake(psk); err != nil {
		c.Close()
		return nil, err
	}
	c.SetDeadline(time.Time{})
	return v, nil
}

// connectError explains the most common network errors.
func connectError(host string, err error) error {
	h, _, _ := net.SplitHostPort(host)
	var dns *net.DNSError
	var netErr net.Error
	switch {
	case errors.As(err, &dns):
		return fmt.Errorf("the name %s is unknown, better use the IP address", h)
	case errors.Is(err, syscall.ECONNREFUSED):
		return fmt.Errorf("%s is reachable, but there is no ESPHome device", h)
	case errors.Is(err, syscall.EHOSTUNREACH), errors.As(err, &netErr) && netErr.Timeout():
		return fmt.Errorf("%s does not respond, is the device on and the address correct?", h)
	}
	return fmt.Errorf("no connection to %s (%w)", h, err)
}

func (v *Connection) handshake(psk []byte) error {
	hs, err := noise.NewHandshakeState(noise.Config{
		CipherSuite:           noise.NewCipherSuite(noise.DH25519, noise.CipherChaChaPoly, noise.HashSHA256),
		Random:                rand.Reader,
		Pattern:               noise.HandshakeNN,
		Initiator:             true,
		Prologue:              []byte("NoiseAPIInit\x00\x00"),
		PresharedKey:          psk,
		PresharedKeyPlacement: 0,
	})
	if err != nil {
		return err
	}
	msg, _, _, err := hs.WriteMessage(nil, nil)
	if err != nil {
		return err
	}
	// Empty hello, then the first handshake message with a leading 0
	if err := v.writeFrame(nil); err != nil {
		return err
	}
	if err := v.writeFrame(append([]byte{0}, msg...)); err != nil {
		return err
	}
	hello, err := v.readFrame()
	if err != nil {
		if errors.Is(err, ErrNotEncrypted) || errors.Is(err, ErrNotESPHome) {
			return err
		}
		return fmt.Errorf("%w (%v)", ErrNotESPHome, err)
	}
	if len(hello) == 0 || hello[0] != 1 {
		return ErrNotESPHome
	}
	if n, _, ok := strings.Cut(string(hello[1:]), "\x00"); ok {
		v.name = n
	}
	reply, err := v.readFrame()
	if err != nil {
		return fmt.Errorf("handshake aborted: %w", err)
	}
	if len(reply) == 0 {
		return ErrNotESPHome
	}
	if reply[0] != 0 {
		if t := string(reply[1:]); t != "Handshake MAC failure" {
			return fmt.Errorf("the device refused: %.80q", t)
		}
		return ErrKey
	}
	_, tx, rx, err := hs.ReadMessage(nil, reply[1:])
	if err != nil {
		return ErrKey
	}
	v.tx, v.rx = tx, rx
	return nil
}

func (v *Connection) writeFrame(b []byte) error {
	if len(b) > 0xffff {
		return errors.New("message too long")
	}
	header := []byte{1, byte(len(b) >> 8), byte(len(b))}
	_, err := v.conn.Write(append(header, b...))
	return err
}

func (v *Connection) readFrame() ([]byte, error) {
	var header [3]byte
	if _, err := io.ReadFull(v.conn, header[:]); err != nil {
		return nil, err
	}
	switch header[0] {
	case 1:
	case 0:
		return nil, ErrNotEncrypted
	default:
		return nil, ErrNotESPHome
	}
	b := make([]byte, binary.BigEndian.Uint16(header[1:]))
	_, err := io.ReadFull(v.conn, b)
	return b, err
}

func (v *Connection) send(msgType uint16, body []byte) error {
	v.wmu.Lock()
	defer v.wmu.Unlock()
	plain := make([]byte, 4, 4+len(body))
	binary.BigEndian.PutUint16(plain, msgType)
	binary.BigEndian.PutUint16(plain[2:], uint16(len(body)))
	c, err := v.tx.Encrypt(nil, nil, append(plain, body...))
	if err != nil {
		return err
	}
	v.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return v.writeFrame(c)
}

func (v *Connection) read() (uint16, []byte, error) {
	b, err := v.readFrame()
	if err != nil {
		return 0, nil, err
	}
	k, err := v.rx.Decrypt(nil, nil, b)
	if err != nil {
		return 0, nil, fmt.Errorf("unreadable message: %w", err)
	}
	if len(k) < 4 {
		return 0, nil, errors.New("message too short")
	}
	n := int(binary.BigEndian.Uint16(k[2:]))
	if n > len(k)-4 {
		return 0, nil, errors.New("wrong length")
	}
	return binary.BigEndian.Uint16(k), k[4 : 4+n], nil
}

// handleCommon answers ping, time and disconnect requests. true: message handled.
func (v *Connection) handleCommon(msgType uint16) (bool, error) {
	switch msgType {
	case msgPingRequest:
		return true, v.send(msgPingResponse, nil)
	case msgPingResponse:
		return true, nil
	case msgGetTimeRequest:
		b := binary.LittleEndian.AppendUint32([]byte{1<<3 | 5}, uint32(time.Now().Unix()))
		return true, v.send(msgGetTimeResponse, b)
	case msgDisconnectRequest:
		v.send(msgDisconnectResponse, nil)
		return true, io.EOF
	}
	return false, nil
}

// Introduce exchanges hello and device info and fetches the list of entities.
func (v *Connection) Introduce() (Info, []Entity, error) {
	v.conn.SetReadDeadline(time.Now().Add(15 * time.Second))
	defer v.conn.SetReadDeadline(time.Time{})
	inf := Info{Name: v.name}
	var hello []byte
	hello = appendString(hello, 1, "Brenner:IO")
	hello = appendVarint(hello, 2, 1)
	hello = appendVarint(hello, 3, 10)
	for _, m := range []struct {
		t uint16
		b []byte
	}{{msgHelloRequest, hello}, {msgDeviceInfoRequest, nil}, {msgListEntities, nil}} {
		if err := v.send(m.t, m.b); err != nil {
			return inf, nil, err
		}
	}
	var list []Entity
	for {
		msgType, b, err := v.read()
		if err != nil {
			return inf, nil, err
		}
		if ok, err := v.handleCommon(msgType); err != nil {
			return inf, nil, err
		} else if ok {
			continue
		}
		switch msgType {
		case msgDeviceInfoResponse:
			err = eachField(b, func(nr int, _ uint64, d []byte) {
				switch nr {
				case 2:
					inf.Name = string(d)
				case 3:
					inf.MAC = string(d)
				case 4:
					inf.Version = string(d)
				case 5:
					inf.Built = string(d)
				case 6:
					inf.Model = string(d)
				case 8:
					inf.Project = string(d)
				case 13:
					inf.DisplayName = string(d)
				}
			})
		case msgListBinary, msgListSensor, msgListText:
			var e Entity
			e.Kind = map[uint16]Kind{msgListBinary: Binary, msgListSensor: Number, msgListText: TextKind}[msgType]
			err = eachField(b, func(nr int, z uint64, d []byte) {
				switch {
				case nr == 2:
					e.Key = uint32(z)
				case nr == 3:
					e.Name = string(d)
				case msgType == msgListBinary && nr == 5, msgType == msgListSensor && nr == 9, msgType == msgListText && nr == 8:
					e.Class = string(d)
				case msgType == msgListSensor && nr == 6:
					e.Unit = string(d)
				case msgType == msgListSensor && nr == 7:
					e.Decimals = int(int32(z))
				}
			})
			list = append(list, e)
		case msgListDone:
			return inf, list, nil
		}
		if err != nil {
			return inf, nil, err
		}
	}
}

// Receive subscribes to all states and calls f for each one until ctx ends or the connection drops.
func (v *Connection) Receive(ctx context.Context, f func(State)) error {
	return v.listen(ctx, func(msgType uint16, b []byte) error {
		z, ok, err := parseState(msgType, b)
		if ok {
			f(z)
		}
		return err
	}, request{msgSubscribeStates, nil})
}

// parseState reads a state message. false: another kind of message.
func parseState(msgType uint16, b []byte) (z State, ok bool, err error) {
	switch msgType {
	case msgBinaryState:
		z.Kind = Binary
	case msgSensorState:
		z.Kind = Number
	case msgTextState:
		z.Kind = TextKind
	default:
		return z, false, nil
	}
	err = eachField(b, func(nr int, n uint64, d []byte) {
		switch {
		case nr == 1:
			z.Key = uint32(n)
		case nr == 3:
			z.Missing = n != 0
		case nr == 2 && z.Kind == Binary:
			z.Enabled = n != 0
		case nr == 2 && z.Kind == Number:
			z.Number = toFloat(uint32(n))
		case nr == 2:
			z.Text = string(d)
		}
	})
	return z, err == nil, err
}

// Logs subscribes to the log output, starting with a dump of the configuration, and to all states.
// message gets each log message as the device wrote it, with color codes and line breaks.
// An error from one of the functions ends the subscription.
func (v *Connection) Logs(ctx context.Context, message func(string) error, state func(State) error) error {
	options := appendVarint(nil, 1, 7) // everything the firmware was built with
	options = appendVarint(options, 2, 1)
	return v.listen(ctx, func(msgType uint16, b []byte) error {
		if msgType != msgLog {
			z, ok, err := parseState(msgType, b)
			if ok {
				return state(z)
			}
			return err
		}
		var text string
		if err := eachField(b, func(nr int, _ uint64, d []byte) {
			if nr == 3 {
				text = string(d)
			}
		}); err != nil {
			return err
		}
		return message(text)
	}, request{msgSubscribeLogs, options}, request{msgSubscribeStates, nil})
}

type request struct {
	msgType uint16
	body    []byte
}

// listen sends the requests and passes on every message until ctx ends, f fails or the connection drops.
func (v *Connection) listen(ctx context.Context, f func(uint16, []byte) error, requests ...request) error {
	for _, r := range requests {
		if err := v.send(r.msgType, r.body); err != nil {
			return err
		}
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	go func() {
		t := time.NewTicker(20 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				v.conn.Close()
				return
			case <-t.C:
				if v.send(msgPingRequest, nil) != nil {
					v.conn.Close()
					return
				}
			}
		}
	}()
	for {
		// The ping must be answered at the latest
		v.conn.SetReadDeadline(time.Now().Add(50 * time.Second))
		msgType, b, err := v.read()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
		if ok, err := v.handleCommon(msgType); err != nil {
			return err
		} else if ok {
			continue
		}
		if err := f(msgType, b); err != nil {
			return err
		}
	}
}

// Close says goodbye and disconnects.
func (v *Connection) Close() {
	v.send(msgDisconnectRequest, nil)
	v.conn.Close()
}
