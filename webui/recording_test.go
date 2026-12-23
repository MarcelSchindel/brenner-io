package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBuiltWithSimulation(t *testing.T) {
	dir := t.TempDir()
	build := filepath.Join(dir, ".esphome", "build", "brennerio")
	os.MkdirAll(build, 0o700)
	const built = "2026-12-23 16:48:12 +0100"
	config, info := filepath.Join(dir, "brennerio.yaml"), filepath.Join(build, "build_info.json")
	f := defaultFirmware()
	f.Simulation = true
	os.WriteFile(config, []byte(f.yaml(2, "/x")), 0o600)
	os.WriteFile(info, []byte(`{"build_time_str":"`+built+`"}`), 0o600)
	now := time.Now()
	os.Chtimes(config, now, now.Add(-time.Minute))
	if !builtWithSimulation(dir, built) {
		t.Error("test firmware not recognized")
	}
	if builtWithSimulation(dir, "2026-12-01 10:00:00 +0100") || builtWithSimulation(dir, "") {
		t.Error("other firmware taken for a test")
	}
	// A new build has started, its configuration says nothing about the firmware on the device
	os.Chtimes(config, now, now.Add(time.Minute))
	if builtWithSimulation(dir, built) {
		t.Error("configuration of the next build used")
	}
	f.Simulation = false
	if y := f.yaml(2, "/x"); strings.Contains(y, simulationProject) || strings.Contains(y, "ems_simulator") {
		t.Error("real firmware marked as a test")
	}
}

func TestDeleteRecording(t *testing.T) {
	k, err := NewCore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer k.Shutdown()
	if k.DeleteRecording() == nil {
		t.Error("allowed without a device")
	}
	k.Update(func(e *Settings) {
		e.Mode, e.Host, e.APIKey, e.TestRecording = "device", "127.0.0.1:1", randomString(32), true
	})
	if err := k.Restart(); err != nil {
		t.Fatal(err)
	}
	store := k.activeStore()
	store.CountMeter(time.Now(), kRuntime, 100)
	store.CountMeter(time.Now(), kRuntime, 160)
	if _, err := k.AddTankEntry(TankEntry{Kind: "reading", Level: 1500}); err != nil {
		t.Fatal(err)
	}
	if err := k.DeleteRecording(); err != nil {
		t.Fatal(err)
	}
	if _, ok := k.activeStore().MeterReading(kRuntime); ok || len(k.tank) != 0 {
		t.Error("something is left")
	}
	if e := k.CurrentSettings(); e.TestRecording || e.Host != "127.0.0.1:1" {
		t.Error("settings wrong", e.TestRecording, e.Host)
	}
}
