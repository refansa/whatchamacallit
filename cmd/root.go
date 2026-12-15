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
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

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
	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/diagnostics"
	"github.com/refansa/whatchamacallit/internal/logging"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/pci"
	"github.com/spf13/cobra"
)

const (
	issueTimestampLayout = "20060102-150405"
	fileMode             = 0o644
	issueSource          = "cmd"
)

var (
	verbose      bool
	debugLog     bool
	logFile      string
	showVersion  bool
	issueMode    bool
	updatePCIIDs bool
)

var shortMessage = "The stupid system monitoring tool."
var longMessage = `Whatchamacallit is a system monitoring tool to monitors your system components.
currently only supports basic system information and GPU.`

var rootCmd = &cobra.Command{
	Use:               "whatchamacallit",
	Short:             shortMessage,
	Long:              longMessage,
	PersistentPreRunE: prepare,
	RunE:              runRoot,
}

func prepare(cmd *cobra.Command, _ []string) error {
	configureLogging()
	cfg, err := config.Load(config.Overrides{})
	if err != nil {
		cfg = config.Default()
	}
	helper.Ensure(cmd, &cfg)
	return nil
}

func configureLogging() {
	level := slog.LevelWarn
	switch {
	case debugLog:
		level = logging.LevelVerbose
	case verbose:
		level = slog.LevelDebug
	}
	if logFile == "" {
		slog.SetDefault(logging.New(level, os.Stderr, nil))
		return
	}
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, fileMode)
	if err != nil {
		logger := logging.New(level, os.Stderr, nil)
		logger.Error("open log file", "source", issueSource, "err", err)
		slog.SetDefault(logger)
		return
	}
	slog.SetDefault(logging.New(level, file, os.Stderr))
}

func runRoot(cmd *cobra.Command, _ []string) error {
	if showVersion {
		cmd.Print(diagnostics.Banner())
		return nil
	}
	if issueMode {
		return writeIssue(cmd)
	}
	if updatePCIIDs {
		return fetchPCIIDs(cmd)
	}
	return cmd.Help()
}

func fetchPCIIDs(cmd *cobra.Command) error {
	dir, err := pci.CacheDir()
	if err != nil {
		return err
	}
	result, err := pci.Fetch(cmd.Context(), pci.DefaultClient(), dir)
	if err != nil {
		return err
	}
	cmd.Println(result.Path)
	cmd.Println(result.Version)
	return nil
}

func writeIssue(cmd *cobra.Command) error {
	cfg, err := config.Load(config.Overrides{})
	if err != nil {
		return err
	}
	data := collectData(cmd.Context(), &cfg)
	path := issuePath()
	if err := os.WriteFile(path, []byte(diagnostics.Document(&cfg, data)), fileMode); err != nil {
		return err
	}
	cmd.Println(path)
	return nil
}

func issuePath() string {
	base := "whatchamacallit-issue-" + time.Now().Format(issueTimestampLayout)
	path := base + ".txt"
	for suffix := 1; ; suffix++ {
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
			return path
		}
		path = fmt.Sprintf("%s-%d.txt", base, suffix)
	}
}

func collectData(ctx context.Context, cfg *config.Config) *model.Data {
	data := &model.Data{}
	data.Selection = cfg.Selection
	collectors := collect.All(cfg)
	for _, collector := range collectors {
		if cpu, ok := collector.(*collect.CPU); ok {
			cpu.Warmup = true
		}
	}
	for _, err := range collect.RunAndWait(ctx, data, collectors) {
		slog.Default().Error(err.Error(), "source", issueSource)
	}
	return data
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
	rootCmd.PersistentFlags().BoolVar(&verbose, "verbose", false, "lower the log level to debug")
	rootCmd.PersistentFlags().BoolVar(&debugLog, "debug", false, "lower the log level to verbose")
	rootCmd.PersistentFlags().StringVar(&logFile, "log-file", "", "append log lines to this file, stderr keeps warnings")
	rootCmd.Flags().BoolVar(&showVersion, "version", false, "print the version banner and dependency probes")
	rootCmd.Flags().BoolVar(&issueMode, "issue", false, "write a diagnostics file and print its path")
	rootCmd.Flags().BoolVar(&updatePCIIDs, "update-pci-ids", false, "download a newer pci.ids into the user cache and print its path")
	rootCmd.PersistentFlags().Int("type", model.AllFrames, "select the CPU type index, -1 shows every type")
	rootCmd.PersistentFlags().Int("core", model.AllFrames, "select the CPU core index for per-core readings, -1 shows every core")
	rootCmd.PersistentFlags().Int("stick", model.AllFrames, "select the memory stick index, -1 shows every stick")
	rootCmd.PersistentFlags().Int("gpu", model.AllFrames, "select the graphic card index, -1 shows every card")
}
