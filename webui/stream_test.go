package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// An idle stream must outlive the write timeout, with HTTP/2 as well.
func TestStreamIdle(t *testing.T) {
	keepAlive, timeout := streamKeepAlive, streamWriteTimeout
	defer func() { streamKeepAlive, streamWriteTimeout = keepAlive, timeout }()
	streamWriteTimeout = 100 * time.Millisecond
	for _, http2 := range []bool{false, true} {
		for _, c := range []struct {
			keepAlive time.Duration
			want      string
		}{{time.Hour, "data: a\n\nevent: end\ndata: b\n\n"}, {250 * time.Millisecond, "data: a\n\n:\n\nevent: end\ndata: b\n\n"}} {
			streamKeepAlive = c.keepAlive
			srv := httptest.NewUnstartedServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				stream(rw, r, func(send func(string, []byte) error) error {
					send("", []byte("a"))
					time.Sleep(400 * time.Millisecond)
					return send("end", []byte("b"))
				})
			}))
			srv.EnableHTTP2 = http2
			srv.StartTLS()
			a, err := srv.Client().Get(srv.URL)
			if err != nil {
				t.Fatal(err)
			}
			b, err := io.ReadAll(a.Body)
			if err != nil || string(b) != c.want || (a.ProtoMajor == 2) != http2 {
				t.Errorf("HTTP/%d, keep-alive %v: %q, %v", a.ProtoMajor, c.keepAlive, b, err)
			}
			srv.Close()
		}
	}
}
