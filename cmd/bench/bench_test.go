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
	"strconv"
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
	command.Flags().Int("bench-threads", bench.DefaultThreads(), "benchmark worker threads")
	command.Flags().Int("bench-duration", bench.MinimumDurationMinutes, "benchmark duration in minutes")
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

func TestResolveParametersFlagOverridesConfig(t *testing.T) {
	cfg := config.Default()
	cfg.BenchThreads = 1
	cfg.BenchDuration = 5
	flagThreads := bench.DefaultThreads()
	command := modeCommand(t,
		"--bench-threads", strconv.Itoa(flagThreads),
		"--bench-duration", "2",
	)
	warnings, err := resolveParameters(&cfg, command)
	if err != nil {
		t.Fatalf("resolveParameters: %v", err)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v", warnings)
	}
	if cfg.BenchThreads != flagThreads {
		t.Errorf("threads = %d, want %d", cfg.BenchThreads, flagThreads)
	}
	if cfg.BenchDuration != 2 {
		t.Errorf("duration = %d, want 2", cfg.BenchDuration)
	}
}

func TestResolveParametersKeepsConfigWithoutFlags(t *testing.T) {
	cfg := config.Default()
	cfg.BenchThreads = 1
	cfg.BenchDuration = 7
	warnings, err := resolveParameters(&cfg, modeCommand(t))
	if err != nil {
		t.Fatalf("resolveParameters: %v", err)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v", warnings)
	}
	if cfg.BenchThreads != 1 || cfg.BenchDuration != 7 {
		t.Errorf("parameters changed: %+v", cfg)
	}
}

func TestResolveParametersResetsOutOfRangeFlags(t *testing.T) {
	cfg := config.Default()
	command := modeCommand(t,
		"--bench-threads", "0",
		"--bench-duration", "0",
	)
	warnings, err := resolveParameters(&cfg, command)
	if err != nil {
		t.Fatalf("resolveParameters: %v", err)
	}
	if len(warnings) != 2 {
		t.Errorf("warnings = %v, want two", warnings)
	}
	if cfg.BenchThreads != bench.MinimumThreads || cfg.BenchDuration != bench.MinimumDurationMinutes {
		t.Errorf("parameters = %+v, want the minimums", cfg)
	}
}
