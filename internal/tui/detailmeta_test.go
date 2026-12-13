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

// Reference documentation:
// https://learn.microsoft.com/en-us/windows/win32/sysinfo/registry

package tui

import (
	"strings"
	"testing"
)

func TestLookupDetailKnown(t *testing.T) {
	value := lookupDetail(ref("CPU", "Processor", "Vendor"), platformLinux)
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
	value := lookupDetail(ref("Memory", "Stick 0", "Size"), platformLinux)
	if value.Source != "DMI" {
		t.Fatalf("source = %q", value.Source)
	}
	if value.ReadPath != "dmi" {
		t.Fatalf("read path = %q", value.ReadPath)
	}
}

func TestLookupDetailUnregistered(t *testing.T) {
	value := lookupDetail(ref("CPU", "Unknown", "Unknown"), platformLinux)
	if value.Source != "collector:CPU" {
		t.Fatalf("source = %q", value.Source)
	}
	if value.ReadPath != "collector" {
		t.Fatalf("read path = %q", value.ReadPath)
	}
	if value.Description != "" {
		t.Fatalf("description = %q", value.Description)
	}
}

func TestDetailDescriptionDynamicSection(t *testing.T) {
	first := lookupDetail(ref("CPU", "#0 P-core", "Cores"), platformLinux)
	later := lookupDetail(ref("CPU", "#4 E-core", "Cores"), platformLinux)
	if later.Description == "" {
		t.Fatal("empty description")
	}
	if later.Description != first.Description {
		t.Fatalf("#4 E-core description = %q, #0 P-core = %q", later.Description, first.Description)
	}
}

func TestDetailRegistryCoverage(t *testing.T) {
	data := parityData()
	references := make([]fieldRef, 0)
	for _, tab := range data.Tabs {
		for _, frame := range tab.Frames {
			for _, label := range frame.Labels {
				references = append(references, ref(tab.Name, frame.Name, label.Name))
			}
		}
	}
	references = append(references,
		ref("Memory", "Stick 9", "Size"),
		ref("Graphics", "Card 9", "Model"),
		ref("CPU", "#4 E-core", "Cores"),
		ref("CPU", "#1 P-core", "Threads"),
	)
	for _, reference := range references {
		value := lookupDetail(reference, platformLinux)
		if value.Source == "" {
			t.Fatalf("%s/%s/%s: empty source", reference.Tab, reference.Section, reference.Label)
		}
		if strings.HasPrefix(value.Source, "collector:") {
			t.Errorf("%s/%s/%s: no provenance entry", reference.Tab, reference.Section, reference.Label)
		}
		if value.ReadPath == "" {
			t.Fatalf("%s/%s/%s: empty read path", reference.Tab, reference.Section, reference.Label)
		}
		if value.Description == "" {
			t.Fatalf("%s/%s/%s: empty description", reference.Tab, reference.Section, reference.Label)
		}
	}
}

func TestDetailDescriptions(t *testing.T) {
	cases := []struct {
		reference fieldRef
		want      string
	}{
		{
			reference: ref("CPU", "Processor", "Vendor"),
			want:      "vendor",
		},
		{
			reference: ref("CPU", "Processor", "Stepping"),
			want:      "silicon revision",
		},
		{
			reference: ref("CPU", "Count", "Cores"),
			want:      "physical cores",
		},
		{
			reference: ref("CPU", "Clocks", "Usage"),
			want:      "idle",
		},
		{
			reference: ref("Caches", "L1 Data", "Size"),
			want:      "cache level",
		},
		{
			reference: ref("Caches", "Test", "Selected"),
			want:      "test",
		},
		{
			reference: ref("Motherboard", "Motherboard", "Manufacturer"),
			want:      "motherboard",
		},
		{
			reference: ref("Motherboard", "BIOS", "ROM Size"),
			want:      "firmware",
		},
		{
			reference: ref("Motherboard", "Chipset", "Model"),
			want:      "chipset",
		},
		{
			reference: ref("Memory", "Stick 3", "Size"),
			want:      "module",
		},
		{
			reference: ref("Memory", "Stick 3", "Speed"),
			want:      "rated",
		},
		{
			reference: ref("Memory", "Memory", "Size"),
			want:      "module",
		},
		{
			reference: ref("System", "Operating System", "Name"),
			want:      "operating system",
		},
		{
			reference: ref("System", "Memory", "Free"),
			want:      "available",
		},
		{
			reference: ref("System", "Firmware", "HVCI (Windows Only)"),
			want:      "memory integrity",
		},
		{
			reference: ref("Graphics", "Card 4", "Compute Unit"),
			want:      "shader",
		},
		{
			reference: ref("Graphics", "Card 4", "Memory"),
			want:      "vram",
		},
		{
			reference: ref("Graphics", "Card 4", "Interface"),
			want:      "pci express",
		},
		{
			reference: ref("Bench", "Benchmark", "Score"),
			want:      "primes",
		},
		{
			reference: ref("About", "About", "Version"),
			want:      "program",
		},
		{
			reference: ref("User", "User", "User ID (UID)"),
			want:      "sid",
		},
	}
	for _, testCase := range cases {
		value := lookupDetail(testCase.reference, platformLinux)
		description := strings.ToLower(value.Description)
		if !strings.Contains(description, testCase.want) {
			t.Errorf("%s/%s/%s: %q does not mention %q", testCase.reference.Tab, testCase.reference.Section, testCase.reference.Label, value.Description, testCase.want)
		}
		if strings.Contains(description, "value reported by") {
			t.Errorf("%s/%s/%s: generic description", testCase.reference.Tab, testCase.reference.Section, testCase.reference.Label)
		}
	}
}

