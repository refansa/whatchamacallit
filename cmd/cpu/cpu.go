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

package cpu

import (
	"github.com/refansa/whatchamacallit/cmd/flags"
	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/render"
	"github.com/refansa/whatchamacallit/internal/version"
	"github.com/spf13/cobra"
)

var shortMessage = "Printing the CPU tab"
var longMessage = `Print the CPU tab. Thread counts use the host CPU count, matching runtime.NumCPU. nproc reports the cgroup limit.`

var CpuCmd = &cobra.Command{
	Use:     "cpu",
	Short:   shortMessage,
	Long:    longMessage,
	Version: version.Version(),
	RunE:    run,
}

func run(cmd *cobra.Command, _ []string) error {
	cfg, err := config.Load(config.Overrides{})
	if err != nil {
		return err
	}
	data := &model.Data{}
	data.Selection = flags.SelectionFromBase(cmd, cfg.Selection)
	cpu := collect.NewCPUWithConfig(&cfg)
	cpu.Warmup = true
	for _, err := range model.Run(cmd.Context(), data, []model.Collector{
		cpu,
	}) {
		cmd.PrintErrln(err)
	}
	data.Selection = flags.ApplySelectionFrom(cmd, data, cfg.Selection)
	tab := data.Tab("CPU")
	render.NewTable(&model.Data{
		Tabs: []model.Tab{
			*tab,
		},
		Selection: data.Selection,
	}).Fprint(cmd.OutOrStdout())
	return nil
}
