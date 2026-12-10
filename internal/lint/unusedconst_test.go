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

package lint

import (
	"os"
	"path/filepath"
	"testing"
)

const repoRoot = "../.."

func writePackage(t *testing.T, dir, name, source string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestFindUnusedGroupedConstants(t *testing.T) {
	dir := t.TempDir()
	writePackage(t, dir, "probe.go", `package probe

const (
	usedInGroup   = 1
	unusedInGroup = 2
)

const standaloneUnused = 3

const ExportedUnused = 4

func Use() int {
	return usedInGroup
}
`)
	writePackage(t, dir, "probe_test.go", `package probe

const usedOnlyInTest = 5

func useTestConstant() int {
	return usedOnlyInTest
}
`)

	findings, err := findUnusedConstants(dir)
	if err != nil {
		t.Fatalf("findUnusedConstants: %v", err)
	}
	want := map[string]bool{
		filepath.Join(dir, "unusedInGroup"):    true,
		filepath.Join(dir, "standaloneUnused"): true,
	}
	if len(findings) != len(want) {
		t.Fatalf("findings = %v", findings)
	}
	for _, finding := range findings {
		if !want[finding] {
			t.Errorf("unexpected finding %q", finding)
		}
	}
}

func TestRepositoryHasNoUnusedConstants(t *testing.T) {
	findings, err := findUnusedConstants(repoRoot)
	if err != nil {
		t.Fatalf("findUnusedConstants: %v", err)
	}
	for _, finding := range findings {
		t.Errorf("unused constant: %s", finding)
	}
}
