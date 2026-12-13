// MIT License
//
// Copyright (c) 2026 Muhammad Refansa Ali Muzky
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package config_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/format"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/bench"
)

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")
	cfg, err := config.LoadFile(path, nil, config.Overrides{})
	if err != nil {
		t.Fatalf("LoadFile returned %v", err)
	}
	if cfg.RefreshSeconds != 1 {
		t.Errorf("refresh = %d", cfg.RefreshSeconds)
	}
	if cfg.DefaultTab != "CPU" {
		t.Errorf("tab = %q", cfg.DefaultTab)
	}
	if cfg.TemperatureUnit != format.Celsius {
		t.Errorf("unit = %v", cfg.TemperatureUnit)
	}
	if cfg.BusClock != 0 {
		t.Errorf("bus = %f", cfg.BusClock)
	}
	if !cfg.DaemonAutostart {
		t.Error("daemon autostart default = false")
	}
}

func TestPrecedence(t *testing.T) {
	path := writeConfig(t, `{"refresh_seconds":2,"bus_clock":99.8,"temperature_unit":"fahrenheit"}`)

	file, err := config.LoadFile(path, nil, config.Overrides{})
	if err != nil {
		t.Fatalf("file LoadFile returned %v", err)
	}
	if file.RefreshSeconds != 2 || file.BusClock != 99.8 || file.TemperatureUnit != format.Fahrenheit {
		t.Errorf("file config = %+v", file)
	}

	env := map[string]string{
		"WHA_REFRESH": "3",
		"WHA_BCLK":    "100.5",
	}
	fromEnv, err := config.LoadFile(path, env, config.Overrides{})
	if err != nil {
		t.Fatalf("env LoadFile returned %v", err)
	}
	if fromEnv.RefreshSeconds != 3 || fromEnv.BusClock != 100.5 {
		t.Errorf("env config = %+v", fromEnv)
	}

	refresh := 4
	fromFlag, err := config.LoadFile(path, env, config.Overrides{
		RefreshSeconds: &refresh,
	})
	if err != nil {
		t.Fatalf("flag LoadFile returned %v", err)
	}
	if fromFlag.RefreshSeconds != 4 {
		t.Errorf("flag refresh = %d", fromFlag.RefreshSeconds)
	}
	if fromFlag.BusClock != 100.5 {
		t.Errorf("flag bus = %f", fromFlag.BusClock)
	}
}

func TestMalformedFile(t *testing.T) {
	path := writeConfig(t, `{"unknown":true}`)
	_, err := config.LoadFile(path, nil, config.Overrides{})
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("error = %v", err)
	}
}

func TestInvalidRefresh(t *testing.T) {
	path := writeConfig(t, `{"refresh_seconds":0}`)
	if _, err := config.LoadFile(path, nil, config.Overrides{}); err == nil {
		t.Error("expected an error")
	}
}

func TestDisableEnvironment(t *testing.T) {
	env := map[string]string{
		"WHA_DISABLE": "dmi,hwmon",
	}
	cfg, err := config.LoadFile(filepath.Join(t.TempDir(), "missing.json"), env, config.Overrides{})
	if err != nil {
		t.Fatalf("LoadFile returned %v", err)
	}
	if !cfg.DisabledSubsystem("dmi") || !cfg.DisabledSubsystem("hwmon") {
		t.Errorf("disabled = %v", cfg.Disabled)
	}
	if cfg.DisabledSubsystem("pci") {
		t.Errorf("pci unexpectedly disabled")
	}
}

func TestUnknownSubsystem(t *testing.T) {
	env := map[string]string{
		"WHA_DISABLE": "dmi,unknown",
	}
	if _, err := config.LoadFile(filepath.Join(t.TempDir(), "missing.json"), env, config.Overrides{}); err == nil {
		t.Error("expected an error")
	}
}

func TestInvalidBusClock(t *testing.T) {
	env := map[string]string{
		"WHA_BCLK": "fast",
	}
	if _, err := config.LoadFile(filepath.Join(t.TempDir(), "missing.json"), env, config.Overrides{}); err == nil {
		t.Error("expected an error")
	}
}

func TestDefaultSelectionShowsAll(t *testing.T) {
	selection := config.Default().Selection
	if selection.Type != model.AllFrames || selection.Core != model.AllFrames ||
		selection.Stick != model.AllFrames || selection.GPU != model.AllFrames {
		t.Errorf("selection = %+v", selection)
	}
}

