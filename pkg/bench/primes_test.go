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
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

var errTestAffinity = errors.New("test affinity failure")

func TestRunReportsAffinityErrors(t *testing.T) {
	original := pin
	pin = func(int) error {
		return errTestAffinity
	}
	defer func() {
		pin = original
	}()
	var mutex sync.Mutex
	reported := 0
	cfg := Config{
		Mode:    Fast,
		Threads: 4,
		Limit:   1000,
		AffinityError: func(worker int, err error) {
			if !errors.Is(err, errTestAffinity) {
				t.Errorf("worker %d error = %v", worker, err)
			}
			mutex.Lock()
			reported++
			mutex.Unlock()
		},
	}
	if count := Run(cfg); count == 0 {
		t.Log("empty run")
	}
	if reported != cfg.Threads {
		t.Fatalf("reported = %d, want %d", reported, cfg.Threads)
	}
}

func TestRunFastModeIsDeterministic(t *testing.T) {
	cfg := Config{
		Mode:    Fast,
		Threads: 4,
		Limit:   200000,
	}
	first := Run(cfg)
	second := Run(cfg)
	if first != second {
		t.Fatalf("counts differ: %d and %d", first, second)
	}
	if first != 17984 {
		t.Errorf("count = %d, want 17984", first)
	}
}

func TestRunSlowMode(t *testing.T) {
	count := Run(Config{
		Mode:    Slow,
		Threads: 1,
		Limit:   1000,
	})
	if count != 168 {
		t.Errorf("count = %d, want 168", count)
	}
}

func TestRunReportsProgress(t *testing.T) {
	progress := &atomic.Uint64{}
	count := Run(Config{
		Mode:     Fast,
		Threads:  2,
		Limit:    10000,
		Progress: progress,
	})
	if count == 0 || progress.Load() != count {
		t.Errorf("count = %d, progress = %d", count, progress.Load())
	}
}

func TestRunStopsEarly(t *testing.T) {
	stopped := false
	count := Run(Config{
		Mode:    Fast,
		Threads: 2,
		Stop: func() bool {
			stopped = true
			return true
		},
	})
	if count != 0 || !stopped {
		t.Errorf("count = %d, stopped = %v", count, stopped)
	}
}
