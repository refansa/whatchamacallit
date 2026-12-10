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

package cmd

import (
	"os"

	"github.com/refansa/whatchamacallit/cmd/bench"
	"github.com/refansa/whatchamacallit/cmd/caches"
	"github.com/refansa/whatchamacallit/cmd/cpu"
	"github.com/refansa/whatchamacallit/cmd/graphics"
	"github.com/refansa/whatchamacallit/cmd/helper"
	"github.com/refansa/whatchamacallit/cmd/memory"
	"github.com/refansa/whatchamacallit/cmd/motherboard"
	"github.com/refansa/whatchamacallit/cmd/report"
	"github.com/refansa/whatchamacallit/cmd/system"
	"github.com/refansa/whatchamacallit/cmd/tui"
	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/version"
	"github.com/spf13/cobra"
)

var shortMessage = "The stupid system monitoring tool."
var longMessage = `Whatchamacallit is a system monitoring tool to monitors your system components.
currently only supports basic system information and GPU.`

var rootCmd = &cobra.Command{
	Use:               "whatchamacallit",
	Short:             shortMessage,
	Long:              longMessage,
	Version:           version.Version(),
	PersistentPreRunE: startHelper,
}

func startHelper(cmd *cobra.Command, _ []string) error {
	cfg, err := config.Load(config.Overrides{})
	if err != nil {
		cfg = config.Default()
	}
	helper.Ensure(cmd, &cfg)
	return nil
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(system.SystemCmd)
	rootCmd.AddCommand(report.ReportCmd)
	rootCmd.AddCommand(tui.TuiCmd)
	rootCmd.AddCommand(cpu.CpuCmd)
	rootCmd.AddCommand(caches.CachesCmd)
	rootCmd.AddCommand(motherboard.MotherboardCmd)
	rootCmd.AddCommand(memory.MemoryCmd)
	rootCmd.AddCommand(graphics.GraphicsCmd)
	rootCmd.AddCommand(bench.BenchCmd)
	rootCmd.PersistentFlags().Int("type", 0, "select the CPU type index")
	rootCmd.PersistentFlags().Int("core", 0, "select the CPU core index for per-core readings")
	rootCmd.PersistentFlags().Int("stick", 0, "select the memory stick index")
	rootCmd.PersistentFlags().Int("gpu", 0, "select the graphic card index")
}
