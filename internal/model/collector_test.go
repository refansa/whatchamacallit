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

package model_test

import (
	"context"
	"errors"
	"testing"

	"github.com/refansa/whatchamacallit/internal/model"
)

type stub struct {
	name  string
	fill  func(*model.Data) error
	calls *int
}

func (s stub) Name() string { return s.name }

func (s stub) Fill(ctx context.Context, d *model.Data) error {
	if s.calls != nil {
		*s.calls++
	}
	if s.fill == nil {
		return nil
	}
	return s.fill(d)
}

func TestRunContinuesAfterFailure(t *testing.T) {
	calls := 0
	collectors := []model.Collector{
		stub{
			name:  "first",
			calls: &calls,
			fill: func(d *model.Data) error {
				d.Tab("A").Frame("A").Set("one", model.Known("1"))
				return errors.New("boom")
			},
		},
		stub{
			name:  "second",
			calls: &calls,
			fill: func(d *model.Data) error {
				d.Tab("A").Frame("A").Set("two", model.Known("2"))
				return nil
			},
		},
	}

	d := &model.Data{}
	errs := model.Run(context.Background(), d, collectors)

	if len(errs) != 1 {
		t.Fatalf("errors = %d, want 1", len(errs))
	}
	if calls != 2 {
		t.Fatalf("collectors run = %d, want 2", calls)
	}
	if got := d.Tab("A").Frame("A").Labels; len(got) != 2 {
		t.Fatalf("labels = %d, want 2", len(got))
	}
}

func TestRunWithEveryCollectorFailing(t *testing.T) {
	collectors := []model.Collector{
		stub{
			name: "a",
			fill: func(d *model.Data) error { return errors.New("a") },
		},
		stub{
			name: "b",
			fill: func(d *model.Data) error { return errors.New("b") },
		},
	}

	d := &model.Data{}
	errs := model.Run(context.Background(), d, collectors)

	if len(errs) != 2 {
		t.Fatalf("errors = %d, want 2", len(errs))
	}
	if len(d.Tabs) != 0 {
		t.Fatalf("tabs = %d, want 0", len(d.Tabs))
	}
}
