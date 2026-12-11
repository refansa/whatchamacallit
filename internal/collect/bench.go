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

import (
	"context"
	"strconv"

	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/bench"
)

type Bench struct {
	Controller *bench.Controller
	Status     func() bench.Status
}

func NewBench() Bench {
	return NewBenchWithController(bench.NewControllerWithParameters(bench.Fast, bench.DefaultParameters()))
}

func NewBenchWithConfig(cfg *config.Config) Bench {
	mode := bench.Fast
	params := bench.DefaultParameters()
	if cfg != nil {
		mode = cfg.BenchMode
		_ = params.SetThreads(cfg.BenchThreads)
		_ = params.SetDuration(cfg.BenchDuration)
	}
	return NewBenchWithController(bench.NewControllerWithParameters(mode, params))
}

func NewBenchWithController(controller *bench.Controller) Bench {
	return Bench{
		Controller: controller,
	}
}

func (b Bench) Name() string {
	return "bench"
}

func (b Bench) Start() bool {
	return b.Controller.Start()
}

func (b Bench) Stop() {
	b.Controller.Stop()
}

func (b Bench) Running() bool {
	return b.Controller.Status().State == bench.Active
}

func (b Bench) CycleMode() bool {
	return b.Controller.CycleMode()
}

func (b Bench) Fill(ctx context.Context, d *model.Data) error {
	status := b.status()
	frame := d.Tab("Bench").Frame("Benchmark")
	frame.Set("Test", model.Known(status.Mode.String()))
	frame.Set("Threads", model.Known(strconv.Itoa(status.Threads)))
	frame.Set("Duration", model.Known(bench.DurationMinutesText(status.Duration)))
	frame.Set("State", model.Known(status.State.String()))
	frame.Set("Score", model.Known(strconv.FormatUint(status.Score, 10)))
	frame.Set("Time Remaining", model.Known(status.RemainingText()))
	return nil
}

func (b Bench) status() bench.Status {
	if b.Status != nil {
		return b.Status()
	}
	return b.Controller.Status()
}
