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

// Reference documentation:
// https://www.kernel.org/doc/html/latest/hwmon/sysfs-interface.html
// https://www.kernel.org/doc/html/latest/hwmon/hwmon-kernel-api.html

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const (
	defaultRoot           = "/sys/class/hwmon"
	driverFile            = "name"
	labelSuffix           = "_label"
	inputSuffix           = "_input"
	tempGlob              = "temp*"
	voltageGlob           = "in*"
	millidegreesPerDegree = 1000
	millivoltsPerVolt     = 1000
	coreLabelFormat       = "Core %d"
	tdieLabel             = "Tdie"
	cpuLabel              = "CPU"
	temp1Input            = "temp1_input"
	kelvinTenthsScale     = 10.0
	celsiusKelvinOffset   = 273.15
)

type Sensor struct {
	Driver string
	Label  string
	Input  string
}

type Device struct {
	Driver   string
	Path     string
	Sensors  []Sensor
	Voltages []Sensor
}

type voltageRule struct {
	driver string
	label  string
}

var voltageRules = []voltageRule{
	{
		driver: "zenpower",
		label:  "SVI2_Core",
	},
}

func Discover(root string) ([]Device, error) {
	entries, err := filepath.Glob(filepath.Join(root, "hwmon*"))
	if err != nil {
		return nil, err
	}
	sort.Strings(entries)
	devices := make([]Device, 0, len(entries))
	for _, path := range entries {
		driver, err := readTrimmed(filepath.Join(path, driverFile))
		if err != nil {
			continue
		}
		sensors, err := discoverSensors(path, driver, tempGlob)
		if err != nil {
			return nil, err
		}
		voltages, err := discoverSensors(path, driver, voltageGlob)
		if err != nil {
			return nil, err
		}
		devices = append(devices, Device{
			Driver:   driver,
			Path:     path,
			Sensors:  sensors,
			Voltages: voltages,
		})
	}
	return devices, nil
}

func Select(devices []Device, core int) (Sensor, bool) {
	coreLabel := coreLabel(core)
	rules := []func(Sensor) bool{
		func(sensor Sensor) bool {
			return sensor.Driver == "coretemp" && sensor.Label == coreLabel
		},
		func(sensor Sensor) bool {
			return sensor.Driver == "k8temp" && sensor.Label == coreLabel
		},
		func(sensor Sensor) bool {
			return sensor.Driver == "k10temp" && sensor.Label == tdieLabel
		},
		func(sensor Sensor) bool {
			return sensor.Driver == "k10temp" && sensor.Label == "" && filepath.Base(sensor.Input) == temp1Input
		},
		func(sensor Sensor) bool {
			return sensor.Driver == "zenpower" && sensor.Label == "" && filepath.Base(sensor.Input) == temp1Input
		},
		func(sensor Sensor) bool {
			return strings.Contains(strings.ToUpper(sensor.Label), cpuLabel)
		},
	}
	for _, rule := range rules {
		for _, device := range devices {
			for _, sensor := range device.Sensors {
				if rule(sensor) {
					return sensor, true
				}
			}
		}
	}
	return Sensor{}, false
}

func SelectVoltage(devices []Device) (Sensor, bool) {
	for _, rule := range voltageRules {
		for _, device := range devices {
			for _, sensor := range device.Voltages {
				if sensor.Driver == rule.driver && sensor.Label == rule.label {
					return sensor, true
				}
			}
		}
	}
	return Sensor{}, false
}

func ReadCelsius(sensor Sensor) (float64, error) {
	return readScaled(sensor.Input, millidegreesPerDegree)
}

func ReadVoltage(sensor Sensor) (float64, error) {
	return readScaled(sensor.Input, millivoltsPerVolt)
}

func readScaled(path string, divisor float64) (float64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	value, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	if err != nil {
		return 0, err
	}
	return float64(value) / divisor, nil
}

func discoverSensors(path, driver, glob string) ([]Sensor, error) {
	labels, err := filepath.Glob(filepath.Join(path, glob+labelSuffix))
	if err != nil {
		return nil, err
	}
	inputs, err := filepath.Glob(filepath.Join(path, glob+inputSuffix))
	if err != nil {
		return nil, err
	}
	sensors := make([]Sensor, 0, len(inputs))
	seen := make(map[string]bool, len(inputs))
	for _, labelPath := range labels {
		input := strings.TrimSuffix(labelPath, labelSuffix) + inputSuffix
		if _, err := os.Stat(input); err != nil {
			continue
		}
		label, err := readTrimmed(labelPath)
		if err != nil {
			continue
		}
		sensors = append(sensors, Sensor{
			Driver: driver,
			Label:  label,
			Input:  input,
		})
		seen[input] = true
	}
	for _, input := range inputs {
		if seen[input] {
			continue
		}
		if _, err := os.Stat(strings.TrimSuffix(input, inputSuffix) + labelSuffix); err == nil {
			continue
		}
		sensors = append(sensors, Sensor{
			Driver: driver,
			Input:  input,
		})
	}
	return sensors, nil
}

func readTrimmed(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func coreLabel(core int) string {
	return fmt.Sprintf(coreLabelFormat, core)
}

func kelvinTenthsToCelsius(value uint32) float64 {
	return float64(value)/kelvinTenthsScale - celsiusKelvinOffset
}

var errNoTemperatureSensor = errors.New("no temperature sensor")

var errNoVoltageSensor = errors.New("no voltage sensor")
