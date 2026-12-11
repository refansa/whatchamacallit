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

package tui

import (
	"strings"
	"testing"
)

func TestLookupDetailKnown(t *testing.T) {
	value := lookupDetail(ref("CPU", "Processor", "Vendor"))
	if value.Source != "CPUID 0x0" {
		t.Fatalf("source = %q", value.Source)
	}
	if value.ReadPath != "cpuid(0x0)" {
		t.Fatalf("read path = %q", value.ReadPath)
	}
	if !strings.Contains(value.Description, "vendor") {
		t.Fatalf("description = %q", value.Description)
	}
}

func TestLookupDetailDMI(t *testing.T) {
	value := lookupDetail(ref("Memory", "Stick 0", "Size"))
	if value.Source != "DMI" {
		t.Fatalf("source = %q", value.Source)
	}
	if value.ReadPath != "dmi" {
		t.Fatalf("read path = %q", value.ReadPath)
	}
}

func TestLookupDetailFallback(t *testing.T) {
	value := lookupDetail(ref("CPU", "Unknown", "Unknown"))
	if value.Source != "collector:CPU" {
		t.Fatalf("source = %q", value.Source)
	}
	if value.ReadPath != "collector" {
		t.Fatalf("read path = %q", value.ReadPath)
	}
	if value.Description == "" {
		t.Fatal("empty description")
	}
}

func TestDetailRegistryCoverage(t *testing.T) {
	data := parityData()
	for _, tab := range data.Tabs {
		for _, frame := range tab.Frames {
			for _, label := range frame.Labels {
				value := lookupDetail(ref(tab.Name, frame.Name, label.Name))
				if value.Source == "" {
					t.Fatalf("%s/%s/%s: empty source", tab.Name, frame.Name, label.Name)
				}
				if value.ReadPath == "" {
					t.Fatalf("%s/%s/%s: empty read path", tab.Name, frame.Name, label.Name)
				}
				if value.Description == "" {
					t.Fatalf("%s/%s/%s: empty description", tab.Name, frame.Name, label.Name)
				}
			}
		}
	}
}
