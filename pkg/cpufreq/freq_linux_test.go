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

//go:build linux

package cpufreq

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func writeFrequency(t *testing.T, root string, core int, name, value string) {
	t.Helper()
	dir := filepath.Join(root, "cpu"+strconv.Itoa(core), "cpufreq")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(value+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReaderCurrentAndMinMax(t *testing.T) {
	root := t.TempDir()
	writeFrequency(t, root, 0, scalingFrequency, "3000000")
	writeFrequency(t, root, 0, minimumFrequency, "400000")
	writeFrequency(t, root, 0, maximumFrequency, "4200000")
	writeFrequency(t, root, 1, scalingFrequency, "1900000")
	writeFrequency(t, root, 1, minimumFrequency, "800000")
	writeFrequency(t, root, 1, maximumFrequency, "3000000")

	reader := Reader{
		Root: root,
	}
	current, detail, err := reader.Current(1)
	if err != nil {
		t.Fatalf("Current returned %v", err)
	}
	if current != 1900 {
		t.Errorf("current = %f", current)
	}
	if detail != "" {
		t.Errorf("detail = %q", detail)
	}
	minimum, maximum, err := reader.MinMax(1)
	if err != nil {
		t.Fatalf("MinMax returned %v", err)
	}
	if minimum != 800 || maximum != 3000 {
		t.Errorf("range = %f-%f", minimum, maximum)
	}
}

func TestReaderVcgencmdFallback(t *testing.T) {
	reader := Reader{
		Root: t.TempDir(),
		Vcgencmd: func() (string, error) {
			return "frequency(48)=1900000000\n", nil
		},
	}
	current, detail, err := reader.Current(0)
	if err != nil {
		t.Fatalf("Current returned %v", err)
	}
	if current != 1900 {
		t.Errorf("current = %f", current)
	}
	if detail != vcgencmdDetail {
		t.Errorf("detail = %q", detail)
	}
}

func TestReaderMissing(t *testing.T) {
	reader := Reader{
		Root: t.TempDir(),
	}
	if _, _, err := reader.Current(0); err == nil {
		t.Error("expected an error")
	}
	if _, _, err := reader.MinMax(0); err == nil {
		t.Error("expected an error")
	}
}

func TestParseVcgencmd(t *testing.T) {
	value, err := parseVcgencmd("frequency(48)=1500000000")
	if err != nil {
		t.Fatalf("parseVcgencmd returned %v", err)
	}
	if value != 1500 {
		t.Errorf("value = %f", value)
	}
}
