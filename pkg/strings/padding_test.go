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

package strings_test

import (
	"testing"

	"github.com/refansa/whatchamacallit/pkg/strings"
)

func TestRightPad(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		length int
		char   []string
		want   string
	}{
		{
			"pads with spaces",
			"hello",
			8,
			nil,
			"hello   ",
		},
		{
			"no padding when equal length",
			"hello",
			5,
			nil,
			"hello",
		},
		{
			"no padding when longer than length",
			"hello",
			3,
			nil,
			"hello",
		},
		{
			"empty string",
			"",
			3,
			nil,
			"   ",
		},
		{
			"custom pad char",
			"hi",
			5,
			[]string{
				"-",
			},
			"hi---",
		},
		{
			"zero length",
			"hi",
			0,
			nil,
			"hi",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			if tt.char != nil {
				got = strings.RightPad(tt.s, tt.length, tt.char...)
			} else {
				got = strings.RightPad(tt.s, tt.length)
			}
			if got != tt.want {
				t.Errorf("RightPad(%q, %d) = %q, want %q", tt.s, tt.length, got, tt.want)
			}
		})
	}
}

func TestRightPad_NegativeLength_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic for negative length, but did not panic")
		}
	}()
	strings.RightPad("hello", -1)
}

func TestLeftPad(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		length int
		char   []string
		want   string
	}{
		{
			"pads with spaces",
			"hello",
			8,
			nil,
			"   hello",
		},
		{
			"no padding when equal length",
			"hello",
			5,
			nil,
			"hello",
		},
		{
			"no padding when longer than length",
			"hello",
			3,
			nil,
			"hello",
		},
		{
			"empty string",
			"",
			3,
			nil,
			"   ",
		},
		{
			"custom pad char",
			"hi",
			5,
			[]string{
				"-",
			},
			"---hi",
		},
		{
			"zero length",
			"hi",
			0,
			nil,
			"hi",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			if tt.char != nil {
				got = strings.LeftPad(tt.s, tt.length, tt.char...)
			} else {
				got = strings.LeftPad(tt.s, tt.length)
			}
			if got != tt.want {
				t.Errorf("LeftPad(%q, %d) = %q, want %q", tt.s, tt.length, got, tt.want)
			}
		})
	}
}

func TestLeftPad_NegativeLength_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic for negative length, but did not panic")
		}
	}()
	strings.LeftPad("hello", -1)
}
