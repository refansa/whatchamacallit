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

package config

// Reference documentation:
// https://specifications.freedesktop.org/basedir-spec/latest/
// https://pkg.go.dev/os#UserConfigDir

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/refansa/whatchamacallit/internal/format"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/bench"
	"github.com/refansa/whatchamacallit/pkg/cache"
)

const (
	configDirName      = "whatchamacallit"
	configFileName     = "config.json"
	defaultRefresh     = 1
	defaultTab         = "CPU"
	envBusClock        = "WHA_BCLK"
	envDisable         = "WHA_DISABLE"
	envForceFallback   = "WHA_FORCE_FALLBACK"
	envRefresh         = "WHA_REFRESH"
	envTemperatureUnit = "WHA_TEMP_UNIT"
	minimumRefresh     = 1
	minimumSelection   = 0
	minimumBusClock    = 0.0
)

var allowedSubsystems = []string{
	"pci",
	"dmi",
	"hwmon",
	"msr",
	"smbus",
}

var allowedFallbacks = []string{
	"temp",
	"volt",
	"freq",
	"mult",
}

type Config struct {
	TemperatureUnit   format.TemperatureUnit
	RefreshSeconds    int
	DefaultTab        string
	Selection         model.Selection
	CPUIDDecimal      bool
	DaemonAutostart   bool
	BusClock          float64
	CacheTest         int
	BenchMode         bench.Mode
	BenchThreads      int
	BenchDuration     int
	HideEmptyGraphics bool
	Disabled          map[string]bool
	ForceFallback     map[string]bool
}

type Overrides struct {
	RefreshSeconds *int
}

type fileConfig struct {
	TemperatureUnit   *string          `json:"temperature_unit"`
	RefreshSeconds    *int             `json:"refresh_seconds"`
	DefaultTab        *string          `json:"default_tab"`
	Selection         *selectionConfig `json:"selection"`
	CPUIDDecimal      *bool            `json:"cpuid_decimal"`
	DaemonAutostart   *bool            `json:"daemon_autostart"`
	BusClock          *float64         `json:"bus_clock"`
	CacheTest         *int             `json:"cache_test"`
	BenchMode         *string          `json:"bench_mode"`
	BenchThreads      *int             `json:"bench_threads"`
	BenchDuration     *int             `json:"bench_duration"`
	HideEmptyGraphics *bool            `json:"hide_empty_graphics"`
}

type selectionConfig struct {
	Type  *int `json:"type"`
	Core  *int `json:"core"`
	Stick *int `json:"stick"`
	GPU   *int `json:"gpu"`
}

func Default() Config {
	return Config{
		TemperatureUnit:   format.Celsius,
		RefreshSeconds:    defaultRefresh,
		DefaultTab:        defaultTab,
		DaemonAutostart:   true,
		BenchMode:         bench.Fast,
		BenchThreads:      bench.DefaultThreads(),
		BenchDuration:     bench.MinimumDurationMinutes,
		HideEmptyGraphics: true,
		Selection: model.Selection{
			Type:  model.AllFrames,
			Core:  model.AllFrames,
			Stick: model.AllFrames,
			GPU:   model.AllFrames,
		},
		Disabled:      map[string]bool{},
		ForceFallback: map[string]bool{},
	}
}

func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, configDirName, configFileName), nil
}

func Environ() map[string]string {
	env := make(map[string]string, len(os.Environ()))
	for _, entry := range os.Environ() {
		key, value, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		env[key] = value
	}
	return env
}

func Load(overrides Overrides) (Config, error) {
	path, err := DefaultPath()
	if err != nil {
		return Config{}, err
	}
	return LoadFile(path, Environ(), overrides)
}

func LoadFile(path string, env map[string]string, overrides Overrides) (Config, error) {
	file, err := loadFile(path)
	if err != nil {
		return Config{}, err
	}
	return Resolve(&file, env, overrides)
}

func Resolve(file *Config, env map[string]string, overrides Overrides) (Config, error) {
	cfg := *file
	if err := applyEnv(&cfg, env); err != nil {
		return Config{}, err
	}
	if overrides.RefreshSeconds != nil {
		if *overrides.RefreshSeconds < minimumRefresh {
			return Config{}, errors.New("refresh must be at least 1 second")
		}
		cfg.RefreshSeconds = *overrides.RefreshSeconds
	}
	return cfg, nil
}

func (c *Config) DisabledSubsystem(name string) bool {
	return c.Disabled[name]
}

func (c *Config) ForcesFallback(name string) bool {
	return c.ForceFallback[name]
}

func loadFile(path string) (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return Config{}, err
	}
	var file fileConfig
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&file); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	if err := file.apply(&cfg); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}

