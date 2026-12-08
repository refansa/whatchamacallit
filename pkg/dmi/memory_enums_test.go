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

package dmi

import "testing"

func TestMemoryTypeName(t *testing.T) {
	tests := []struct {
		value byte
		want  string
	}{
		{
			0x1A,
			"DDR4",
		},
		{
			0x22,
			"DDR5",
		},
		{
			0x18,
			"DDR3",
		},
		{
			0x99,
			"0x99",
		},
	}
	for _, test := range tests {
		if got := MemoryTypeName(test.value); got != test.want {
			t.Errorf("MemoryTypeName(%#x) = %q, want %q", test.value, got, test.want)
		}
	}
}

func TestMemoryTypeDetail(t *testing.T) {
	detail := uint16(1<<7) | uint16(1<<9)
	if got := MemoryTypeDetail(detail); got != "Synchronous Unbuffered" {
		t.Errorf("detail = %q", got)
	}
	if got := MemoryTypeDetail(0); got != "" {
		t.Errorf("empty detail = %q", got)
	}
}
