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

package cache

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

const (
	stabilityRuns       = 3
	stabilityTolerance  = 0.30
	stabilitySizeKB     = 1024
	scaleSizeKB         = 8
	scaleLimit          = time.Second
	directionL1Depth    = 1
	directionL3Depth    = 3
	directionRandomTest = 16
	idleLoadFraction    = 0.25
	loadAverageFields   = 2
	loadAverageIndex    = 0
)

func TestMeasureShortSlice(t *testing.T) {
	empty, err := Measure([]Level{}, Test(0))
	if err != nil {
		t.Fatalf("Measure returned %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("empty levels = %d, want 0", len(empty))
	}
	level := Level{
		SizeKB: scaleSizeKB,
	}
	levels := []Level{
		level,
	}
	speeds, err := Measure(levels, Test(0))
	if err != nil {
		t.Fatalf("Measure returned %v", err)
	}
	if len(speeds) != len(levels) {
		t.Fatalf("speeds = %d, want %d", len(speeds), len(levels))
	}
	if speeds[0] <= 0 {
		t.Fatalf("speed = %v, want a positive measurement", speeds[0])
	}
}

func TestCPUTimeAdvances(t *testing.T) {
	start := cpuTime()
	deadline := start + time.Millisecond
	for cpuTime() < deadline {
	}
	if elapsed := cpuTime() - start; elapsed < time.Millisecond {
		t.Fatalf("cpuTime advanced %s over a 1 ms busy loop", elapsed)
	}
}

func TestMeasureInvalidTest(t *testing.T) {
	_, err := Measure([]Level{}, Test(TestCount))
	if err == nil {
		t.Fatal("out-of-range test returned no error")
	}
}

func TestMeasureStability(t *testing.T) {
	if !idleMachine() {
		t.Skip("machine is not idle")
	}
	spec, ok := testSpecFor(Test(0))
	if !ok {
		t.Fatal("test 0 is missing")
	}
	level := Level{
		SizeKB: stabilitySizeKB,
	}
	values := measureLevelSpeeds(workingSetWords(level), spec)
	if len(values) != stabilityRuns {
		t.Fatalf("runs = %d, want %d", len(values), stabilityRuns)
	}
	minimum := values[0]
	maximum := values[0]
	for _, value := range values {
		if value < minimum {
			minimum = value
		}
		if value > maximum {
			maximum = value
		}
	}
	if minimum <= 0 {
		t.Fatalf("minimum speed = %f", minimum)
	}
	if maximum-minimum > minimum*stabilityTolerance {
		t.Errorf("speeds %v vary by more than %.0f percent", values, stabilityTolerance*100)
	}
}

func TestMeasureDirection(t *testing.T) {
	levels, err := Read()
	if err != nil {
		t.Skipf("cache levels unavailable: %v", err)
	}
	l1 := -1
	l3 := -1
	for index, level := range levels {
		if level.Depth == directionL1Depth && level.Kind == Data && l1 < 0 {
			l1 = index
		}
		if level.Depth == directionL3Depth && l3 < 0 {
			l3 = index
		}
	}
	if l1 < 0 || l3 < 0 {
		t.Skip("machine does not report L1 data and L3")
	}
	selected := []Level{
		levels[l1],
		levels[l3],
	}
	speeds, err := Measure(selected, Test(directionRandomTest))
	if err != nil {
		t.Fatalf("Measure returned %v", err)
	}
	if len(speeds) != len(selected) {
		t.Fatalf("speeds = %d, want %d", len(speeds), len(selected))
	}
	if speeds[0] <= speeds[1] {
		t.Errorf("L1 speed %f is not greater than L3 speed %f", speeds[0], speeds[1])
	}
}

func TestMeasureShortWorkingSet(t *testing.T) {
	level := Level{
		SizeKB: scaleSizeKB,
	}
	levels := []Level{
		level,
	}
	started := time.Now()
	speeds, err := Measure(levels, Test(directionRandomTest))
	elapsed := time.Since(started)
	if err != nil {
		t.Fatalf("Measure returned %v", err)
	}
	if len(speeds) != 1 {
		t.Fatalf("speeds = %d, want 1", len(speeds))
	}
	if speeds[0] <= 0 {
		t.Fatalf("speed = %f", speeds[0])
	}
	if elapsed > scaleLimit {
		t.Errorf("small working set took %s", elapsed)
	}
}

func idleMachine() bool {
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return true
	}
	fields := strings.Fields(string(data))
	if len(fields) < loadAverageFields {
		return true
	}
	load, err := strconv.ParseFloat(fields[loadAverageIndex], 64)
	if err != nil {
		return true
	}
	return load < float64(runtime.NumCPU())*idleLoadFraction
}

func TestMeasureSequentialDirection(t *testing.T) {
	levels, err := Read()
	if err != nil {
		t.Skipf("cache levels unavailable: %v", err)
	}
	l1 := -1
	l3 := -1
	for index, level := range levels {
		if level.Depth == directionL1Depth && level.Kind == Data && l1 < 0 {
			l1 = index
		}
		if level.Depth == directionL3Depth && l3 < 0 {
			l3 = index
		}
	}
	if l1 < 0 || l3 < 0 {
		t.Skip("machine does not report L1 data and L3")
	}
	selected := []Level{
		levels[l1],
		levels[l3],
	}
	speeds, err := Measure(selected, Test(0))
	if err != nil {
		t.Fatalf("Measure returned %v", err)
	}
	if len(speeds) != len(selected) {
		t.Fatalf("speeds = %d, want %d", len(speeds), len(selected))
	}
	if speeds[0] <= speeds[1] {
		t.Errorf("sequential L1 speed %f is not greater than L3 speed %f", speeds[0], speeds[1])
	}
}