func (f *fileConfig) apply(cfg *Config) error {
	if f.TemperatureUnit != nil {
		unit, err := parseUnit(*f.TemperatureUnit)
		if err != nil {
			return err
		}
		cfg.TemperatureUnit = unit
	}
	if f.RefreshSeconds != nil {
		if *f.RefreshSeconds < minimumRefresh {
			return errors.New("refresh_seconds must be at least 1")
		}
		cfg.RefreshSeconds = *f.RefreshSeconds
	}
	if f.DefaultTab != nil {
		if *f.DefaultTab == "" {
			return errors.New("default_tab must not be empty")
		}
		cfg.DefaultTab = *f.DefaultTab
	}
	if f.Selection != nil {
		if err := f.Selection.apply(&cfg.Selection); err != nil {
			return err
		}
	}
	if f.CPUIDDecimal != nil {
		cfg.CPUIDDecimal = *f.CPUIDDecimal
	}
	if f.DaemonAutostart != nil {
		cfg.DaemonAutostart = *f.DaemonAutostart
	}
	if f.BusClock != nil {
		if *f.BusClock < minimumBusClock {
			return errors.New("bus_clock must not be negative")
		}
		cfg.BusClock = *f.BusClock
	}
	if f.HideEmptyGraphics != nil {
		cfg.HideEmptyGraphics = *f.HideEmptyGraphics
	}
	if f.BenchMode != nil {
		mode, err := bench.ParseMode(*f.BenchMode)
		if err != nil {
			return err
		}
		cfg.BenchMode = mode
	}
	if f.BenchThreads != nil {
		cfg.BenchThreads = *f.BenchThreads
		if cfg.BenchThreads < bench.MinimumThreads || cfg.BenchThreads > bench.DefaultThreads() {
			cfg.BenchThreads = bench.MinimumThreads
		}
	}
	if f.BenchDuration != nil {
		cfg.BenchDuration = *f.BenchDuration
		if cfg.BenchDuration < bench.MinimumDurationMinutes || cfg.BenchDuration > bench.MaximumDurationMinutes {
			cfg.BenchDuration = bench.MinimumDurationMinutes
		}
	}
	if f.CacheTest != nil {
		cfg.CacheTest = *f.CacheTest
		if cfg.CacheTest < minimumSelection || cfg.CacheTest >= cache.TestCount {
			cfg.CacheTest = minimumSelection
		}
	}
	return nil
}

func (s selectionConfig) apply(selection *model.Selection) error {
	values := []struct {
		value  *int
		target *int
		name   string
	}{
		{
			value:  s.Type,
			target: &selection.Type,
			name:   "selection.type",
		},
		{
			value:  s.Core,
			target: &selection.Core,
			name:   "selection.core",
		},
		{
			value:  s.Stick,
			target: &selection.Stick,
			name:   "selection.stick",
		},
		{
			value:  s.GPU,
			target: &selection.GPU,
			name:   "selection.gpu",
		},
	}
	for _, item := range values {
		if item.value == nil {
			continue
		}
		if *item.value < model.AllFrames {
			return fmt.Errorf("%s must not be less than %d", item.name, model.AllFrames)
		}
		*item.target = *item.value
	}
	return nil
}

func applyEnv(cfg *Config, env map[string]string) error {
	if value, ok := env[envBusClock]; ok && value != "" {
		bus, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("%s: %w", envBusClock, err)
		}
		if bus < minimumBusClock {
			return fmt.Errorf("%s must not be negative", envBusClock)
		}
		cfg.BusClock = bus
	}
	if value, ok := env[envRefresh]; ok && value != "" {
		refresh, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("%s: %w", envRefresh, err)
		}
		if refresh < minimumRefresh {
			return fmt.Errorf("%s must be at least 1", envRefresh)
		}
		cfg.RefreshSeconds = refresh
	}
	if value, ok := env[envTemperatureUnit]; ok && value != "" {
		unit, err := parseUnit(value)
		if err != nil {
			return err
		}
		cfg.TemperatureUnit = unit
	}
	if value, ok := env[envDisable]; ok && value != "" {
		disabled, err := parseList(value, allowedSubsystems)
		if err != nil {
			return fmt.Errorf("%s: %w", envDisable, err)
		}
		cfg.Disabled = disabled
	}
	if value, ok := env[envForceFallback]; ok && value != "" {
		forced, err := parseList(value, allowedFallbacks)
		if err != nil {
			return fmt.Errorf("%s: %w", envForceFallback, err)
		}
		cfg.ForceFallback = forced
	}
	return nil
}

func parseUnit(value string) (format.TemperatureUnit, error) {
	switch strings.ToLower(value) {
	case "celsius":
		return format.Celsius, nil
	case "fahrenheit":
		return format.Fahrenheit, nil
	case "kelvin":
		return format.Kelvin, nil
	case "rankine":
		return format.Rankine, nil
	default:
		return format.Celsius, fmt.Errorf("unknown temperature unit %q", value)
	}
}

func parseList(value string, allowed []string) (map[string]bool, error) {
	result := make(map[string]bool, len(allowed))
	for _, item := range strings.Split(value, ",") {
		name := strings.TrimSpace(item)
		if name == "" {
			continue
		}
		if !allowedValue(name, allowed) {
			return nil, fmt.Errorf("unknown value %q", name)
		}
		result[name] = true
	}
	return result, nil
}

func allowedValue(value string, allowed []string) bool {
	for _, candidate := range allowed {
		if candidate == value {
			return true
		}
	}
	return false
}
