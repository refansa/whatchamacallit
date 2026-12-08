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

package format_test

import (
	"testing"

	"github.com/refansa/whatchamacallit/internal/format"
)

func TestTemperature(t *testing.T) {
	tests := []struct {
		celsius float64
		unit    format.TemperatureUnit
		want    string
	}{
		{
			0,
			format.Celsius,
			"0.00°C",
		},
		{
			0,
			format.Fahrenheit,
			"32.00°F",
		},
		{
			0,
			format.Kelvin,
			"273.15K",
		},
		{
			0,
			format.Rankine,
			"491.67Ra",
		},
		{
			25,
			format.Celsius,
			"25.00°C",
		},
		{
			25,
			format.Fahrenheit,
			"77.00°F",
		},
		{
			25,
			format.Kelvin,
			"298.15K",
		},
		{
			25,
			format.Rankine,
			"536.67Ra",
		},
		{
			85,
			format.Celsius,
			"85.00°C",
		},
		{
			85,
			format.Fahrenheit,
			"185.00°F",
		},
		{
			85,
			format.Kelvin,
			"358.15K",
		},
		{
			85,
			format.Rankine,
			"644.67Ra",
		},
		{
			-40,
			format.Celsius,
			"-40.00°C",
		},
		{
			-40,
			format.Fahrenheit,
			"-40.00°F",
		},
	}
	for _, tt := range tests {
		if got := format.Temperature(tt.celsius, tt.unit); got != tt.want {
			t.Errorf("Temperature(%v, %v) = %q, want %q", tt.celsius, tt.unit, got, tt.want)
		}
	}
}

func TestTemperatureUnknownUnitFallsBackToCelsius(t *testing.T) {
	if got := format.Temperature(25, format.TemperatureUnit(99)); got != "25.00°C" {
		t.Errorf("got %q, want celsius", got)
	}
}
