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

package sysinfo

import "testing"

func TestParseSecureBootVar(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want bool
	}{
		{
			name: "secure boot enabled",
			//        attrs (4 bytes)        value
			data: []byte{
				0x06,
				0x00,
				0x00,
				0x00,
				0x01,
			},
			want: true,
		},
		{
			name: "secure boot disabled",
			data: []byte{
				0x06,
				0x00,
				0x00,
				0x00,
				0x00,
			},
			want: false,
		},
		{
			name: "more than 5 bytes, enabled",
			data: []byte{
				0x06,
				0x00,
				0x00,
				0x00,
				0x01,
				0xFF,
			},
			want: true,
		},
		{
			name: "exactly 4 bytes (too short)",
			data: []byte{
				0x06,
				0x00,
				0x00,
				0x00,
			},
			want: false,
		},
		{
			name: "empty data",
			data: []byte{},
			want: false,
		},
		{
			name: "nil data",
			data: nil,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseSecureBootVar(tt.data)
			if got != tt.want {
				t.Errorf("parseSecureBootVar(%v) = %v, want %v", tt.data, got, tt.want)
			}
		})
	}
}
