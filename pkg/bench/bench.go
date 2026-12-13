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
	"fmt"
	"log/slog"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

const (
	benchSource            = "pkg/bench"
	DefaultDuration        = time.Minute
	pollInterval           = 100 * time.Millisecond
	MinimumThreads         = 1
	MinimumDurationMinutes = 1
	minutesPerHour         = 60
	hoursPerDay            = 24
	minutesPerDay          = hoursPerDay * minutesPerHour
	MaximumDurationMinutes = minutesPerDay - 1
)

type Parameters struct {
	Threads  int
	Duration time.Duration
}

func DefaultParameters() Parameters {
	return Parameters{
		Threads:  DefaultThreads(),
		Duration: DefaultDuration,
	}
}

func DefaultThreads() int {
	return runtime.NumCPU()
}

func (p *Parameters) SetThreads(threads int) error {
	limit := DefaultThreads()
	if threads < MinimumThreads || threads > limit {
		p.Threads = MinimumThreads
		return fmt.Errorf("bench threads %d out of range %d..%d, using %d", threads, MinimumThreads, limit, MinimumThreads)
	}
	p.Threads = threads
	return nil
}

func (p *Parameters) SetDuration(minutes int) error {
	if minutes < MinimumDurationMinutes || minutes > MaximumDurationMinutes {
		p.Duration = time.Duration(MinimumDurationMinutes) * time.Minute
		return fmt.Errorf("bench duration %d minutes out of range %d..%d, using %d", minutes, MinimumDurationMinutes, MaximumDurationMinutes, MinimumDurationMinutes)
	}
	p.Duration = time.Duration(minutes) * time.Minute
	return nil
}

func (p Parameters) DurationMinutes() int {
	return int(p.Duration / time.Minute)
}

func DurationMinutesText(duration time.Duration) string {
	return fmt.Sprintf("%d mins", int(duration/time.Minute))
}

type State int

const (
	Inactive State = iota
	Active
)

var stateNames = [...]string{
	Inactive: "Inactive",
	Active:   "Active",
}

func (s State) String() string {
	switch s {
	case Inactive, Active:
		return stateNames[s]
	default:
		return stateNames[Inactive]
	}
}

type Status struct {
	State     State
	Mode      Mode
	Threads   int
	Duration  time.Duration
	Elapsed   time.Duration
	Remaining time.Duration
	Score     uint64
}

func (s Status) RemainingText() string {
	if s.State == Active {
		return DurationText(s.Remaining) + " left"
	}
	return "in " + DurationText(s.Duration)
}

func DurationText(duration time.Duration) string {
	if hours := int(duration / time.Hour); hours >= 1 {
		return plural(hours, "hour")
	}
	if minutes := int(duration / time.Minute); minutes >= 1 {
		return plural(minutes, "minute")
	}
	seconds := int(duration / time.Second)
	if seconds < 1 {
		seconds = 1
	}
	return plural(seconds, "second")
}

func plural(value int, unit string) string {
	if value == 1 {
		return "1 " + unit
	}
	return strconv.Itoa(value) + " " + unit + "s"
}

type Controller struct {
	mode             atomic.Int32
	params           Parameters
	score            atomic.Uint64
	active           atomic.Bool
	stop             atomic.Bool
	startedAt        atomic.Int64
	affinityReported atomic.Bool
	group            sync.WaitGroup
}

func NewController(mode Mode, threads int, duration time.Duration) *Controller {
	return NewControllerWithParameters(mode, Parameters{
		Threads:  threads,
		Duration: duration,
	})
}

func NewControllerWithParameters(mode Mode, params Parameters) *Controller {
	if params.Threads < MinimumThreads || params.Threads > DefaultThreads() {
		params.Threads = MinimumThreads
	}
	if params.Duration <= 0 {
		params.Duration = DefaultDuration
	}
	controller := &Controller{
		params: params,
	}
	controller.mode.Store(int32(mode))
	return controller
}

func (c *Controller) Parameters() Parameters {
	return c.params
}

func (c *Controller) Mode() Mode {
	return Mode(c.mode.Load())
}

func (c *Controller) CycleMode() bool {
	if c.active.Load() {
		return false
	}
	next := Fast
	if c.Mode() == Fast {
		next = Slow
	}
	c.mode.Store(int32(next))
	return true
}

func (c *Controller) Start() bool {
	if c.active.Swap(true) {
		return false
	}
	c.score.Store(0)
	c.stop.Store(false)
	c.startedAt.Store(time.Now().UnixNano())
	deadline := time.Now().Add(c.params.Duration)
	c.group.Add(1)
	go func() {
		defer c.group.Done()
		defer c.active.Store(false)
		Run(Config{
			Mode:     Mode(c.mode.Load()),
			Threads:  c.params.Threads,
			Progress: &c.score,
			Stop: func() bool {
				return c.stop.Load() || time.Now().After(deadline)
			},
			AffinityError: func(worker int, err error) {
				if c.affinityReported.CompareAndSwap(false, true) {
					slog.Default().Warn("worker affinity unavailable, running unpinned", "source", benchSource, "worker", worker, "err", err)
				}
			},
		})
	}()
	return true
}

func (c *Controller) Stop() {
	c.stop.Store(true)
	c.group.Wait()
}

func (c *Controller) Wait(ctx context.Context) {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for c.active.Load() {
		select {
		case <-ctx.Done():
			c.Stop()
			return
		case <-ticker.C:
		}
	}
}

func (c *Controller) Status() Status {
	status := Status{
		State:     Inactive,
		Mode:      Mode(c.mode.Load()),
		Threads:   c.params.Threads,
		Duration:  c.params.Duration,
		Remaining: c.params.Duration,
		Score:     c.score.Load(),
	}
	if c.active.Load() {
		status.State = Active
	}
	started := c.startedAt.Load()
	if started == 0 {
		return status
	}
	elapsed := time.Since(time.Unix(0, started))
	if elapsed < 0 {
		elapsed = 0
	}
	if elapsed > c.params.Duration {
		elapsed = c.params.Duration
	}
	status.Elapsed = elapsed
	status.Remaining = c.params.Duration - elapsed
	return status
}
