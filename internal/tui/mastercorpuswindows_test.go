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
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	windowsCorpusRoot     = "testdata/master-detail-windows"
	windowsCorpusManifest = "manifest.txt"
)

var windowsCorpusForbidden = []string{
	"/sys",
	"/proc",
	"/etc",
	"sysfs",
	"hwmon",
	"MSR",
}

func TestMasterWindowsCorpus(t *testing.T) {
	runCorpusManifest(t, windowsCorpusRoot, platformWindows)
}

func TestWindowsCorpusHasNoLinuxPaths(t *testing.T) {
	err := filepath.WalkDir(windowsCorpusRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || entry.Name() == windowsCorpusManifest {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(data)
		for _, forbidden := range windowsCorpusForbidden {
			if strings.Contains(text, forbidden) {
				t.Errorf("%s: contains %q", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
