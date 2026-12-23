// Brenner:IO – web interface for the oil boiler reader.
package main

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"flag"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"
)

var version = "dev"

func logf(f string, a ...any) { log.Printf(f, a...) }

func randomString(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return base64.StdEncoding.EncodeToString(b)
}

func env(name, fallback string) string {
	if w := os.Getenv(name); w != "" {
		return w
	}
	return fallback
}

func main() {
	healthy := flag.Bool("healthy", false, "check whether the service responds")
	flag.Parse()
	address := env("BRENNERIO_ADDR", ":8080")
	if *healthy {
		c := http.Client{Timeout: 4 * time.Second}
		h := address
		if h[0] == ':' {
			h = "127.0.0.1" + h
		}
		r, err := c.Get("http://" + h + "/healthz")
		if err != nil || r.StatusCode != 200 {
			os.Exit(1)
		}
		return
	}
	dir := env("BRENNERIO_DATA", "/data")
	core, err := NewCore(dir)
	if err != nil {
		log.Fatal(err)
	}
	workshop := NewWorkshop(dir+"/firmware", env("BRENNERIO_SOURCES", "/app/firmware"), env("BRENNERIO_ESPHOME", "esphome"))
	// Browsers allow USB only on localhost or over https, hence the additional listener with its own certificate
	httpsAddr, httpsPort := env("BRENNERIO_HTTPS_ADDR", ":8443"), ""
	var cert tls.Certificate
	if httpsAddr != "off" {
		if cert, err = LoadCertificate(dir + "/certificate.pem"); err != nil {
			logf("https stays off: %v", err)
		} else {
			_, p, _ := net.SplitHostPort(httpsAddr)
			httpsPort = env("BRENNERIO_HTTPS_PORT", p)
		}
	}
	h := NewWebServer(core, workshop, os.Getenv("BRENNERIO_NO_LOGIN") == "1", httpsPort)
	srv := &http.Server{Addr: address, Handler: h, ReadHeaderTimeout: 10 * time.Second}
	var srvS *http.Server
	if httpsPort != "" {
		srvS = &http.Server{Addr: httpsAddr, Handler: h, ReadHeaderTimeout: 10 * time.Second,
			TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}},
			// Browsers abort on the unknown certificate, no need to log that
			ErrorLog: log.New(io.Discard, "", 0)}
		go func() {
			if err := srvS.ListenAndServeTLS("", ""); !errors.Is(err, http.ErrServerClosed) {
				logf("https stays off: %v", err)
			}
		}()
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	haFinished := make(chan struct{})
	go func() { core.RunHA(ctx); close(haFinished) }()
	go core.RunMarketPrice(ctx, env("BRENNERIO_MARKET_URL", marketURL))
	go func() {
		<-ctx.Done()
		workshop.CancelJob()
		c, cancelFn := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancelFn()
		if srvS != nil {
			srvS.Close()
		}
		if srv.Shutdown(c) != nil {
			srv.Close()
		}
	}()
	logf("Brenner:IO %s listening on %s, data in %s, firmware builds: %t", version, address, dir, workshop.esphome != "")
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	cancel()
	select {
	case <-haFinished:
	case <-time.After(2 * time.Second):
	}
	core.Shutdown()
}
