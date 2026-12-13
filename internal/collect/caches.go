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

package collect

// Reference documentation:
// https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html
// https://www.amd.com/system/files/TechDocs/24594.pdf

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/format"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/cache"
)

const (
	l1Depth              = 1
	l2Depth              = 2
	l3Depth              = 3
	l4Depth              = 4
	maximumCacheTabDepth = l4Depth
	bytesPerMegabyte     = 1024
)

const (
	defaultMeasureInterval = 2 * time.Second
	cachesSource           = "internal/collect/caches"
)

var errNoBenchmark = errors.New("no benchmark configured")

type cachesState struct {
	mu         sync.Mutex
	test       cache.Test
	running    bool
	generation uint64
	finished   time.Time
	done       chan struct{}
	speeds     []float64
	err        error
}

type Caches struct {
	Read     func() ([]cache.Level, error)
	Bench    func([]cache.Level, cache.Test) ([]float64, error)
	Interval time.Duration
	state    *cachesState
}

func NewCaches() Caches {
	return NewCachesWithTest(cache.Test(0))
}

func NewCachesWithTest(test cache.Test) Caches {
	return Caches{
		Read:     cache.Read,
		Bench:    cache.Measure,
		Interval: defaultMeasureInterval,
		state: &cachesState{
			test: test,
		},
	}
}

func NewCachesWithConfig(cfg *config.Config) Caches {
	test := cache.Test(0)
	if cfg != nil {
		test = cache.Test(cfg.CacheTest)
	}
	return NewCachesWithTest(test)
}

func (c Caches) Name() string {
	return "caches"
}

func (c Caches) Fill(ctx context.Context, d *model.Data) error {
	levels, err := c.Read()
	if err != nil {
		return err
	}
	c.startMeasurement(levels)
	tab := d.Tab("Caches")
	for levelIndex, level := range levels {
		if level.Depth > maximumCacheTabDepth {
			continue
		}
		frame := tab.Frame(cacheFrameName(level))
		frame.Set("Size", model.Known(cacheSize(level)))
		frame.Set("Associativity", model.Known(cacheAssociativity(level.Assoc)))
		frame.Set("Line Size", model.Known(strconv.Itoa(level.LineSize)+" B"))
		frame.Set("Speed", c.speedValue(levelIndex))
	}
	frame := tab.Frame("Test")
	frame.Set("Selected", model.Known(c.currentTest().Label(cache.CurrentFeatures())))
	return nil
}

func (c Caches) Measure(d *model.Data) {
	levels, err := c.Read()
	if err != nil {
		return
	}
	c.startMeasurement(levels)
	c.Wait()
	speeds, measureErr := c.measured()
	if measureErr != nil {
		return
	}
	tab := d.Tab("Caches")
	index := 0
	for levelIndex, level := range levels {
		if level.Depth > maximumCacheTabDepth {
			continue
		}
		if index >= len(tab.Frames) || levelIndex >= len(speeds) {
			break
		}
		tab.Frames[index].Set("Speed", model.Known(format.MBps(speeds[levelIndex])))
		index++
	}
}

func (c Caches) Wait() {
	state := c.state
	if state == nil {
		return
	}
	state.mu.Lock()
	done := state.done
	running := state.running
	state.mu.Unlock()
	if running && done != nil {
		<-done
	}
}

func (c Caches) CycleTest() bool {
	state := c.state
	if state == nil {
		return false
	}
	features := cache.CurrentFeatures()
	state.mu.Lock()
	defer state.mu.Unlock()
	current := int(state.test)
	next := current
	for step := 1; step <= cache.TestCount; step++ {
		candidate := cache.Test((current + step) % cache.TestCount)
		if candidate.Available(features) {
			next = int(candidate)
			break
		}
	}
	if next == current {
		return false
	}
	state.test = cache.Test(next)
	state.generation++
	state.finished = time.Time{}
	state.speeds = nil
	state.err = nil
	return true
}

func (c Caches) currentTest() cache.Test {
	state := c.state
	if state == nil {
		return cache.Test(0)
	}
	state.mu.Lock()
	defer state.mu.Unlock()
	return state.test
}

func (c Caches) interval() time.Duration {
	if c.Interval <= 0 {
		return defaultMeasureInterval
	}
	return c.Interval
}

func (c Caches) startMeasurement(levels []cache.Level) {
	state := c.state
	if state == nil {
		return
	}
	state.mu.Lock()
	due := !state.running && (state.finished.IsZero() || time.Since(state.finished) >= c.interval())
	if !due {
		state.mu.Unlock()
		return
	}
	state.running = true
	state.generation++
	generation := state.generation
	test := state.test
	done := make(chan struct{})
	state.done = done
	state.mu.Unlock()
	go func() {
		var speeds []float64
		var err error
		if c.Bench == nil {
			err = errNoBenchmark
		} else {
			speeds, err = c.Bench(levels, test)
		}
		if err != nil {
			slog.Default().Error("measurement failed", "source", cachesSource, "err", err)
		} else {
			slog.Default().Debug("measured levels", "source", cachesSource, "levels", len(speeds))
		}
		state.mu.Lock()
		state.running = false
		if state.generation == generation {
			state.speeds = speeds
			state.err = err
			state.finished = time.Now()
		}
		state.mu.Unlock()
		close(done)
	}()
}

func (c Caches) measured() ([]float64, error) {
	state := c.state
	if state == nil {
		return nil, errNoBenchmark
	}
	state.mu.Lock()
	defer state.mu.Unlock()
	return state.speeds, state.err
}

func (c Caches) speedValue(index int) model.Value {
	state := c.state
	if state == nil {
		return model.Unknown("measuring")
	}
	state.mu.Lock()
	defer state.mu.Unlock()
	if state.err != nil {
		return model.Unknown(state.err.Error())
	}
	if index >= len(state.speeds) || state.speeds[index] <= 0 {
		return model.Unknown("measuring")
	}
	return model.Known(format.MBps(state.speeds[index]))
}

func cacheFrameName(level cache.Level) string {
	switch level.Depth {
	case l1Depth:
		if level.Kind == cache.Instruction {
			return "L1 Instruction"
		}
		return "L1 Data"
	case l2Depth:
		return "L2"
	case l3Depth:
		return "L3"
	default:
		return "L4"
	}
}

func cacheSize(level cache.Level) string {
	size := strconv.Itoa(level.SizeKB) + " KB"
	if level.Depth >= l3Depth {
		size = strconv.FormatFloat(float64(level.SizeKB)/bytesPerMegabyte, 'f', -1, 64) + " MB"
	}
	if level.Instances > 1 {
		return strconv.Itoa(level.Instances) + " x " + size
	}
	return size
}

func cacheAssociativity(associativity int) string {
	if associativity < 1 {
		return "fully associative"
	}
	return strconv.Itoa(associativity) + "-way"
}
