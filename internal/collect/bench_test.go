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
	"context"
	"testing"
	"time"

	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/bench"
)

func benchLabels(t *testing.T, status bench.Status) map[string]model.Value {
	t.Helper()
	collector := collect.NewBench()
	collector.Status = func() bench.Status {
		return status
	}
	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	values := map[string]model.Value{}
	for _, label := range d.Tab("Bench").Frame("Benchmark").Labels {
		values[label.Name] = label.Value
	}
	return values
}

func TestBenchFillsRunningStatus(t *testing.T) {
	values := benchLabels(t, bench.Status{
		State:     bench.Active,
		Mode:      bench.Fast,
		Threads:   8,
		Duration:  time.Minute,
		Elapsed:   30 * time.Second,
		Remaining: 30 * time.Second,
		Score:     1234,
	})
	want := map[string]string{
		"Test":           "Fast",
		"Threads":        "8",
		"Duration":       "1 mins",
		"State":          "Active",
		"Score":          "1234",
		"Time Remaining": "30 seconds left",
	}
	for name, expected := range want {
		if values[name].Text != expected {
			t.Errorf("%s = %q, want %q", name, values[name].Text, expected)
		}
	}
}

func TestBenchFillsInactiveStatus(t *testing.T) {
	values := benchLabels(t, bench.Status{
		State:    bench.Inactive,
		Mode:     bench.Slow,
		Threads:  2,
		Duration: time.Minute,
		Score:    42,
	})
	if values["State"].Text != "Inactive" || values["Test"].Text != "Slow" {
		t.Errorf("state = %q, test = %q", values["State"].Text, values["Test"].Text)
	}
	if values["Time Remaining"].Text != "in 1 minute" {
		t.Errorf("remaining = %q", values["Time Remaining"].Text)
	}
}

func TestNewBenchHonorsConfiguredMode(t *testing.T) {
	cfg := config.Default()
	cfg.BenchMode = bench.Slow
	collector := collect.NewBenchWithConfig(&cfg)
	if collector.Controller.Mode() != bench.Slow {
		t.Fatalf("mode = %v, want Slow", collector.Controller.Mode())
	}

	collector.Status = func() bench.Status {
		return collector.Controller.Status()
	}
	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	if got := d.Tab("Bench").Frame("Benchmark").Labels[0].Value.Text; got != "Slow" {
		t.Errorf("test row = %q", got)
	}
}

func TestNewBenchDefaults(t *testing.T) {
	collector := collect.NewBench()
	status := collector.Controller.Status()
	if status.Mode != bench.Fast || status.Duration != bench.DefaultDuration || status.Threads < 1 {
		t.Errorf("status = %+v", status)
	}
}

func TestBenchDurationRowInMinutes(t *testing.T) {
	values := benchLabels(t, bench.Status{
		State:    bench.Inactive,
		Mode:     bench.Fast,
		Threads:  1,
		Duration: 3 * time.Minute,
	})
	if got := values["Duration"].Text; got != "3 mins" {
		t.Errorf("duration = %q, want %q", got, "3 mins")
	}
}

func TestNewBenchHonorsConfiguredParameters(t *testing.T) {
	cfg := config.Default()
	cfg.BenchThreads = 1
	cfg.BenchDuration = 5
	collector := collect.NewBenchWithConfig(&cfg)
	params := collector.Controller.Parameters()
	if params.Threads != 1 {
		t.Errorf("threads = %d, want 1", params.Threads)
	}
	if params.DurationMinutes() != 5 {
		t.Errorf("duration = %d, want 5", params.DurationMinutes())
	}
}
