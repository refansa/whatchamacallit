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

package pci

import "testing"

func TestParseLocation(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
		ok   bool
	}{
		{
			name: "literal",
			text: "PCI bus 1, device 0, function 0",
			want: "0000:01:00.0",
			ok:   true,
		},
		{
			name: "indirect display",
			text: `@System32\drivers\pci.sys,#65536;PCI bus %1, device %2, function %3;(3,0,0)`,
			want: "0000:03:00.0",
			ok:   true,
		},
		{
			name: "indirect chipset",
			text: `@System32\drivers\pci.sys,#65536;PCI bus %1, device %2, function %3;(0,31,0)`,
			want: "0000:00:1f.0",
			ok:   true,
		},
		{
			name: "empty",
			text: "",
			want: "",
			ok:   false,
		},
	}
	for _, test := range tests {
		got, ok := parseLocation(test.text)
		if got != test.want || ok != test.ok {
			t.Errorf("%s: parseLocation = %q, %v, want %q, %v", test.name, got, ok, test.want, test.ok)
		}
	}
}
