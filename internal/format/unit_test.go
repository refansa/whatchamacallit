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

func TestBinary(t *testing.T) {
	tests := []struct {
		name      string
		bytes     uint64
		wantValue float64
		wantUnit  string
	}{
		{
			"below the threshold",
			1023,
			1023,
			"B",
		},
		{
			"exactly one kibibyte",
			1 << 10,
			1,
			"KiB",
		},
		{
			"one mebibyte",
			1 << 20,
			1,
			"MiB",
		},
		{
			"one gibibyte",
			1 << 30,
			1,
			"GiB",
		},
		{
			"one tebibyte",
			1 << 40,
			1,
			"TiB",
		},
		{
			"zero",
			0,
			0,
			"B",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, unit := format.Binary(tt.bytes)
			if value != tt.wantValue || unit != tt.wantUnit {
				t.Errorf("Binary(%d) = %v %s, want %v %s", tt.bytes, value, unit, tt.wantValue, tt.wantUnit)
			}
		})
	}
}

func TestSI(t *testing.T) {
	tests := []struct {
		name      string
		bytes     uint64
		wantValue float64
		wantUnit  string
	}{
		{
			"below the threshold",
			999,
			999,
			"B",
		},
		{
			"exactly one kilobyte",
			1000,
			1,
			"kB",
		},
		{
			"one gigabyte",
			1e9,
			1,
			"GB",
		},
		{
			"one terabyte",
			1e12,
			1,
			"TB",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, unit := format.SI(tt.bytes)
			if value != tt.wantValue || unit != tt.wantUnit {
				t.Errorf("SI(%d) = %v %s, want %v %s", tt.bytes, value, unit, tt.wantValue, tt.wantUnit)
			}
		})
	}
}