func TestSelectionFromFile(t *testing.T) {
	path := writeConfig(t, `{"selection":{"type":1,"core":2,"stick":3,"gpu":4}}`)
	cfg, err := config.LoadFile(path, nil, config.Overrides{})
	if err != nil {
		t.Fatalf("LoadFile returned %v", err)
	}
	if cfg.Selection.Type != 1 || cfg.Selection.Core != 2 || cfg.Selection.Stick != 3 || cfg.Selection.GPU != 4 {
		t.Errorf("selection = %+v", cfg.Selection)
	}
}

func TestBenchModeFromFile(t *testing.T) {
	path := writeConfig(t, `{
	"bench_mode": "slow"
}`)
	cfg, err := config.LoadFile(path, nil, config.Overrides{})
	if err != nil {
		t.Fatalf("LoadFile returned %v", err)
	}
	if cfg.BenchMode != bench.Slow {
		t.Errorf("bench mode = %v", cfg.BenchMode)
	}
}

func TestBenchModeInvalid(t *testing.T) {
	path := writeConfig(t, `{
	"bench_mode": "turbo"
}`)
	if _, err := config.LoadFile(path, nil, config.Overrides{}); err == nil {
		t.Fatal("expected an error")
	}
}

func TestCacheTestFromFile(t *testing.T) {
	path := writeConfig(t, `{
	"cache_test": 3
}`)
	cfg, err := config.LoadFile(path, nil, config.Overrides{})
	if err != nil {
		t.Fatalf("LoadFile returned %v", err)
	}
	if cfg.CacheTest != 3 {
		t.Errorf("cache test = %d", cfg.CacheTest)
	}
}

func TestCacheTestOutOfRange(t *testing.T) {
	path := writeConfig(t, `{
	"cache_test": 30
}`)
	cfg, err := config.LoadFile(path, nil, config.Overrides{})
	if err != nil {
		t.Fatalf("LoadFile returned %v", err)
	}
	if cfg.CacheTest != 0 {
		t.Errorf("cache test = %d", cfg.CacheTest)
	}
}

func TestBenchModeDefaultsToFast(t *testing.T) {
	if config.Default().BenchMode != bench.Fast {
		t.Errorf("bench mode = %v, want Fast", config.Default().BenchMode)
	}
}

func TestHideEmptyGraphicsFromFile(t *testing.T) {
	path := writeConfig(t, `{
	"hide_empty_graphics": false
}`)
	cfg, err := config.LoadFile(path, nil, config.Overrides{})
	if err != nil {
		t.Fatalf("LoadFile returned %v", err)
	}
	if cfg.HideEmptyGraphics {
		t.Error("hide_empty_graphics should be false")
	}
	if !config.Default().HideEmptyGraphics {
		t.Error("hide_empty_graphics should default to true")
	}
}

func TestBenchParametersFromFile(t *testing.T) {
	path := writeConfig(t, `{
	"bench_threads": 1,
	"bench_duration": 1439
}`)
	cfg, err := config.LoadFile(path, nil, config.Overrides{})
	if err != nil {
		t.Fatalf("LoadFile returned %v", err)
	}
	if cfg.BenchThreads != 1 {
		t.Errorf("bench threads = %d", cfg.BenchThreads)
	}
	if cfg.BenchDuration != bench.MaximumDurationMinutes {
		t.Errorf("bench duration = %d", cfg.BenchDuration)
	}
}

func TestBenchParametersOutOfRange(t *testing.T) {
	path := writeConfig(t, fmt.Sprintf(`{
	"bench_threads": 0,
	"bench_duration": %d
}`, bench.MaximumDurationMinutes+1))
	cfg, err := config.LoadFile(path, nil, config.Overrides{})
	if err != nil {
		t.Fatalf("LoadFile returned %v", err)
	}
	if cfg.BenchThreads != bench.MinimumThreads {
		t.Errorf("bench threads = %d", cfg.BenchThreads)
	}
	if cfg.BenchDuration != bench.MinimumDurationMinutes {
		t.Errorf("bench duration = %d", cfg.BenchDuration)
	}
}

func TestBenchParametersDefaults(t *testing.T) {
	cfg := config.Default()
	if cfg.BenchThreads != bench.DefaultThreads() {
		t.Errorf("bench threads = %d", cfg.BenchThreads)
	}
	if cfg.BenchDuration != bench.MinimumDurationMinutes {
		t.Errorf("bench duration = %d", cfg.BenchDuration)
	}
}
