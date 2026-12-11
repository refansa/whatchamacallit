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
	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/render"
	"github.com/refansa/whatchamacallit/internal/version"
	"github.com/refansa/whatchamacallit/pkg/bench"
	"github.com/spf13/cobra"
)

var shortMessage = "Printing the Bench tab"
var longMessage = `Run the prime benchmark and print the Bench tab.

This runs one full duration. The TUI starts and stops a run with Enter on the Bench tab, and the report renders the tab Inactive because a snapshot never starts one.`

var BenchCmd = &cobra.Command{
	Use:     "bench",
	Short:   shortMessage,
	Long:    longMessage,
	Version: version.Version(),
	RunE:    run,
}

func init() {
	BenchCmd.Flags().String("bench-mode", "", "benchmark mode: fast or slow")
	BenchCmd.Flags().Int("bench-threads", bench.DefaultThreads(), "benchmark worker threads")
	BenchCmd.Flags().Int("bench-duration", bench.MinimumDurationMinutes, "benchmark duration in minutes")
}

func resolveMode(cfg *config.Config, cmd *cobra.Command) (bench.Mode, error) {
	if !cmd.Flags().Changed("bench-mode") {
		return cfg.BenchMode, nil
	}
	value, err := cmd.Flags().GetString("bench-mode")
	if err != nil {
		return bench.Fast, err
	}
	return bench.ParseMode(value)
}

func resolveParameters(cfg *config.Config, cmd *cobra.Command) ([]string, error) {
	var warnings []string
	if cmd.Flags().Changed("bench-threads") {
		value, err := cmd.Flags().GetInt("bench-threads")
		if err != nil {
			return nil, err
		}
		params := bench.DefaultParameters()
		if err := params.SetThreads(value); err != nil {
			warnings = append(warnings, err.Error())
		}
		cfg.BenchThreads = params.Threads
	}
	if cmd.Flags().Changed("bench-duration") {
		value, err := cmd.Flags().GetInt("bench-duration")
		if err != nil {
			return nil, err
		}
		params := bench.DefaultParameters()
		if err := params.SetDuration(value); err != nil {
			warnings = append(warnings, err.Error())
		}
		cfg.BenchDuration = params.DurationMinutes()
	}
	return warnings, nil
}

func run(cmd *cobra.Command, _ []string) error {
	cfg, err := config.Load(config.Overrides{})
	if err != nil {
		return err
	}
	mode, err := resolveMode(&cfg, cmd)
	if err != nil {
		return err
	}
	cfg.BenchMode = mode
	warnings, err := resolveParameters(&cfg, cmd)
	if err != nil {
		return err
	}
	for _, warning := range warnings {
		cmd.PrintErrln(warning)
	}
	collector := collect.NewBenchWithConfig(&cfg)
	controller := collector.Controller
	controller.Start()
	controller.Wait(cmd.Context())

	data := &model.Data{}
	for _, err := range model.Run(cmd.Context(), data, []model.Collector{
		collector,
	}) {
		cmd.PrintErrln(err)
	}
	tab := data.Tab("Bench")
	render.NewTable(&model.Data{
		Tabs: []model.Tab{
			*tab,
		},
	}).Fprint(cmd.OutOrStdout())
	return nil
}
