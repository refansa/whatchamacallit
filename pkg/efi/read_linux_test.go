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

package efi_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/refansa/whatchamacallit/pkg/efi"
)

func runnerFixture(t *testing.T) []byte {
	t.Helper()
	output, err := os.ReadFile(filepath.Join("testdata", "pk.txt"))
	if err != nil {
		t.Fatal(err)
	}
	return output
}

func TestRunnerReadsPlatformKey(t *testing.T) {
	output := runnerFixture(t)
	runner := efi.Runner{
		Run: func(_ context.Context, name string, args ...string) ([]byte, error) {
			if name != "efi-readvar" {
				t.Errorf("tool = %q", name)
			}
			if len(args) != 2 || args[0] != "-v" || args[1] != "PK" {
				t.Errorf("args = %v", args)
			}
			return output, nil
		},
		Timeout: time.Second,
	}

	key, err := runner.Key(context.Background())
	if err != nil {
		t.Fatalf("Key returned %v", err)
	}
	if key.Subject != "SMT PK" || key.Issuer != "SMT PK" {
		t.Errorf("key = %+v", key)
	}
}

func TestRunnerMissingTool(t *testing.T) {
	runner := efi.Runner{
		Run: func(context.Context, string, ...string) ([]byte, error) {
			return nil, &exec.Error{
				Name: "efi-readvar",
				Err:  exec.ErrNotFound,
			}
		},
	}

	_, err := runner.Key(context.Background())
	if !errors.Is(err, efi.ErrToolUnavailable) {
		t.Fatalf("err = %v, want ErrToolUnavailable", err)
	}
}

func TestRunnerCommandFailure(t *testing.T) {
	runner := efi.Runner{
		Run: func(context.Context, string, ...string) ([]byte, error) {
			return nil, errors.New("exit status 1")
		},
	}

	_, err := runner.Key(context.Background())
	if err == nil {
		t.Fatal("expected an error")
	}
	if errors.Is(err, efi.ErrToolUnavailable) {
		t.Fatalf("err = %v, want a command failure", err)
	}
}

func TestRunnerAbsentPlatformKey(t *testing.T) {
	runner := efi.Runner{
		Run: func(context.Context, string, ...string) ([]byte, error) {
			return []byte("Variable PK has no entries\n"), nil
		},
	}

	key, err := runner.Key(context.Background())
	if err != nil {
		t.Fatalf("Key returned %v", err)
	}
	if !key.Empty() {
		t.Errorf("key = %+v, want empty", key)
	}
}
