package main

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"syscall"
	"time"
)

// mqttConn does exactly what Home Assistant needs: connect and publish retained messages (MQTT 3.1.1, QoS 0).
type mqttConn struct {
	c    net.Conn
	mu   sync.Mutex
	done chan struct{} // closed as soon as the connection is gone
	once sync.Once
}

const mqttKeepAlive = 60 * time.Second

func mqttString(b []byte, s string) []byte {
	return append(binary.BigEndian.AppendUint16(b, uint16(len(s))), s...)
}

func mqttPacket(header byte, payload []byte) []byte {
	b := []byte{header}
	n := len(payload)
	for {
		z := byte(n % 128)
		if n /= 128; n > 0 {
			b = append(b, z|128)
			continue
		}
		b = append(b, z)
		break
	}
	return append(b, payload...)
}

func mqttRead(r *bufio.Reader) (byte, []byte, error) {
	header, err := r.ReadByte()
	if err != nil {
		return 0, nil, err
	}
	n, shift := 0, 0
	for {
		z, err := r.ReadByte()
		if err != nil {
			return 0, nil, err
		}
		n |= int(z&127) << shift
		if z < 128 {
			break
		}
		if shift += 7; shift > 21 {
			return 0, nil, errors.New("unreadable response")
		}
	}
	if n > 1<<16 {
		return 0, nil, errors.New("response too long")
	}
	b := make([]byte, n)
	_, err = io.ReadFull(r, b)
	return header, b, err
}

// mqttConnect logs in. If the connection drops, the broker publishes the will message itself.
func mqttConnect(z MQTTAccess, clientID, willTopic, lastSeen string) (*mqttConn, error) {
	hostPort := z.Address
	if _, _, err := net.SplitHostPort(hostPort); err != nil {
		hostPort = net.JoinHostPort(hostPort, "1883")
	}
	host, port, _ := net.SplitHostPort(hostPort)
	c, err := net.DialTimeout("tcp", hostPort, 8*time.Second)
	if err != nil {
		var dns *net.DNSError
		switch {
		case errors.As(err, &dns):
			return nil, fmt.Errorf("the name %s is unknown, better use the IP address", host)
		case errors.Is(err, syscall.ECONNREFUSED):
			return nil, fmt.Errorf("%s is reachable, but there is no MQTT on port %s", host, port)
		}
		return nil, fmt.Errorf("%s does not respond, is the address correct?", host)
	}
	c.SetDeadline(time.Now().Add(10 * time.Second))
	connectFlags := byte(0x02 | 0x04 | 0x20) // clean session, will, will retain
	if z.Username != "" {
		connectFlags |= 0x80
		if z.Password != "" {
			connectFlags |= 0x40
		}
	}
	b := append(mqttString(nil, "MQTT"), 4, connectFlags)
	b = binary.BigEndian.AppendUint16(b, uint16(mqttKeepAlive/time.Second))
	b = mqttString(mqttString(mqttString(b, clientID), willTopic), lastSeen)
	if connectFlags&0x80 != 0 {
		b = mqttString(b, z.Username)
	}
	if connectFlags&0x40 != 0 {
		b = mqttString(b, z.Password)
	}
	r := bufio.NewReader(c)
	if _, err = c.Write(mqttPacket(0x10, b)); err == nil {
		var header byte
		if header, b, err = mqttRead(r); err == nil && (header != 0x20 || len(b) != 2) {
			err = errors.New("not MQTT")
		}
	}
	if err == nil && b[1] != 0 {
		c.Close()
		if b[1] == 4 || b[1] == 5 {
			return nil, errors.New("wrong username or password")
		}
		return nil, fmt.Errorf("the MQTT broker refused (code %d)", b[1])
	}
	if err != nil {
		c.Close()
		return nil, fmt.Errorf("%s does not answer like an MQTT broker on port %s", host, port)
	}
	c.SetDeadline(time.Time{})
	v := &mqttConn{c: c, done: make(chan struct{})}
	go func() {
		defer v.Close()
		for {
			c.SetReadDeadline(time.Now().Add(mqttKeepAlive * 3 / 2))
			if _, _, err := mqttRead(r); err != nil {
				return
			}
		}
	}()
	go func() {
		t := time.NewTicker(mqttKeepAlive / 2)
		defer t.Stop()
		for {
			select {
			case <-v.done:
				return
			case <-t.C:
				v.write([]byte{0xC0, 0})
			}
		}
	}()
	return v, nil
}

func (v *mqttConn) write(b []byte) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.c.SetWriteDeadline(time.Now().Add(10 * time.Second))
	_, err := v.c.Write(b)
	if err != nil {
		v.Close()
	}
	return err
}

// PublishRetained sends a message the broker keeps. An empty one deletes it.
func (v *mqttConn) PublishRetained(topic string, payload []byte) error {
	return v.write(mqttPacket(0x31, append(mqttString(nil, topic), payload...)))
}

// Disconnect leaves cleanly, so the broker does not send the will.
func (v *mqttConn) Disconnect() {
	v.write([]byte{0xE0, 0})
	v.Close()
}

func (v *mqttConn) Close() {
	v.once.Do(func() { close(v.done); v.c.Close() })
}
