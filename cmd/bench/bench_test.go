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

package bench

import (
	"testing"

	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/pkg/bench"
	"github.com/spf13/cobra"
)

func modeCommand(t *testing.T, args ...string) *cobra.Command {
	t.Helper()
	command := &cobra.Command{
		Use: "bench",
	}
	command.Flags().String("bench-mode", "", "benchmark mode: fast or slow")
	if err := command.ParseFlags(args); err != nil {
		t.Fatal(err)
	}
	return command
}

func TestResolveModeFromConfig(t *testing.T) {
	cfg := config.Default()
	cfg.BenchMode = bench.Slow
	mode, err := resolveMode(&cfg, modeCommand(t))
	if err != nil {
		t.Fatalf("resolveMode: %v", err)
	}
	if mode != bench.Slow {
		t.Errorf("mode = %v, want Slow", mode)
	}
}

func TestResolveModeDefaultsToFast(t *testing.T) {
	mode, err := resolveMode(&config.Config{}, modeCommand(t))
	if err != nil {
		t.Fatalf("resolveMode: %v", err)
	}
	if mode != bench.Slow {
		t.Errorf("mode = %v, want the zero-value config mode", mode)
	}
	cfg := config.Default()
	mode, err = resolveMode(&cfg, modeCommand(t))
	if err != nil {
		t.Fatalf("resolveMode: %v", err)
	}
	if mode != bench.Fast {
		t.Errorf("mode = %v, want Fast", mode)
	}
}

func TestResolveModeFromFlag(t *testing.T) {
	cfg := config.Default()
	mode, err := resolveMode(&cfg, modeCommand(t, "--bench-mode", "slow"))
	if err != nil {
		t.Fatalf("resolveMode: %v", err)
	}
	if mode != bench.Slow {
		t.Errorf("mode = %v, want Slow", mode)
	}
}

func TestResolveModeRejectsUnknown(t *testing.T) {
	cfg := config.Default()
	if _, err := resolveMode(&cfg, modeCommand(t, "--bench-mode", "turbo")); err == nil {
		t.Fatal("expected an error")
	}
}
