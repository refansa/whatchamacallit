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

package collect_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/format"
	"github.com/refansa/whatchamacallit/internal/logging"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/cache"
)

var errTestBench = errors.New("bench exploded")

func TestCachesLogsMeasurementFailure(t *testing.T) {
	previous := slog.Default()
	var out bytes.Buffer
	slog.SetDefault(logging.New(slog.LevelDebug, &out, nil))
	defer slog.SetDefault(previous)
	c := collect.NewCaches()
	c.Bench = func([]cache.Level, cache.Test) ([]float64, error) {
		return nil, errTestBench
	}
	c.Measure(&model.Data{})
	line := out.String()
	if !strings.Contains(line, "source=internal/collect/caches") {
		t.Fatalf("source missing: %q", line)
	}
	if !strings.Contains(line, `msg="measurement failed"`) {
		t.Fatalf("failure text missing: %q", line)
	}
	if !strings.Contains(line, "err=") {
		t.Fatalf("error attribute missing: %q", line)
	}
}

func stubBench(speeds ...float64) func([]cache.Level, cache.Test) ([]float64, error) {
	return func(levels []cache.Level, _ cache.Test) ([]float64, error) {
		values := make([]float64, len(levels))
		for index := range values {
			if index < len(speeds) {
				values[index] = speeds[index]
			}
		}
		return values, nil
	}
}

