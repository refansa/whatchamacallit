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

package dmi

import (
	"os"
	"path/filepath"
	"testing"
)

func tableDir(t *testing.T, files map[string][]byte) string {
	t.Helper()
	dir := t.TempDir() + "/"
	for name, data := range files {
		if err := os.WriteFile(dir+name, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestReadTablesFromWithoutEntryPoint(t *testing.T) {
	dir := tableDir(t, map[string][]byte{
		structureFile: []byte("table"),
	})

	entryPoint, data, err := readTablesFrom(dir)
	if err != nil {
		t.Fatalf("readTablesFrom: %v", err)
	}
	if entryPoint != nil {
		t.Errorf("entry point = %v, want nil", entryPoint)
	}
	if string(data) != "table" {
		t.Errorf("data = %q", data)
	}
}

func TestReadTablesFromWithEntryPoint(t *testing.T) {
	dir := tableDir(t, map[string][]byte{
		structureFile:  []byte("table"),
		entryPointFile: []byte("entry"),
	})

	entryPoint, data, err := readTablesFrom(dir)
	if err != nil {
		t.Fatalf("readTablesFrom: %v", err)
	}
	if string(entryPoint) != "entry" || string(data) != "table" {
		t.Errorf("entry point = %q, data = %q", entryPoint, data)
	}
}

func TestReadTablesFromMissingTable(t *testing.T) {
	dir := tableDir(t, map[string][]byte{})

	if _, _, err := readTablesFrom(dir); err == nil {
		t.Fatal("expected an error without a table file")
	}
}

func TestParseTableWithoutEntryPoint(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "dmi", "laptop.bin"))
	if err != nil {
		t.Fatal(err)
	}
	table, err := parseTable(nil, data)
	if err != nil {
		t.Fatalf("parseTable: %v", err)
	}
	if table.Version != "" {
		t.Errorf("version = %q, want empty", table.Version)
	}
}
