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

package tui

import (
	"errors"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/refansa/whatchamacallit/cmd/flags"
	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/model"
	tuimodel "github.com/refansa/whatchamacallit/internal/tui"
	"github.com/refansa/whatchamacallit/internal/version"
	"github.com/spf13/cobra"
)

var shortMessage = "Interactive text interface"
var longMessage = `Browse the collected data in a full screen text interface.`

var (
	keymapName     string
	refreshSeconds int
)

var TuiCmd = &cobra.Command{
	Use:     "tui",
	Short:   shortMessage,
	Long:    longMessage,
	Version: version.Version(),
	RunE:    run,
}

func init() {
	TuiCmd.Flags().StringVar(&keymapName, "keymap", "arrows", "keymap: arrows, emacs, inverted-t, or vim")
	TuiCmd.Flags().IntVar(&refreshSeconds, "refresh", 1, "refresh interval in seconds")
}

func run(cmd *cobra.Command, _ []string) error {
	cfg, err := config.Load(config.Overrides{})
	if err != nil {
		return err
	}
	if cmd.Flags().Changed("refresh") {
		cfg.RefreshSeconds = refreshSeconds
	}
	if cfg.RefreshSeconds < 1 {
		return errors.New("--refresh must be at least 1 second")
	}

	data := &model.Data{}
	data.Selection = flags.SelectionFromBase(cmd, cfg.Selection)
	collectors := collect.All(&cfg)
	for _, err := range model.Run(cmd.Context(), data, collectors) {
		cmd.PrintErrln(err)
	}
	selection := flags.ApplySelectionFrom(cmd, data, cfg.Selection)

	ui, err := tuimodel.New(
		data,
		collectors,
		selection,
		keymapName,
		time.Duration(cfg.RefreshSeconds)*time.Second,
	)
	if err != nil {
		return err
	}
	ui.SetTab(cfg.DefaultTab)
	env := config.Environ()
	ui.SetStyles(tuimodel.DetectStyles(env, tuimodel.DetectDarkBackground(env)))

	program := tea.NewProgram(ui, tea.WithContext(cmd.Context()))
	_, err = program.Run()
	if errors.Is(err, tea.ErrProgramKilled) {
		if contextErr := cmd.Context().Err(); contextErr != nil {
			return contextErr
		}
	}
	return err
}
