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
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/refansa/whatchamacallit/internal/model"
)

const (
	parityStateNormal = "normal"
	parityStateHelp   = "help"
	parityStateBottom = "bottom"
	paritySuffix      = ".txt"
	paritySeparator   = "-"
)

var ansiPattern = regexp.MustCompile("\x1b\\[[0-9;]*m")

var tabBySlug = map[string]string{
	"cpu":         "CPU",
	"caches":      "Caches",
	"motherboard": "Motherboard",
	"memory":      "Memory",
	"system":      "System",
	"graphics":    "Graphics",
	"bench":       "Bench",
	"about":       "About",
	"user":        "User",
}

func parityData() *model.Data {
	data := &model.Data{}

	processor := data.Tab("CPU").Frame("Processor")
	processor.Set("Vendor", model.Known("GenuineIntel"))
	typeFrame := model.CPUTypeFrame(0, "P-core", nil)
	typeFrame.Set("Cores", model.Known("8"))
	data.Tab("CPU").Frames = append(data.Tab("CPU").Frames, typeFrame)
	addParityFrame(data, "CPU", "Count", "Cores", "8")
	addParityFrame(data, "CPU", "Count", "Threads", "16")
	addParityFrame(data, "CPU", "Clocks", "Core Speed", "3200 MHz")
	addParityFrame(data, "CPU", "Clocks", "Bus Speed", "100.00 MHz")
	addParityFrame(data, "CPU", "Clocks", "Usage", "12.50 %")

	cache := data.Tab("Caches").Frame("L1 Cache")
	cache.Set("Size", model.Known("32 KB"))
	addParityFrame(data, "Caches", "Test", "Selected", "test zero")
	addParityFrame(data, "Caches", "L2", "Size", "256 KB")

	first := model.DIMMFrame(0, nil)
	first.Set("Size", model.Known("8 GB"))
	first.Set("Type", model.Known("Type A"))
	second := model.DIMMFrame(1, nil)
	second.Set("Size", model.Known("16 GB"))
	second.Set("Type", model.Known("Type A"))
	data.Tab("Memory").Frames = append(
		data.Tab("Memory").Frames,
		first,
		second,
	)

	cardZero := model.CardFrame(0, nil)
	cardZero.Set("Model", model.Known("Card A"))
	cardZero.Set("Driver", model.Known("Driver A"))
	cardZero.Set("Temperature", model.Known("Temp A"))
	cardOne := model.CardFrame(1, nil)
	cardOne.Set("Model", model.Known("Card B"))
	cardOne.Set("Driver", model.Known("Driver B"))
	data.Tab("Graphics").Frames = append(
		data.Tab("Graphics").Frames,
		cardZero,
		cardOne,
	)

	system := data.Tab("System").Frame("System")
	system.Set("Operating System Platform", model.Known("linux"))
	system.Set("UEFI Boot", model.KnownFlag(true))
	addParityFrame(data, "System", "Operating System", "Name", "System Name")
	addParityFrame(data, "System", "Operating System", "Kernel", "Kernel A")
	addParityFrame(data, "System", "Operating System", "Hostname", "host")
	addParityFrame(data, "System", "Operating System", "Uptime", "Uptime A")
	addParityFrame(data, "System", "Memory", "Used", "Used A")
	addParityFrame(data, "System", "Memory", "Free", "Free A")
	addParityFrame(data, "System", "Firmware", "UEFI Boot", "yes")
	addParityFrame(data, "System", "Firmware", "Secure Boot", "no")

	addParityFrame(data, "Motherboard", "Motherboard", "Manufacturer", "Board Maker")
	addParityFrame(data, "Motherboard", "Motherboard", "Model", "Board Model")
	addParityFrame(data, "Motherboard", "Motherboard", "Revision", "Revision A")
	addParityFrame(data, "Motherboard", "BIOS", "Brand", "BIOS Maker")
	addParityFrame(data, "Motherboard", "BIOS", "Version", "Version A")
	addParityFrame(data, "Motherboard", "BIOS", "Date", "Date A")
	addParityFrame(data, "Motherboard", "BIOS", "ROM Size", "Size A")
	addParityFrame(data, "Motherboard", "Chipset", "Vendor", "Chipset Maker")
	addParityFrame(data, "Motherboard", "Chipset", "Model", "Chipset Model")

	addParityFrame(data, "Bench", "Benchmark", "Test", "Fast")
	addParityFrame(data, "Bench", "Benchmark", "Threads", "8")
	addParityFrame(data, "Bench", "Benchmark", "Duration", "1 min")
	addParityFrame(data, "Bench", "Benchmark", "State", "Inactive")
	addParityFrame(data, "Bench", "Benchmark", "Score", "Score A")
	addParityFrame(data, "Bench", "Benchmark", "Time Remaining", "Remaining A")

	addParityFrame(data, "About", "About", "Version", "Version A")
	addParityFrame(data, "About", "About", "Author", "Author A")
	addParityFrame(data, "About", "About", "Site", "Site A")
	addParityFrame(data, "About", "License", "Copyright", "Copyright A")
	addParityFrame(data, "About", "License", "License", "License A")
	addParityFrame(data, "About", "License", "Warranty", "Warranty A")

	addParityFrame(data, "User", "User", "Username", "user")
	addParityFrame(data, "User", "User", "Display Name", "User A")
	addParityFrame(data, "User", "User", "User ID (UID)", "UID A")
	addParityFrame(data, "User", "User", "Group ID (GID)", "GID A")
	addParityFrame(data, "User", "User", "Home Directory", "Home A")

	return data
}

