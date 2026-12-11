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

package tui

import (
	"context"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/refansa/whatchamacallit/internal/model"
)

type fakeRunner struct {
	name      string
	running   bool
	starts    int
	stops     int
	modes     int
	stopGate  chan struct{}
	stopReady chan struct{}
}

func (f *fakeRunner) Name() string {
	return f.name
}

func (f *fakeRunner) Fill(_ context.Context, _ *model.Data) error {
	return nil
}

func (f *fakeRunner) Start() bool {
	f.starts++
	f.running = true
	return true
}

func (f *fakeRunner) Stop() {
	if f.stopReady != nil {
		close(f.stopReady)
	}
	if f.stopGate != nil {
		<-f.stopGate
	}
	f.stops++
	f.running = false
}

func (f *fakeRunner) Running() bool {
	return f.running
}

func (f *fakeRunner) CycleMode() bool {
	f.modes++
	return true
}

func benchModel(t *testing.T, runner model.Collector) *Model {
	t.Helper()
	data := &model.Data{}
	data.Tab("Bench").Frame("Benchmark").Set("State", model.Known("Inactive"))
	data.Tab("CPU").Frame("Processor").Set("Vendor", model.Known("A"))
	m := newModel(data, []model.Collector{
		runner,
	}, model.Selection{}, time.Second)
	m.width = wideFooter
	m.height = testHeight
	m.syncViewport()
	m.setTab("Bench")
	return m
}

func TestBenchToggleStartsAndStops(t *testing.T) {
	runner := &fakeRunner{}
	runner.name = "bench"
	m := benchModel(t, runner)
	_, cmd := m.Update(namedKey(tea.KeyEnter))
	if runner.starts != 1 || !runner.Running() {
		t.Fatalf("start = %d running = %v", runner.starts, runner.Running())
	}
	if cmd == nil {
		t.Fatal("start did not schedule a refresh")
	}
	_, cmd = m.Update(namedKey(tea.KeyEnter))
	if !m.pendingStop {
		t.Fatal("stop was not marked pending")
	}
	if runner.stops != 0 {
		t.Fatal("Stop ran inside Update")
	}
	message := cmd()
	if _, ok := message.(benchStoppedMsg); !ok {
		t.Fatalf("message = %T", message)
	}
	_, _ = m.Update(message)
	if m.pendingStop {
		t.Fatal("pending stop was not cleared")
	}
	if runner.stops != 1 || runner.Running() {
		t.Fatalf("stops = %d running = %v", runner.stops, runner.Running())
	}
}

func TestBenchModeCycles(t *testing.T) {
	runner := &fakeRunner{}
	runner.name = "bench"
	m := benchModel(t, runner)
	_, _ = m.Update(runeKey('m'))
	if runner.modes != 1 {
		t.Fatalf("modes = %d", runner.modes)
	}
}

func TestBenchToggleIgnoredOnOtherTabs(t *testing.T) {
	runner := &fakeRunner{}
	runner.name = "bench"
	m := benchModel(t, runner)
	m.setTab("CPU")
	_, _ = m.Update(namedKey(tea.KeyEnter))
	if runner.starts != 0 {
		t.Fatalf("starts = %d", runner.starts)
	}
}

func TestBenchStopDoesNotBlockUpdate(t *testing.T) {
	runner := &fakeRunner{}
	runner.name = "bench"
	runner.stopGate = make(chan struct{})
	runner.stopReady = make(chan struct{})
	m := benchModel(t, runner)
	_, _ = m.Update(namedKey(tea.KeyEnter))
	_, cmd := m.Update(namedKey(tea.KeyEnter))
	if cmd == nil {
		t.Fatal("stop command missing")
	}
	done := make(chan struct{})
	go func() {
		cmd()
		close(done)
	}()
	<-runner.stopReady
	size := tea.WindowSizeMsg{}
	size.Width = narrowBar
	size.Height = testHeight
	_, _ = m.Update(size)
	if m.width != narrowBar {
		t.Fatalf("width = %d", m.width)
	}
	close(runner.stopGate)
	<-done
}

func TestQuitStopsRunningBench(t *testing.T) {
	runner := &fakeRunner{}
	runner.name = "bench"
	m := benchModel(t, runner)
	_, _ = m.Update(namedKey(tea.KeyEnter))
	m.setTab("CPU")
	_, cmd := m.Update(runeKey('q'))
	if cmd == nil {
		t.Fatal("quit command missing")
	}
	message := cmd()
	if _, ok := message.(tea.QuitMsg); !ok {
		t.Fatalf("message = %T", message)
	}
	if runner.stops != 1 || runner.Running() {
		t.Fatalf("stops = %d running = %v", runner.stops, runner.Running())
	}
}

func TestBenchLiveCadence(t *testing.T) {
	runner := &fakeRunner{}
	runner.name = "bench"
	m := benchModel(t, runner)
	_, _ = m.Update(namedKey(tea.KeyEnter))
	if !m.benchTicking {
		t.Fatal("bench cadence not started")
	}
	if cmd := m.handleBenchTick(); cmd == nil {
		t.Fatal("bench tick did not re-arm")
	}
	if !m.benchTicking {
		t.Fatal("bench cadence stopped while active")
	}
	m.setTab("CPU")
	if cmd := m.handleBenchTick(); cmd != nil {
		t.Fatal("bench tick re-armed on another tab")
	}
	if m.benchTicking {
		t.Fatal("bench cadence stayed armed on another tab")
	}
	m.setTab("Bench")
	if cmd := m.scheduleBenchTick(); cmd == nil {
		t.Fatal("bench cadence did not resume")
	}
}
