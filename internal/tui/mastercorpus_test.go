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
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/refansa/whatchamacallit/internal/model"
)

const (
	masterCorpusRoot     = "testdata/master-detail"
	masterCorpusManifest = "manifest.txt"
)

var masterCorpusClock = time.Date(2026, 12, 11, 12, 34, 56, 0, time.UTC)

func masterCaseContent(width, height int, tab, state string, target platform) string {
	m := newModel(parityData(), masterCollectors(), model.Selection{}, time.Minute)
	m.platform = target
	m.width = width
	m.height = height
	m.now = func() time.Time {
		return masterCorpusClock
	}
	m.SetTab(tab)
	layout := layoutShell(width, height)
	m.ensureMasterTable(&layout)
	m.detailVisible = true
	m.detailOverlay = false
	m.showHelp = false
	switch state {
	case "normal":
	case "detail":
		m.masterTable.move(1)
		if !layout.DetailVisible {
			m.detailOverlay = true
		}
	case "help":
		m.showHelp = true
	case "hidden":
		m.detailVisible = false
	case "overlay":
		m.detailOverlay = true
	}
	return cleanParity(m.masterDetailView())
}

func TestMasterCorpusPresent(t *testing.T) {
	checkCorpusPresent(t, masterCorpusRoot)
	checkCorpusPresent(t, windowsCorpusRoot)
}

func checkCorpusPresent(t *testing.T, root string) {
	t.Helper()
	path := filepath.Join(root, masterCorpusManifest)
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	count := 0
	for scanner.Scan() {
		name := strings.TrimSpace(scanner.Text())
		if name == "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		count++
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Fatalf("%s: manifest is empty", root)
	}
}

func TestMasterCorpus(t *testing.T) {
	runCorpusManifest(t, masterCorpusRoot, platformLinux)
}

func runCorpusManifest(t *testing.T, root string, target platform) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, masterCorpusManifest))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		runCorpusCase(t, root, name, target)
	}
}

func runCorpusCase(t *testing.T, root, name string, target platform) {
	t.Helper()
	parts := strings.Split(name, "/")
	if len(parts) != 2 {
		t.Fatalf("invalid case %q", name)
	}
	width, height := parseParitySize(t, parts[0])
	file := strings.TrimSuffix(parts[1], paritySuffix)
	stateIndex := strings.LastIndex(file, paritySeparator)
	if stateIndex < 0 {
		t.Fatalf("invalid case file %q", file)
	}
	tabName, ok := tabBySlug[file[:stateIndex]]
	if !ok {
		t.Fatalf("unknown tab in %q", file)
	}
	state := file[stateIndex+1:]
	want, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		t.Fatal(err)
	}
	got := masterCaseContent(width, height, tabName, state, target)
	wantText := strings.TrimRight(string(want), "\n")
	gotLines := strings.Split(got, "\n")
	wantLines := strings.Split(wantText, "\n")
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
