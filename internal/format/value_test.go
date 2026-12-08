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