func waitForKnownSpeed(t *testing.T, c collect.Caches, d *model.Data) model.Value {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if err := c.Fill(context.Background(), d); err != nil {
			t.Fatalf("Fill returned %v", err)
		}
		value, ok := labelValue(&d.Tab("Caches").Frames[0], "Speed")
		if ok && value.State != model.StateUnknown {
			return value
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("speed never left the unknown state")
	return model.Value{}
}

func TestCachesBuildsLevelFrames(t *testing.T) {
	c := collect.NewCaches()
	c.Bench = stubBench()
	c.Read = func() ([]cache.Level, error) {
		return []cache.Level{
			{
				Depth:     1,
				Kind:      cache.Data,
				SizeKB:    32,
				Instances: 4,
				Assoc:     8,
				LineSize:  64,
			},
			{
				Depth:     1,
				Kind:      cache.Instruction,
				SizeKB:    32,
				Instances: 4,
				Assoc:     8,
				LineSize:  64,
			},
			{
				Depth:     2,
				Kind:      cache.Unified,
				SizeKB:    512,
				Instances: 1,
				Assoc:     0,
				LineSize:  64,
			},
		}, nil
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frames := d.Tab("Caches").Frames
	if len(frames) != 4 {
		t.Errorf("frames = %d", len(frames))
	}
	if frames[0].Name != "L1 Data" || frames[1].Name != "L1 Instruction" || frames[2].Name != "L2" {
		t.Errorf("frame names = %q, %q, %q", frames[0].Name, frames[1].Name, frames[2].Name)
	}
	values := map[string]string{}
	for _, label := range frames[0].Labels {
		values[label.Name] = label.Value.Text
	}
	if values["Size"] != "4 x 32 KB" {
		t.Errorf("size = %q", values["Size"])
	}
	if values["Associativity"] != "8-way" {
		t.Errorf("associativity = %q", values["Associativity"])
	}
	if values["Line Size"] != "64 B" {
		t.Errorf("line size = %q", values["Line Size"])
	}
	second := map[string]string{}
	for _, label := range frames[2].Labels {
		second[label.Name] = label.Value.Text
	}
	if second["Size"] != "512 KB" || second["Associativity"] != "fully associative" {
		t.Errorf("L2 values = %v", second)
	}
}

func TestCachesIncludesLevelFour(t *testing.T) {
	c := collect.NewCaches()
	c.Read = func() ([]cache.Level, error) {
		return []cache.Level{
			{
				Depth:     4,
				Kind:      cache.Unified,
				SizeKB:    131072,
				Instances: 1,
				Assoc:     16,
				LineSize:  64,
			},
		}, nil
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frames := d.Tab("Caches").Frames
	if len(frames) != 2 {
		t.Fatalf("frames = %d", len(frames))
	}
	if frames[0].Name != "L4" {
		t.Errorf("frame = %q", frames[0].Name)
	}
	for _, label := range frames[0].Labels {
		if label.Name == "Size" && label.Value.Text != "128 MB" {
			t.Errorf("size = %q", label.Value.Text)
		}
	}
}

func TestCachesPropagatesError(t *testing.T) {
	c := collect.NewCaches()
	c.Bench = stubBench()
	c.Read = func() ([]cache.Level, error) {
		return nil, errors.New("cpuid unavailable")
	}

	if err := c.Fill(context.Background(), &model.Data{}); err == nil {
		t.Error("expected an error")
	}
}

func TestCachesRendersTestName(t *testing.T) {
	c := collect.NewCachesWithTest(cache.Test(1))
	c.Bench = stubBench()
	c.Read = func() ([]cache.Level, error) {
		return nil, nil
	}
	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value, ok := labelValue(d.Tab("Caches").Frame("Test"), "Selected")
	if !ok {
		t.Fatal("Selected label missing")
	}
	if value.Text != cache.Test(1).Label(cache.CurrentFeatures()) {
		t.Errorf("Selected = %q", value.Text)
	}
}

func TestCachesMeasureUpdatesSpeed(t *testing.T) {
	c := collect.NewCaches()
	c.Read = func() ([]cache.Level, error) {
		return []cache.Level{
			{
				Depth:     2,
				Kind:      cache.Unified,
				SizeKB:    512,
				Instances: 1,
				Assoc:     0,
			},
		}, nil
	}
	c.Bench = func(levels []cache.Level, test cache.Test) ([]float64, error) {
		return []float64{
			12345.6,
		}, nil
	}
	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	c.Measure(d)
	value, ok := labelValue(&d.Tab("Caches").Frames[0], "Speed")
	if !ok {
		t.Fatal("Speed label missing")
	}
	if value.Text != format.MBps(12345.6) {
		t.Errorf("Speed = %q", value.Text)
	}
}

func TestCachesMeasuresInBackground(t *testing.T) {
	release := make(chan struct{})
	c := collect.NewCaches()
	c.Read = func() ([]cache.Level, error) {
		return []cache.Level{
			{
				Depth:    1,
				Kind:     cache.Data,
				SizeKB:   32,
				LineSize: 64,
			},
			{
				Depth:    2,
				Kind:     cache.Unified,
				SizeKB:   512,
				LineSize: 64,
			},
		}, nil
	}
	c.Bench = func(levels []cache.Level, _ cache.Test) ([]float64, error) {
		<-release
		return []float64{
			1111.1,
			2222.2,
		}, nil
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value, ok := labelValue(&d.Tab("Caches").Frames[0], "Speed")
	if !ok || value.State != model.StateUnknown {
		t.Fatalf("speed before release = %+v", value)
	}

	close(release)
	value = waitForKnownSpeed(t, c, d)
	if value.Text != format.MBps(1111.1) {
		t.Errorf("speed = %q, want %q", value.Text, format.MBps(1111.1))
	}
}

func TestCachesMeasurementErrorRendersUnknown(t *testing.T) {
	c := collect.NewCaches()
	c.Read = func() ([]cache.Level, error) {
		return []cache.Level{
			{
				Depth:    1,
				Kind:     cache.Data,
				SizeKB:   32,
				LineSize: 64,
			},
		}, nil
	}
	c.Bench = func(levels []cache.Level, _ cache.Test) ([]float64, error) {
		return nil, errors.New("bench failed")
	}

	d := &model.Data{}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if err := c.Fill(context.Background(), d); err != nil {
			t.Fatalf("Fill returned %v", err)
		}
		value, _ := labelValue(&d.Tab("Caches").Frames[0], "Speed")
		if value.Detail == "bench failed" {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("measurement error never surfaced")
}

func TestCachesRemeasuresOnInterval(t *testing.T) {
	var mu sync.Mutex
	calls := 0
	c := collect.NewCaches()
	c.Interval = 10 * time.Millisecond
	c.Read = func() ([]cache.Level, error) {
		return []cache.Level{
			{
				Depth:    1,
				Kind:     cache.Data,
				SizeKB:   32,
				LineSize: 64,
			},
		}, nil
	}
	c.Bench = func(levels []cache.Level, _ cache.Test) ([]float64, error) {
		mu.Lock()
		calls++
		mu.Unlock()
		return []float64{
			1000,
		}, nil
	}

	d := &model.Data{}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if err := c.Fill(context.Background(), d); err != nil {
			t.Fatalf("Fill returned %v", err)
		}
		mu.Lock()
		count := calls
		mu.Unlock()
		if count >= 2 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("measurement was never re-armed")
}

func TestCachesCycleTestResetsMeasurement(t *testing.T) {
	var mu sync.Mutex
	used := cache.Test(0)
	c := collect.NewCaches()
	c.Read = func() ([]cache.Level, error) {
		return []cache.Level{
			{
				Depth:    1,
				Kind:     cache.Data,
				SizeKB:   32,
				LineSize: 64,
			},
		}, nil
	}
	c.Bench = func(levels []cache.Level, test cache.Test) ([]float64, error) {
		mu.Lock()
		used = test
		mu.Unlock()
		return []float64{
			1000,
		}, nil
	}
	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	c.Wait()
	if !c.CycleTest() {
		t.Fatal("cycle refused")
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if err := c.Fill(context.Background(), d); err != nil {
			t.Fatalf("Fill returned %v", err)
		}
		mu.Lock()
		current := used
		mu.Unlock()
		if current != cache.Test(0) {
			if !current.Available(cache.CurrentFeatures()) {
				t.Errorf("selected an unavailable test %v", current)
			}
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("measurement did not restart with the new test")
}

func TestNewCachesWithConfigHonorsTest(t *testing.T) {
	cfg := config.Default()
	cfg.CacheTest = 2
	c := collect.NewCachesWithConfig(&cfg)
	c.Bench = stubBench()
	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value, ok := labelValue(d.Tab("Caches").Frame("Test"), "Selected")
	if !ok {
		t.Fatal("Selected label missing")
	}
	if value.Text != cache.Test(2).Label(cache.CurrentFeatures()) {
		t.Errorf("Selected = %q", value.Text)
	}
}

func TestCachesWaitBlocksUntilMeasured(t *testing.T) {
	release := make(chan struct{})
	c := collect.NewCaches()
	c.Read = func() ([]cache.Level, error) {
		return []cache.Level{
			{
				Depth:    1,
				Kind:     cache.Data,
				SizeKB:   32,
				LineSize: 64,
			},
		}, nil
	}
	c.Bench = func(levels []cache.Level, _ cache.Test) ([]float64, error) {
		<-release
		return []float64{
			1000,
		}, nil
	}
	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	done := make(chan struct{})
	go func() {
		c.Wait()
		close(done)
	}()
	select {
	case <-done:
		t.Fatal("Wait returned before the measurement finished")
	case <-time.After(20 * time.Millisecond):
	}
	close(release)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Wait did not return after the measurement finished")
	}
}
