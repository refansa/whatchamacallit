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

package report

import (
	"context"
	"testing"

	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/model"
)

type waitCollector struct {
	waited bool
	fills  int
}

func (w *waitCollector) Name() string {
	return "fake"
}

func (w *waitCollector) Fill(ctx context.Context, d *model.Data) error {
	w.fills++
	frame := d.Tab("Fake").Frame("Fake")
	if w.waited {
		frame.Set("Value", model.Known("measured"))
		return nil
	}
	frame.Set("Value", model.Unknown("measuring"))
	return nil
}

func (w *waitCollector) Wait() {
	w.waited = true
}

func TestRunAndWaitRefillsWaitingCollectors(t *testing.T) {
	collector := &waitCollector{}
	data := &model.Data{}
	errs := collect.RunAndWait(context.Background(), data, []model.Collector{
		collector,
	})
	if len(errs) != 0 {
		t.Fatalf("errs = %v", errs)
	}
	value := data.Tab("Fake").Frame("Fake").Labels[0].Value
	if value.Text != "measured" {
		t.Errorf("value = %+v", value)
	}
	if collector.fills != 2 {
		t.Errorf("fills = %d, want 2", collector.fills)
	}
}
