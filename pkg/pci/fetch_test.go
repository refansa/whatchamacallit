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

package pci

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	testETag         = `"abc123"`
	testTableVersion = "1999.01.01"
	testTable        = "#\n#\tVersion: 1999.01.01\n#\tDate:    1999-01-01 00:00:00\n#\n1234  Test Vendor\n\t5678  Test Device\n"
	testVendor       = 0x1234
	testVendorName   = "Test Vendor"
)

func serveTable(t *testing.T, body string, status int) (*httptest.Server, *string) {
	t.Helper()
	seen := new(string)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		*seen = request.Header.Get(headerIfNoneMatch)
		writer.Header().Set(headerETag, testETag)
		writer.Header().Set(headerLastModified, "Thu, 01 Jan 1999 00:00:00 GMT")
		writer.WriteHeader(status)
		if status == http.StatusOK {
			writer.Write([]byte(body))
		}
	}))
	t.Cleanup(server.Close)
	previous := fetchEndpoint
	fetchEndpoint = server.URL
	t.Cleanup(func() { fetchEndpoint = previous })
	return server, seen
}

func TestFetchWritesCache(t *testing.T) {
	_, _ = serveTable(t, testTable, http.StatusOK)
	dir := t.TempDir()
	result, err := Fetch(context.Background(), DefaultClient(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if result.Version != testTableVersion {
		t.Fatalf("version = %q", result.Version)
	}
	if result.NotModified {
		t.Fatal("first fetch should not be a 304")
	}
	data, err := os.ReadFile(filepath.Join(dir, tableFileName))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != testTable {
		t.Fatalf("table = %q", data)
	}
	meta, err := readMeta(dir)
	if err != nil {
		t.Fatal(err)
	}
	if meta.ETag != testETag || meta.Version != testTableVersion {
		t.Fatalf("meta = %+v", meta)
	}
}

func TestFetchHonoursValidators(t *testing.T) {
	_, _ = serveTable(t, testTable, http.StatusOK)
	dir := t.TempDir()
	if _, err := Fetch(context.Background(), DefaultClient(), dir); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(dir, tableFileName))
	if err != nil {
		t.Fatal(err)
	}
	firstMeta, err := readMeta(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, seen := serveTable(t, "", http.StatusNotModified)
	result, err := Fetch(context.Background(), DefaultClient(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if *seen != testETag {
		t.Fatalf("conditional header = %q", *seen)
	}
	if !result.NotModified {
		t.Fatal("expected a 304 result")
	}
	after, err := os.ReadFile(filepath.Join(dir, tableFileName))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("table changed on a 304")
	}
	secondMeta, err := readMeta(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !secondMeta.FetchedAt.After(firstMeta.FetchedAt) && !secondMeta.FetchedAt.Equal(firstMeta.FetchedAt) {
		t.Fatalf("fetched_at went backwards: %s then %s", firstMeta.FetchedAt, secondMeta.FetchedAt)
	}
}

func TestFetchRejectsOversizedBody(t *testing.T) {
	oversized := strings.Repeat("#", maxTableSize+2)
	_, _ = serveTable(t, oversized, http.StatusOK)
	dir := t.TempDir()
	if _, err := Fetch(context.Background(), DefaultClient(), dir); err == nil {
		t.Fatal("expected an error")
	}
	if _, err := os.Stat(filepath.Join(dir, tableFileName)); !os.IsNotExist(err) {
		t.Fatalf("table written despite the cap: %v", err)
	}
}

func TestFetchKeepsPreviousTableOnError(t *testing.T) {
	_, _ = serveTable(t, testTable, http.StatusOK)
	dir := t.TempDir()
	if _, err := Fetch(context.Background(), DefaultClient(), dir); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(dir, tableFileName))
	if err != nil {
		t.Fatal(err)
	}
	serveTable(t, "", http.StatusInternalServerError)
	if _, err := Fetch(context.Background(), DefaultClient(), dir); err == nil {
		t.Fatal("expected an error")
	}
	after, err := os.ReadFile(filepath.Join(dir, tableFileName))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("previous table was overwritten")
	}
}

func TestSystemNamesPrefersCache(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, tableFileName), []byte(testTable), tableFileMode); err != nil {
		t.Fatal(err)
	}
	restore := useCacheDir(dir)
	defer restore()
	names, err := SystemNames()
	if err != nil {
		t.Fatal(err)
	}
	if vendor, ok := names.Vendor(testVendor); !ok || vendor != testVendorName {
		t.Fatalf("vendor = %q/%v", vendor, ok)
	}
	info, err := Active()
	if err != nil {
		t.Fatal(err)
	}
	if info.Source != sourceCached || info.Version != testTableVersion {
		t.Fatalf("info = %+v", info)
	}
}

func TestSystemNamesFallsBackToEmbedded(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, tableFileName), []byte("not a table\n"), tableFileMode); err != nil {
		t.Fatal(err)
	}
	restore := useCacheDir(dir)
	defer restore()
	names, err := SystemNames()
	if err != nil {
		t.Fatal(err)
	}
	if vendor, ok := names.Vendor(knownVendor); !ok || vendor != knownVendorName {
		t.Fatalf("vendor = %q/%v", vendor, ok)
	}
}

func useCacheDir(dir string) func() {
	previous := cacheDirFunc
	cacheDirFunc = func() (string, error) {
		return dir, nil
	}
	resetActive()
	return func() {
		cacheDirFunc = previous
		resetActive()
	}
}
