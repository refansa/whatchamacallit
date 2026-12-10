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

package gpu

import "testing"

func TestLinkText(t *testing.T) {
	full := Link{
		CurrentGeneration: 4,
		CurrentWidth:      16,
		MaximumGeneration: 4,
		MaximumWidth:      16,
	}
	if text, ok := full.Text(); !ok || text != "PCIe Gen4x16 (current) / Gen4x16 (max)" {
		t.Errorf("text = %q/%v", text, ok)
	}

	currentOnly := Link{
		CurrentGeneration: 3,
		CurrentWidth:      16,
	}
	if text, ok := currentOnly.Text(); !ok || text != "PCIe Gen3x16 (current)" {
		t.Errorf("text = %q/%v", text, ok)
	}

	if _, ok := (Link{}).Text(); ok {
		t.Error("an empty link should not report text")
	}
}

func TestGenerationForSpeed(t *testing.T) {
	cases := map[string]int{
		"2.5 GT/s PCIe": 1,
		"5.0 GT/s PCIe": 2,
		"8.0 GT/s PCIe": 3,
		"16.0 GT/s":     4,
		"32.0 GT/s":     5,
		"64.0 GT/s":     6,
		"":              0,
		"bogus":         0,
	}
	for text, want := range cases {
		if got := generationForSpeed(text); got != want {
			t.Errorf("%q = %d, want %d", text, got, want)
		}
	}
}

func TestActiveProfile(t *testing.T) {
	lines := []string{
		"0: 2.5GT/s, x16 300Mhz",
		"1: 8.0GT/s, x16 300Mhz *",
		"2: 16.0GT/s, x16 300Mhz",
	}
	speed, width, ok := activeProfile(lines)
	if !ok {
		t.Fatal("no active profile")
	}
	if speed != "8.0GT/s" || width != 16 {
		t.Errorf("profile = %q/%d", speed, width)
	}
	if generationForSpeed(speed) != 3 {
		t.Errorf("generation = %d, want 3", generationForSpeed(speed))
	}

	if _, _, ok := activeProfile([]string{
		"0: 2.5GT/s, x16 300Mhz",
	}); ok {
		t.Error("a profile without an active mark should not be chosen")
	}
}
