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

package privilege

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func dmiFixture(t *testing.T, entryPoint, table []byte) string {
	t.Helper()
	dir := t.TempDir()
	if entryPoint != nil {
		if err := os.WriteFile(filepath.Join(dir, dmiEntryFile), entryPoint, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if table != nil {
		if err := os.WriteFile(filepath.Join(dir, dmiTableFile), table, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	previous := dmiTablesDir
	dmiTablesDir = dir + "/"
	t.Cleanup(func() {
		dmiTablesDir = previous
	})
	return dir
}

func TestLinuxBackendReadsDMI(t *testing.T) {
	entryPoint := []byte{
		0x5F,
		0x53,
		0x4D,
		0x5F,
	}
	table := []byte{
		0x00,
		0x01,
		0x02,
	}
	dmiFixture(t, entryPoint, table)

	gotEntry, gotTable, err := LinuxBackend{}.ReadDMI()
	if err != nil {
		t.Fatalf("ReadDMI: %v", err)
	}
	if !bytes.Equal(gotEntry, entryPoint) {
		t.Errorf("entry point = %v, want %v", gotEntry, entryPoint)
	}
	if !bytes.Equal(gotTable, table) {
		t.Errorf("table = %v, want %v", gotTable, table)
	}
}

func TestLinuxBackendRejectsMissingDMI(t *testing.T) {
	dmiFixture(t, nil, []byte{
		0x00,
	})

	_, _, err := LinuxBackend{}.ReadDMI()
	if err == nil || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("err = %v, want a not-exist error", err)
	}
}

func TestLinuxBackendRejectsEmptyDMI(t *testing.T) {
	dmiFixture(t, []byte{}, []byte{
		0x00,
	})

	_, _, err := LinuxBackend{}.ReadDMI()
	if err == nil {
		t.Fatal("expected an error for an empty entry point")
	}
}

func TestLinuxBackendRejectsOversizedTable(t *testing.T) {
	dmiFixture(t, []byte{
		0x00,
	}, make([]byte, maxDMITableSize+1))

	_, _, err := LinuxBackend{}.ReadDMI()
	if !errors.Is(err, errDMITableTooLarge) {
		t.Fatalf("err = %v, want errDMITableTooLarge", err)
	}
}

type stubBackend struct {
	LinuxBackend
}

func TestServerRejectsDMIPathPayload(t *testing.T) {
	backend := stubBackend{}
	for _, payload := range [][]byte{
		[]byte("/etc/shadow"),
		[]byte("../../etc/passwd"),
	} {
		if _, err := execute(backend, opReadDMI, payload); !errors.Is(err, ErrProtocol) {
			t.Errorf("payload %q err = %v, want ErrProtocol", payload, err)
		}
	}
}
