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

//go:build windows

package hwmon

import (
	"os"
	"testing"
)

const (
	integrationEnv                 = "WMI_INTEGRATION"
	minimumThermalZoneTenthsKelvin = 2000
	maximumThermalZoneTenthsKelvin = 4000
)

func TestThermalZones(t *testing.T) {
	if os.Getenv(integrationEnv) == "" {
		t.Skip("set WMI_INTEGRATION=1 to query the thermal zone")
	}
	zones, err := thermalZones()
	if err != nil {
		t.Fatalf("thermalZones returned %v", err)
	}
	if len(zones) == 0 {
		t.Fatal("no thermal zones")
	}
	for _, zone := range zones {
		if zone.CurrentTemperature < minimumThermalZoneTenthsKelvin || zone.CurrentTemperature > maximumThermalZoneTenthsKelvin {
			t.Errorf("temperature = %d tenths Kelvin", zone.CurrentTemperature)
		}
	}
	second, err := thermalZones()
	if err != nil {
		t.Fatalf("second thermalZones returned %v", err)
	}
	if len(second) != len(zones) {
		t.Errorf("zone count changed from %d to %d", len(zones), len(second))
	}
}
