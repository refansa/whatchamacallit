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

	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/model"
)

func All(cfg *config.Config) []model.Collector {
	return []model.Collector{
		NewSystem(),
		NewUser(),
		NewAbout(),
		NewCPUWithConfig(cfg),
		NewMotherboardWithConfig(cfg),
		NewMemoryWithConfig(cfg),
		NewGraphicsWithConfig(cfg),
		NewCachesWithConfig(cfg),
		NewBenchWithConfig(cfg),
	}
}

func RunAndWait(ctx context.Context, data *model.Data, collectors []model.Collector) []error {
	errs := model.Run(ctx, data, collectors)
	waiting := make([]model.Collector, 0, len(collectors))
	for _, collector := range collectors {
		waiter, ok := collector.(model.Waiting)
		if !ok {
			continue
		}
		waiter.Wait()
		waiting = append(waiting, collector)
	}
	return append(errs, model.Run(ctx, data, waiting)...)
}
