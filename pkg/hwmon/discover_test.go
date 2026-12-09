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

package hwmon

import (
	"math"
	"path/filepath"
	"testing"
)

func fixtureDevices(t *testing.T, name string) []Device {
	t.Helper()
	devices, err := Discover(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("Discover returned %v", err)
	}
	return devices
}

func fixtureTemperature(t *testing.T, name string, core int) float64 {
	t.Helper()
	sensor, ok := Select(fixtureDevices(t, name), core)
	if !ok {
		t.Fatalf("no sensor in %s for core %d", name, core)
	}
	value, err := ReadCelsius(sensor)
	if err != nil {
		t.Fatalf("ReadCelsius returned %v", err)
	}
	return value
}

func TestSelectCoreTempByCore(t *testing.T) {
	if value := fixtureTemperature(t, "coretemp", 0); value != 45 {
		t.Errorf("core 0 = %f", value)
	}
	if value := fixtureTemperature(t, "coretemp", 1); value != 47 {
		t.Errorf("core 1 = %f", value)
	}
}

func TestSelectK8TempByCore(t *testing.T) {
	if value := fixtureTemperature(t, "k8temp", 0); value != 42 {
		t.Errorf("temperature = %f", value)
	}
}

func TestSelectK10TempPrefersTdie(t *testing.T) {
	if value := fixtureTemperature(t, "k10temp_tdie", 0); value != 55 {
		t.Errorf("temperature = %f", value)
	}
}

func TestSelectK10TempFallsBackToTemp1(t *testing.T) {
	if value := fixtureTemperature(t, "k10temp_plain", 0); value != 50 {
		t.Errorf("temperature = %f", value)
	}
}

func TestSelectZenpowerTemp1(t *testing.T) {
	if value := fixtureTemperature(t, "zenpower", 0); value != 52 {
		t.Errorf("temperature = %f", value)
	}
}

func TestSelectCPULabelFallback(t *testing.T) {
	if value := fixtureTemperature(t, "cpu_label", 0); value != 40 {
		t.Errorf("temperature = %f", value)
	}
}

func TestSelectTwoChips(t *testing.T) {
	if value := fixtureTemperature(t, "two_chips", 1); value != 31 {
		t.Errorf("temperature = %f", value)
	}
	if value := fixtureTemperature(t, "two_chips", 0); value != 30 {
		t.Errorf("temperature = %f", value)
	}
}

func TestSelectMissingCore(t *testing.T) {
	if _, ok := Select(fixtureDevices(t, "coretemp"), 9); ok {
		t.Error("selected a missing core")
	}
}

func TestDiscoverSkipsUnknownDriver(t *testing.T) {
	devices := fixtureDevices(t, "unknown")
	if len(devices) != 0 {
		t.Errorf("devices = %v", devices)
	}
}

func TestKelvinTenthsToCelsius(t *testing.T) {
	value := kelvinTenthsToCelsius(2981)
	if math.Abs(value-24.95) > 0.001 {
		t.Errorf("celsius = %f", value)
	}
}

func TestSelectZenpowerVoltageLabel(t *testing.T) {
	sensor, ok := SelectVoltage(fixtureDevices(t, "voltage_label"))
	if !ok {
		t.Fatal("no voltage sensor found")
	}
	value, err := ReadVoltage(sensor)
	if err != nil {
		t.Fatalf("ReadVoltage returned %v", err)
	}
	if math.Abs(value-1.34) > 0.0005 {
		t.Errorf("voltage = %f", value)
	}
}

func TestSelectVoltageLabelAbsent(t *testing.T) {
	if _, ok := SelectVoltage(fixtureDevices(t, "voltage_nolabel")); ok {
		t.Error("selected a voltage sensor without a known label")
	}
}
