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
	"strings"
	"sync"
	"sync/atomic"
)

const (
	firstCandidate = 2
	progressBatch  = 4096
	minimumThreads = 1
)

type Mode int

const (
	Slow Mode = iota
	Fast
)

var modeNames = [...]string{
	Slow: "Slow",
	Fast: "Fast",
}

func (m Mode) String() string {
	switch m {
	case Slow, Fast:
		return modeNames[m]
	default:
		return modeNames[Slow]
	}
}

var ErrMode = errors.New("unknown benchmark mode, use fast or slow")

func ParseMode(text string) (Mode, error) {
	switch {
	case strings.EqualFold(text, modeNames[Fast]):
		return Fast, nil
	case strings.EqualFold(text, modeNames[Slow]):
		return Slow, nil
	default:
		return Fast, ErrMode
	}
}

type Config struct {
	Mode     Mode
	Threads  int
	Limit    uint64
	Stop     func() bool
	Progress *atomic.Uint64
}

func Run(cfg Config) uint64 {
	progress := cfg.Progress
	if progress == nil {
		progress = &atomic.Uint64{}
	}
	threads := cfg.Threads
	if threads < minimumThreads {
		threads = minimumThreads
	}
	var next atomic.Uint64
	next.Store(firstCandidate - 1)
	var group sync.WaitGroup
	for worker := 0; worker < threads; worker++ {
		group.Add(1)
		go func() {
			defer group.Done()
			runWorker(cfg, &next, progress)
		}()
	}
	group.Wait()
	return progress.Load()
}

func runWorker(cfg Config, next *atomic.Uint64, progress *atomic.Uint64) {
	local := uint64(0)
	tested := 0
	for cfg.Stop == nil || !cfg.Stop() {
		candidate := next.Add(1)
		if cfg.Limit > 0 && candidate > cfg.Limit {
			break
		}
		if prime(candidate, cfg.Mode) {
			local++
		}
		tested++
		if tested == progressBatch {
			progress.Add(local)
			local = 0
			tested = 0
		}
	}
	progress.Add(local)
}

func prime(candidate uint64, mode Mode) bool {
	if mode == Slow {
		return primeSlow(candidate)
	}
	return primeFast(candidate)
}

func primeSlow(candidate uint64) bool {
	if candidate < firstCandidate {
		return false
	}
	for divisor := uint64(firstCandidate); divisor < candidate; divisor++ {
		if candidate%divisor == 0 {
			return false
		}
	}
	return true
}

func primeFast(candidate uint64) bool {
	if candidate < firstCandidate {
		return false
	}
	if candidate%2 == 0 {
		return candidate == firstCandidate
	}
	for divisor := uint64(3); divisor*divisor <= candidate; divisor += 2 {
		if candidate%divisor == 0 {
			return false
		}
	}
	return true
}