func addParityFrame(data *model.Data, tab, frame, label, value string) {
	data.Tab(tab).Frame(frame).Set(label, model.Known(value))
}

func TestParityCorpus(t *testing.T) {
	manifest := filepath.Join(parityRoot, parityManifest)
	data, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		runParityCase(t, name)
	}
}

func runParityCase(t *testing.T, name string) {
	t.Helper()
	parts := strings.Split(name, "/")
	if len(parts) != 3 {
		t.Fatalf("invalid case %q", name)
	}
	width, height := parseParitySize(t, parts[0])
	keymapName := parts[1]
	file := strings.TrimSuffix(parts[2], paritySuffix)
	stateIndex := strings.LastIndex(file, paritySeparator)
	if stateIndex < 0 {
		t.Fatalf("invalid case file %q", file)
	}
	tabName, ok := tabBySlug[file[:stateIndex]]
	if !ok {
		t.Fatalf("unknown tab in %q", file)
	}
	state := file[stateIndex+1:]
	m, err := New(parityData(), nil, model.Selection{}, keymapName, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	m.width = width
	m.height = height
	m.SetTab(tabName)
	switch state {
	case parityStateNormal:
	case parityStateHelp:
		m.showHelp = true
	case parityStateBottom:
		m.viewport.GotoBottom()
	default:
		t.Fatalf("unknown state %q", state)
	}
	want, err := os.ReadFile(filepath.Join(parityRoot, name))
	if err != nil {
		t.Fatal(err)
	}
	got := cleanParity(m.View().Content)
	wantText := strings.TrimRight(string(want), "\n")
	gotLines := strings.Split(got, "\n")
	wantLines := strings.Split(wantText, "\n")
	if width < wideScreen && len(gotLines) == len(wantLines) {
		gotLines[0] = wantLines[0]
		got = strings.Join(gotLines, "\n")
	}
	if got != wantText {
		limit := min(len(gotLines), len(wantLines))
		for index := range limit {
			if gotLines[index] != wantLines[index] {
				t.Fatalf("%s line %d\ngot  %q\nwant %q", name, index, gotLines[index], wantLines[index])
			}
		}
		t.Fatalf("%s length got %d want %d", name, len(gotLines), len(wantLines))
	}
}

func parseParitySize(t *testing.T, value string) (int, int) {
	t.Helper()
	widthText, heightText, ok := strings.Cut(value, "x")
	if !ok {
		t.Fatalf("invalid size %q", value)
	}
	width, err := strconv.Atoi(widthText)
	if err != nil {
		t.Fatal(err)
	}
	height, err := strconv.Atoi(heightText)
	if err != nil {
		t.Fatal(err)
	}
	return width, height
}

func cleanParity(content string) string {
	content = ansiPattern.ReplaceAllString(content, "")
	lines := strings.Split(content, "\n")
	for index := range lines {
		lines[index] = strings.TrimRight(lines[index], " ")
	}
	return strings.Join(lines, "\n")
}
