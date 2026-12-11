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
	"context"
	"testing"
	"time"
)

func TestControllerLifecycle(t *testing.T) {
	controller := NewController(Fast, 2, time.Second)
	if controller.Status().State != Inactive {
		t.Fatalf("state = %v, want Inactive", controller.Status().State)
	}
	if !controller.Start() {
		t.Fatal("Start returned false")
	}
	if controller.Status().State != Active {
		t.Fatalf("state = %v, want Active", controller.Status().State)
	}
	if controller.Start() {
		t.Error("a second Start should be refused")
	}
	controller.Wait(context.Background())
	status := controller.Status()
	if status.State != Inactive {
		t.Fatalf("state = %v, want Inactive", status.State)
	}
	if status.Score == 0 {
		t.Error("score should be greater than zero")
	}
}

func TestControllerStopBoundsTheWait(t *testing.T) {
	controller := NewController(Fast, 1, DefaultDuration)
	if !controller.Start() {
		t.Fatal("Start returned false")
	}
	time.Sleep(2 * pollInterval)
	stopped := time.Now()
	controller.Stop()
	if elapsed := time.Since(stopped); elapsed > pollInterval {
		t.Errorf("stop took %v", elapsed)
	}
	if controller.Status().State != Inactive {
		t.Errorf("state = %v, want Inactive", controller.Status().State)
	}
}

func TestControllerStatusText(t *testing.T) {
	controller := NewController(Fast, 4, DefaultDuration)
	status := controller.Status()
	if status.RemainingText() != "in 1 minute" {
		t.Errorf("remaining = %q", status.RemainingText())
	}

	controller.Start()
	defer controller.Stop()
	time.Sleep(2 * pollInterval)
	running := controller.Status()
	if running.RemainingText() == "" || running.RemainingText() == "in 1 minute" {
		t.Errorf("remaining = %q", running.RemainingText())
	}
	if running.Remaining >= DefaultDuration {
		t.Errorf("remaining = %v", running.Remaining)
	}
}

func TestControllerCycleMode(t *testing.T) {
	controller := NewController(Fast, 1, DefaultDuration)
	if controller.Mode() != Fast {
		t.Fatalf("mode = %v, want Fast", controller.Mode())
	}
	if !controller.CycleMode() {
		t.Fatal("cycle refused while inactive")
	}
	if controller.Mode() != Slow {
		t.Fatalf("mode = %v, want Slow", controller.Mode())
	}
	if !controller.CycleMode() || controller.Mode() != Fast {
		t.Fatalf("mode = %v, want Fast", controller.Mode())
	}

	controller.Start()
	defer controller.Stop()
	if controller.CycleMode() {
		t.Error("cycle accepted while running")
	}
	if controller.Mode() != Fast {
		t.Errorf("mode = %v, want Fast", controller.Mode())
	}
}

func TestParseMode(t *testing.T) {
	cases := map[string]Mode{
		"fast": Fast,
		"FAST": Fast,
		"slow": Slow,
		"Slow": Slow,
	}
	for text, want := range cases {
		got, err := ParseMode(text)
		if err != nil || got != want {
			t.Errorf("%q = %v/%v, want %v", text, got, err, want)
		}
	}
	if _, err := ParseMode("turbo"); err == nil {
		t.Error("expected an error for an unknown mode")
	}
}

func TestDurationText(t *testing.T) {
	cases := map[time.Duration]string{
		time.Second:      "1 second",
		30 * time.Second: "30 seconds",
		time.Minute:      "1 minute",
		5 * time.Minute:  "5 minutes",
		time.Hour:        "1 hour",
		2 * time.Hour:    "2 hours",
		90 * time.Minute: "1 hour",
	}
	for duration, want := range cases {
		if got := DurationText(duration); got != want {
			t.Errorf("%v = %q, want %q", duration, got, want)
		}
	}
}

func TestRemainingTextAfterStop(t *testing.T) {
	status := Status{
		State:    Inactive,
		Duration: 2 * time.Hour,
	}
	if got := status.RemainingText(); got != "in 2 hours" {
		t.Errorf("remaining = %q", got)
	}
	active := Status{
		State:     Active,
		Remaining: 45 * time.Second,
	}
	if got := active.RemainingText(); got != "45 seconds left" {
		t.Errorf("remaining = %q", got)
	}
}

func TestParametersThreadsBounds(t *testing.T) {
	cases := []struct {
		name  string
		input int
		want  int
	}{
		{
			name:  "zero",
			input: 0,
			want:  MinimumThreads,
		},
		{
			name:  "minimum",
			input: 1,
			want:  MinimumThreads,
		},
		{
			name:  "maximum",
			input: DefaultThreads(),
			want:  DefaultThreads(),
		},
		{
			name:  "above maximum",
			input: DefaultThreads() + 1,
			want:  MinimumThreads,
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			params := DefaultParameters()
			err := params.SetThreads(test.input)
			if params.Threads != test.want {
				t.Errorf("threads = %d, want %d", params.Threads, test.want)
			}
			invalid := test.input < MinimumThreads || test.input > DefaultThreads()
			if invalid && err == nil {
				t.Error("expected a reset reason")
			}
			if !invalid && err != nil {
				t.Errorf("unexpected reason: %v", err)
			}
		})
	}
}

func TestParametersDurationBounds(t *testing.T) {
	cases := []struct {
		name    string
		input   int
		want    int
		invalid bool
	}{
		{
			name:    "zero",
			input:   0,
			want:    MinimumDurationMinutes,
			invalid: true,
		},
		{
			name:  "minimum",
			input: MinimumDurationMinutes,
			want:  MinimumDurationMinutes,
		},
		{
			name:  "maximum",
			input: MaximumDurationMinutes,
			want:  MaximumDurationMinutes,
		},
		{
			name:    "above maximum",
			input:   MaximumDurationMinutes + 1,
			want:    MinimumDurationMinutes,
			invalid: true,
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			params := DefaultParameters()
			err := params.SetDuration(test.input)
			if got := params.DurationMinutes(); got != test.want {
				t.Errorf("duration = %d, want %d", got, test.want)
			}
			if test.invalid && err == nil {
				t.Error("expected a reset reason")
			}
			if !test.invalid && err != nil {
				t.Errorf("unexpected reason: %v", err)
			}
		})
	}
}

func TestControllerStopsAfterInjectedDuration(t *testing.T) {
	duration := 50 * time.Millisecond
	controller := NewController(Fast, 1, duration)
	started := time.Now()
	if !controller.Start() {
		t.Fatal("Start returned false")
	}
	deadline := time.Now().Add(2 * time.Second)
	for controller.Status().State == Active {
		if time.Now().After(deadline) {
			t.Fatal("run did not stop")
		}
		time.Sleep(time.Millisecond)
	}
	elapsed := time.Since(started)
	if elapsed < duration {
		t.Errorf("stopped after %v, before duration %v", elapsed, duration)
	}
	if elapsed > duration+time.Second {
		t.Errorf("stopped after %v, want near %v", elapsed, duration)
	}
	if status := controller.Status(); status.Elapsed != duration {
		t.Errorf("elapsed = %v, want %v", status.Elapsed, duration)
	}
}
