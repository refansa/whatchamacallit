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

package dmi_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/refansa/whatchamacallit/pkg/dmi"
)

func tableFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "dmi", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func entryPointFixture(major, minor byte) []byte {
	data := make([]byte, 24)
	copy(data[0:5], "_SM3_")
	data[7] = major
	data[8] = minor
	return data
}

func TestReadWithUsesTheHelperOnPermissionDenied(t *testing.T) {
	data := tableFixture(t, "laptop.bin")
	entryPoint := entryPointFixture(3, 2)
	sources := dmi.Sources{
		Direct: func() ([]byte, []byte, error) {
			return nil, nil, fs.ErrPermission
		},
		Helper: func() ([]byte, []byte, error) {
			return entryPoint, data, nil
		},
	}

	table, err := dmi.ReadWith(sources)
	if err != nil {
		t.Fatalf("ReadWith: %v", err)
	}
	if table.Version != "3.2" {
		t.Errorf("version = %q, want 3.2", table.Version)
	}
	if len(table.Structures) == 0 {
		t.Error("no structures parsed")
	}
}

func TestReadWithPrefersTheDirectRead(t *testing.T) {
	data := tableFixture(t, "laptop.bin")
	helperCalled := false
	sources := dmi.Sources{
		Direct: func() ([]byte, []byte, error) {
			return entryPointFixture(3, 1), data, nil
		},
		Helper: func() ([]byte, []byte, error) {
			helperCalled = true
			return nil, nil, errors.New("should not be called")
		},
	}

	if _, err := dmi.ReadWith(sources); err != nil {
		t.Fatalf("ReadWith: %v", err)
	}
	if helperCalled {
		t.Error("helper was called after a successful direct read")
	}
}

func TestReadWithReportsHelperUnavailable(t *testing.T) {
	sources := dmi.Sources{
		Direct: func() ([]byte, []byte, error) {
			return nil, nil, fs.ErrPermission
		},
		Helper: func() ([]byte, []byte, error) {
			return nil, nil, errors.New("dial unix /run/whatchamacallit/helper.sock: no such file or directory")
		},
	}

	_, err := dmi.ReadWith(sources)
	if !errors.Is(err, dmi.ErrHelperUnavailable) {
		t.Fatalf("err = %v, want ErrHelperUnavailable", err)
	}
	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("err = %v, want the permission cause preserved", err)
	}
}

func TestReadWithPropagatesOtherErrors(t *testing.T) {
	helperCalled := false
	sources := dmi.Sources{
		Direct: func() ([]byte, []byte, error) {
			return nil, nil, fs.ErrNotExist
		},
		Helper: func() ([]byte, []byte, error) {
			helperCalled = true
			return nil, nil, nil
		},
	}

	_, err := dmi.ReadWith(sources)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("err = %v, want ErrNotExist", err)
	}
	if helperCalled {
		t.Error("helper was called for a non-permission error")
	}
}
