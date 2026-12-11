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
	"fmt"
	"testing"
	"time"

	"github.com/refansa/whatchamacallit/internal/model"
)

type fakeTester struct {
	name   string
	calls  int
	result bool
}

func (f *fakeTester) Name() string {
	return f.name
}

func (f *fakeTester) Fill(_ context.Context, data *model.Data) error {
	data.Tab("Caches").Frame("Test").Set("Selected", model.Known(fmt.Sprintf("test %d", f.calls)))
	return nil
}

func (f *fakeTester) CycleTest() bool {
	f.calls++
	return f.result
}

func cacheModel(t *testing.T, tester model.Collector) *Model {
	t.Helper()
	data := &model.Data{}
	data.Tab("Caches").Frame("Test").Set("Selected", model.Known("test 0"))
	data.Tab("CPU").Frame("Processor").Set("Vendor", model.Known("A"))
	m := newModel(data, []model.Collector{
		tester,
	}, model.Selection{}, time.Second)
	m.width = wideFooter
	m.height = testHeight
	m.syncViewport()
	m.setTab("Caches")
	return m
}

func TestCacheTestCycles(t *testing.T) {
	tester := &fakeTester{}
	tester.name = "caches"
	tester.result = true
	m := cacheModel(t, tester)
	_, cmd := m.Update(runeKey('t'))
	if tester.calls != 1 {
		t.Fatalf("calls = %d", tester.calls)
	}
	if cmd == nil {
		t.Fatal("cycle did not schedule a refresh")
	}
	message := cmd()
	_, _ = m.Update(message)
	value, ok := labelValue(m.data.Tab("Caches").Frame("Test"), "Selected")
	if !ok || value != "test 1" {
		t.Fatalf("selected = %q", value)
	}
}

func TestCacheTestUnchanged(t *testing.T) {
	tester := &fakeTester{}
	tester.name = "caches"
	m := cacheModel(t, tester)
	_, cmd := m.Update(runeKey('t'))
	if tester.calls != 1 {
		t.Fatalf("calls = %d", tester.calls)
	}
	if cmd != nil {
		t.Fatal("unchanged test scheduled a refresh")
	}
}

func TestCacheTestIgnoredOnOtherTabs(t *testing.T) {
	tester := &fakeTester{}
	tester.name = "caches"
	tester.result = true
	m := cacheModel(t, tester)
	m.setTab("CPU")
	_, _ = m.Update(runeKey('t'))
	if tester.calls != 0 {
		t.Fatalf("calls = %d", tester.calls)
	}
}
