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

package flags

import (
	"bytes"
	"strings"
	"testing"

	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/spf13/cobra"
)

func selectionFixture() *model.Data {
	return &model.Data{
		Tabs: []model.Tab{
			{
				Name: "CPU",
				Frames: []model.Frame{
					model.CPUTypeFrame(0, "P-core", nil),
					model.CPUTypeFrame(1, "E-core", nil),
				},
			},
			{
				Name: "Memory",
				Frames: []model.Frame{
					model.DIMMFrame(0, nil),
					model.DIMMFrame(1, nil),
				},
			},
			{
				Name: "Graphics",
				Frames: []model.Frame{
					model.CardFrame(0, nil),
					model.CardFrame(1, nil),
				},
			},
		},
	}
}

func parsedCommand(t *testing.T, args ...string) (*cobra.Command, *bytes.Buffer) {
	t.Helper()

	cmd := &cobra.Command{
		Use:  "report",
		RunE: func(*cobra.Command, []string) error { return nil },
	}
	errOut := &bytes.Buffer{}
	cmd.SetErr(errOut)
	cmd.Flags().Int("type", model.AllFrames, "")
	cmd.Flags().Int("core", model.AllFrames, "")
	cmd.Flags().Int("stick", model.AllFrames, "")
	cmd.Flags().Int("gpu", model.AllFrames, "")
	cmd.SetArgs(args)
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	return cmd, errOut
}

func TestSelectionFlags(t *testing.T) {
	cmd, errOut := parsedCommand(t, "--type", "1", "--stick", "99", "--gpu", "1")
	selection := ApplySelection(cmd, selectionFixture())

	if selection.Type != 1 || selection.Stick != model.AllFrames || selection.GPU != 1 {
		t.Fatalf("selection = %+v", selection)
	}
	diagnostics := errOut.String()
	if !strings.Contains(diagnostics, "--stick") || !strings.Contains(diagnostics, "(99)") {
		t.Errorf("diagnostics = %q", diagnostics)
	}
	if strings.Contains(diagnostics, "--type") {
		t.Errorf("in-range flag warned: %q", diagnostics)
	}
}

func TestSelectionFlagsStaySilentWhenUnset(t *testing.T) {
	cmd, errOut := parsedCommand(t)
	ApplySelection(cmd, &model.Data{})
	if errOut.Len() != 0 {
		t.Fatalf("diagnostics = %q", errOut.String())
	}
}

func TestSelectionFlagsWarnWithoutFrames(t *testing.T) {
	cmd, errOut := parsedCommand(t, "--gpu", "1")
	selection := ApplySelection(cmd, &model.Data{})
	if selection.GPU != model.AllFrames {
		t.Fatalf("gpu = %d, want %d", selection.GPU, model.AllFrames)
	}
	if !strings.Contains(errOut.String(), "--gpu") {
		t.Fatalf("diagnostics = %q", errOut.String())
	}
}
