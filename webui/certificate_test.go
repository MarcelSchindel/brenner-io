package main

import (
	"bytes"
	"testing"
)

func TestCertificatePersists(t *testing.T) {
	d := t.TempDir() + "/z.pem"
	a, err := LoadCertificate(d)
	if err != nil {
		t.Fatal(err)
	}
	b, err := LoadCertificate(d)
	if err != nil || !bytes.Equal(a.Certificate[0], b.Certificate[0]) {
		t.Fatal("different certificate after a restart", err)
	}
}