func TestDetailProvenanceByPlatform(t *testing.T) {
	cases := []struct {
		reference fieldRef
		linux     provenance
		windows   provenance
	}{
		{
			reference: ref("CPU", "Clocks", "Usage"),
			linux:     prov("proc", "/proc/stat"),
			windows:   prov("Win32 API", "GetSystemTimes"),
		},
		{
			reference: ref("Caches", "L1 Cache", "Size"),
			linux:     prov("CPUID 0x4", "cpuid(0x4)"),
			windows:   prov("Win32 API", "GetLogicalProcessorInformationEx"),
		},
		{
			reference: ref("System", "Firmware", "Secure Boot"),
			linux:     prov("efivars", "/sys/firmware/efi/efivars"),
			windows:   prov("Registry", `SYSTEM\CurrentControlSet\Control\SecureBoot\State`),
		},
		{
			reference: ref("Graphics", "Card 0", "Temperature"),
			linux:     prov("sysfs", "/sys/class/hwmon"),
			windows:   prov("unavailable", "—"),
		},
	}
	for _, testCase := range cases {
		linux := lookupDetail(testCase.reference, platformLinux)
		if linux.Source != testCase.linux.Source || linux.ReadPath != testCase.linux.ReadPath {
			t.Errorf("%s/%s/%s: linux = %q/%q, want %q/%q", testCase.reference.Tab, testCase.reference.Section, testCase.reference.Label, linux.Source, linux.ReadPath, testCase.linux.Source, testCase.linux.ReadPath)
		}
		windows := lookupDetail(testCase.reference, platformWindows)
		if windows.Source != testCase.windows.Source || windows.ReadPath != testCase.windows.ReadPath {
			t.Errorf("%s/%s/%s: windows = %q/%q, want %q/%q", testCase.reference.Tab, testCase.reference.Section, testCase.reference.Label, windows.Source, windows.ReadPath, testCase.windows.Source, testCase.windows.ReadPath)
		}
	}
}

func TestDetailWindowsHasNoLinuxPaths(t *testing.T) {
	forbidden := []string{
		"/sys",
		"/proc",
		"/etc",
		"sysfs",
		"hwmon",
		"MSR",
	}
	references := detailReferences()
	for key := range detailLabelProvenance {
		references = append(references, ref(key.Tab, "", key.Label))
	}
	for _, reference := range references {
		value := lookupDetail(reference, platformWindows)
		for _, token := range forbidden {
			if strings.Contains(value.Source, token) {
				t.Errorf("%s/%s/%s: source %q contains %q", reference.Tab, reference.Section, reference.Label, value.Source, token)
			}
			if strings.Contains(value.ReadPath, token) {
				t.Errorf("%s/%s/%s: read path %q contains %q", reference.Tab, reference.Section, reference.Label, value.ReadPath, token)
			}
		}
	}
}

func TestDetailOtherPlatformIsEmpty(t *testing.T) {
	value := lookupDetail(ref("CPU", "Clocks", "Usage"), platformOther)
	if value.Source != "" {
		t.Fatalf("source = %q", value.Source)
	}
	if value.ReadPath != "" {
		t.Fatalf("read path = %q", value.ReadPath)
	}
}

func detailReferences() []fieldRef {
	data := parityData()
	references := make([]fieldRef, 0)
	for _, tab := range data.Tabs {
		for _, frame := range tab.Frames {
			for _, label := range frame.Labels {
				references = append(references, ref(tab.Name, frame.Name, label.Name))
			}
		}
	}
	references = append(references,
		ref("Memory", "Stick 9", "Size"),
		ref("Graphics", "Card 9", "Model"),
		ref("CPU", "#4 E-core", "Cores"),
		ref("CPU", "#1 P-core", "Threads"),
	)
	return references
}
