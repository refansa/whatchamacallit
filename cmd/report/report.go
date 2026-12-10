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

package report

import (
	"context"
	"errors"
	"os"

	"github.com/refansa/whatchamacallit/cmd/flags"
	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/render"
	"github.com/refansa/whatchamacallit/internal/render/html"
	"github.com/refansa/whatchamacallit/internal/version"
	"github.com/spf13/cobra"
)

var shortMessage = "Printing the data model"
var longMessage = `Print the collected data as a tree (--dump), as JSON (--json), or as a static HTML page (--html).

The Bench tab stays Inactive in a snapshot: a benchmark is an explicit action, started by the bench command or by Enter on the Bench tab in the TUI.`

var (
	dump     bool
	json     bool
	htmlPath string
	noColor  bool
)

var ReportCmd = &cobra.Command{
	Use:     "report",
	Short:   shortMessage,
	Long:    longMessage,
	Version: version.Version(),
	RunE:    run,
}

func init() {
	ReportCmd.Flags().BoolVar(&dump, "dump", false, "print the data model as a tree")
	ReportCmd.Flags().BoolVar(&json, "json", false, "print one JSON object per tab")
	ReportCmd.Flags().StringVar(&htmlPath, "html", "", "write a static HTML report to path")
	ReportCmd.Flags().BoolVar(&noColor, "no-color", false, "disable ANSI colors in the tree")
	ReportCmd.MarkFlagsMutuallyExclusive("dump", "json", "html")
}

func run(cmd *cobra.Command, _ []string) error {
	if !dump && !json && htmlPath == "" {
		return errors.New("specify --dump, --json, or --html")
	}
	cfg, err := config.Load(config.Overrides{})
	if err != nil {
		return err
	}
	data := &model.Data{}
	data.Selection = flags.SelectionFromBase(cmd, cfg.Selection)
	for _, err := range runAndWait(cmd.Context(), data, collect.All(&cfg)) {
		cmd.PrintErrln(err)
	}
	selection := flags.ApplySelectionFrom(cmd, data, cfg.Selection)
	if htmlPath != "" {
		return writeHTML(htmlPath, data, selection)
	}
	if json {
		report := render.NewJSON(data)
		report.Selection = selection
		return report.Fprint(cmd.OutOrStdout())
	}
	tree := render.NewTree(data)
	tree.NoColor = noColor
	tree.Selection = selection
	tree.Fprint(cmd.OutOrStdout())
	return nil
}

func runAndWait(ctx context.Context, data *model.Data, collectors []model.Collector) []error {
	errs := model.Run(ctx, data, collectors)
	waited := make([]model.Collector, 0, len(collectors))
	for _, collector := range collectors {
		waiter, ok := collector.(model.Waiting)
		if !ok {
			continue
		}
		waiter.Wait()
		waited = append(waited, collector)
	}
	return append(errs, model.Run(ctx, data, waited)...)
}

func writeHTML(path string, data *model.Data, selection model.Selection) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	report := html.New(data)
	report.Selection = selection
	if err := report.Fprint(file); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
