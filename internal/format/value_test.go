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

func TestCPUID(t *testing.T) {
	tests := []struct {
		name    string
		value   uint32
		decimal bool
		want    string
	}{
		{
			"hex default",
			0x0F,
			false,
			"0xF",
		},
		{
			"hex keeps uppercase",
			0xAB,
			false,
			"0xAB",
		},
		{
			"decimal",
			15,
			true,
			"15",
		},
		{
			"zero",
			0,
			false,
			"0x0",
		},
		{
			"large value",
			0x80000000,
			false,
			"0x80000000",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := format.CPUID(tt.value, tt.decimal); got != tt.want {
				t.Errorf("CPUID(%d, %v) = %q, want %q", tt.value, tt.decimal, got, tt.want)
			}
		})
	}
}

func TestMHz(t *testing.T) {
	tests := []struct {
		value float64
		want  string
	}{
		{
			99.9,
			"99.90 MHz",
		},
		{
			100,
			"100.00 MHz",
		},
		{
			3971.7,
			"3971.70 MHz",
		},
	}
	for _, tt := range tests {
		if got := format.MHz(tt.value); got != tt.want {
			t.Errorf("MHz(%v) = %q, want %q", tt.value, got, tt.want)
		}
	}
}

func TestPercent(t *testing.T) {
	tests := []struct {
		value float64
		want  string
	}{
		{
			0,
			"  0.00 %",
		},
		{
			12.3,
			" 12.30 %",
		},
		{
			100,
			"100.00 %",
		},
	}
	for _, tt := range tests {
		if got := format.Percent(tt.value); got != tt.want {
			t.Errorf("Percent(%v) = %q, want %q", tt.value, got, tt.want)
		}
	}
}

func TestSpeedComposite(t *testing.T) {
	tests := []struct {
		name       string
		configured string
		maximum    string
		want       string
	}{
		{
			"both",
			"3200 MT/s",
			"3600 MT/s",
			"3200 MT/s (configured) / 3600 MT/s (max)",
		},
		{
			"configured only",
			"3200 MT/s",
			"",
			"3200 MT/s (configured)",
		},
		{
			"maximum only",
			"",
			"3600 MT/s",
			"3600 MT/s (max)",
		},
		{
			"neither",
			"",
			"",
			"",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := format.SpeedComposite(tt.configured, tt.maximum); got != tt.want {
				t.Errorf("SpeedComposite() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestVoltageComposite(t *testing.T) {
	tests := []struct {
		name       string
		minimum    string
		configured string
		maximum    string
		want       string
	}{
		{
			"all three",
			"1.200 V",
			"1.250 V",
			"1.350 V",
			"1.200 V (min) / 1.250 V (configured) / 1.350 V (max)",
		},
		{
			"configured only",
			"",
			"1.250 V",
			"",
			"1.250 V (configured)",
		},
		{
			"min and max",
			"1.200 V",
			"",
			"1.350 V",
			"1.200 V (min) / 1.350 V (max)",
		},
		{
			"neither",
			"",
			"",
			"",
			"",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := format.VoltageComposite(tt.minimum, tt.configured, tt.maximum); got != tt.want {
				t.Errorf("VoltageComposite() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMHzInt(t *testing.T) {
	tests := []struct {
		value float64
		want  string
	}{
		{
			99.9,
			" 100 MHz",
		},
		{
			3971.7,
			"3972 MHz",
		},
	}
	for _, tt := range tests {
		if got := format.MHzInt(tt.value); got != tt.want {
			t.Errorf("MHzInt(%v) = %q, want %q", tt.value, got, tt.want)
		}
	}
}

func TestMultiplier(t *testing.T) {
	tests := []struct {
		name    string
		current float64
		minimum float64
		maximum float64
		want    string
	}{
		{
			name:    "no bounds",
			current: 39.75,
			want:    "x 39.75",
		},
		{
			name:    "both bounds",
			current: 39.75,
			minimum: 9.5,
			maximum: 12,
			want:    "x39.8 (9.5-12)",
		},
		{
			name:    "narrow current",
			current: 4.5,
			minimum: 22,
			maximum: 40,
			want:    "x 4.5 (22-40)",
		},
		{
			name:    "missing minimum",
			current: 39.75,
			maximum: 40,
			want:    "x39.8 (?-40)",
		},
		{
			name:    "missing maximum",
			current: 39.75,
			minimum: 22,
			want:    "x39.8 (22-?)",
		},
		{
			name:    "reversed bounds",
			current: 39.75,
			minimum: 40,
			maximum: 22,
			want:    "x39.8 (40-22)",
		},
		{
			name:    "zero current",
			current: 0,
			want:    "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := format.Multiplier(tt.current, tt.minimum, tt.maximum); got != tt.want {
				t.Errorf("Multiplier(%v, %v, %v) = %q, want %q", tt.current, tt.minimum, tt.maximum, got, tt.want)
			}
		})
	}
}

func TestVoltage(t *testing.T) {
	got := format.Voltage(1.34)
	if got != "1.340 V" {
		t.Errorf("Voltage() = %q", got)
	}
}

func TestMBps(t *testing.T) {
	for _, tt := range []struct {
		value float64
		want  string
	}{
		{0, "0.00 MB/s"},
		{12345.6, "12345.60 MB/s"},
		{27764.539, "27764.54 MB/s"},
	} {
		if got := format.MBps(tt.value); got != tt.want {
			t.Errorf("MBps(%v) = %q, want %q", tt.value, got, tt.want)
		}
	}
}
