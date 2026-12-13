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
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/refansa/whatchamacallit/internal/model"
)

type benchStoppedMsg struct{}
type benchTickMsg struct{}

func (m *Model) runnerForTab() (model.Runner, bool) {
	tab := m.currentTab().Name
	for _, collector := range m.collectors {
		if collectorTab(collector.Name()) != tab {
			continue
		}
		runner, ok := collector.(model.Runner)
		if ok {
			return runner, true
		}
	}
	return nil, false
}

func (m *Model) toggleRunner() tea.Cmd {
	if m.pendingStop {
		return nil
	}
	runner, ok := m.runnerForTab()
	if !ok {
		return nil
	}
	if runner.Running() {
		m.pendingStop = true
		return stopBenchCmd(runner)
	}
	runner.Start()
	collect := m.collectActive()
	tick := m.scheduleBenchTick()
	return tea.Batch(collect, tick)
}

func (m *Model) cycleRunnerMode() {
	cycler, ok := m.modeCyclerForTab()
	if !ok {
		return
	}
	cycler.CycleMode()
}

func (m *Model) modeCyclerForTab() (model.ModeCycler, bool) {
	tab := m.currentTab().Name
	for _, collector := range m.collectors {
		if collectorTab(collector.Name()) != tab {
			continue
		}
		cycler, ok := collector.(model.ModeCycler)
		if ok {
			return cycler, true
		}
	}
	return nil, false
}

func (m *Model) runningRunner() (model.Runner, bool) {
	for _, collector := range m.collectors {
		runner, ok := collector.(model.Runner)
		if ok && runner.Running() {
			return runner, true
		}
	}
	return nil, false
}

func (m *Model) scheduleBenchTick() tea.Cmd {
	if m.benchTicking || m.benchInterval <= 0 {
		return nil
	}
	runner, ok := m.runnerForTab()
	if !ok || !runner.Running() {
		return nil
	}
	m.benchTicking = true
	return tea.Tick(m.benchInterval, func(time.Time) tea.Msg {
		return benchTickMsg{}
	})
}

func (m *Model) handleBenchTick() tea.Cmd {
	if m.currentTab().Name != tabBench {
		m.benchTicking = false
		return nil
	}
	runner, ok := m.runnerForTab()
	if !ok || !runner.Running() {
		m.benchTicking = false
		return nil
	}
	m.benchTicking = false
	collect := m.collectActive()
	tick := m.scheduleBenchTick()
	return tea.Batch(collect, tick)
}

func stopBenchCmd(runner model.Runner) tea.Cmd {
	return func() tea.Msg {
		runner.Stop()
		return benchStoppedMsg{}
	}
}

func quitWithStopCmd(runner model.Runner) tea.Cmd {
	return func() tea.Msg {
		runner.Stop()
		return tea.Quit()
	}
}
