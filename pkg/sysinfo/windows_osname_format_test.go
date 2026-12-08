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

func TestFormatWindowsOSName(t *testing.T) {
	tests := []struct {
		product string
		display string
		build   uint32
		want    string
	}{
		{
			"Windows 10 Pro",
			"24H2",
			22631,
			"Windows 11 Pro Version 24H2",
		},
		{
			"Windows 10 Pro",
			"",
			19045,
			"Windows 10 Pro",
		},
		{
			"Windows 11 Home",
			"23H2",
			22631,
			"Windows 11 Home Version 23H2",
		},
		{
			"",
			"",
			0,
			"Windows",
		},
	}
	for _, test := range tests {
		if got := formatWindowsOSName(test.product, test.display, test.build); got != test.want {
			t.Errorf("formatWindowsOSName(%q, %q, %d) = %q, want %q",
				test.product, test.display, test.build, got, test.want)
		}
	}
}
