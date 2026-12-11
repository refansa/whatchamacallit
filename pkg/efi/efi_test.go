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

package efi_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/refansa/whatchamacallit/pkg/efi"
)

func fixture(t *testing.T, name string) *os.File {
	t.Helper()
	file, err := os.Open(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		file.Close()
	})
	return file
}

func TestParsePlatformKey(t *testing.T) {
	key, err := efi.Parse(fixture(t, "pk.txt"))
	if err != nil {
		t.Fatalf("Parse returned %v", err)
	}
	if key.Subject != "SMT PK" {
		t.Errorf("subject = %q", key.Subject)
	}
	if key.Issuer != "SMT PK" {
		t.Errorf("issuer = %q", key.Issuer)
	}
	if key.Empty() {
		t.Error("key is empty")
	}
}

func TestParseAbsentPlatformKey(t *testing.T) {
	key, err := efi.Parse(fixture(t, "pk_absent.txt"))
	if err != nil {
		t.Fatalf("Parse returned %v", err)
	}
	if !key.Empty() {
		t.Errorf("key = %+v, want empty", key)
	}
}

func TestParseOnlyOneHalf(t *testing.T) {
	input := strings.NewReader("        Subject:\n            CN=SMT PK\n")
	key, err := efi.Parse(input)
	if err != nil {
		t.Fatalf("Parse returned %v", err)
	}
	if key.Subject != "SMT PK" {
		t.Errorf("subject = %q", key.Subject)
	}
	if key.Issuer != "" {
		t.Errorf("issuer = %q, want empty", key.Issuer)
	}
}

func TestParseKeepsFullDistinguishedName(t *testing.T) {
	input := strings.NewReader("        Issuer:\n            C=US, O=Example Corp, CN=Example PK\n")
	key, err := efi.Parse(input)
	if err != nil {
		t.Fatalf("Parse returned %v", err)
	}
	if key.Issuer != "US, O=Example Corp, CN=Example PK" {
		t.Errorf("issuer = %q", key.Issuer)
	}
}
