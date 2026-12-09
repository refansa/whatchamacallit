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
	"strings"

	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/spf13/cobra"
)

func SelectionFrom(cmd *cobra.Command) model.Selection {
	return SelectionFromBase(cmd, model.Selection{})
}

func SelectionFromBase(cmd *cobra.Command, base model.Selection) model.Selection {
	selection := base
	if cmd.Flags().Changed("type") {
		selection.Type, _ = cmd.Flags().GetInt("type")
	}
	if cmd.Flags().Changed("core") {
		selection.Core, _ = cmd.Flags().GetInt("core")
	}
	if cmd.Flags().Changed("stick") {
		selection.Stick, _ = cmd.Flags().GetInt("stick")
	}
	if cmd.Flags().Changed("gpu") {
		selection.GPU, _ = cmd.Flags().GetInt("gpu")
	}
	return selection
}

func ApplySelection(cmd *cobra.Command, data *model.Data) model.Selection {
	return ApplySelectionFrom(cmd, data, model.Selection{})
}

func ApplySelectionFrom(cmd *cobra.Command, data *model.Data, base model.Selection) model.Selection {
	selection, warnings := model.ClampSelection(data, SelectionFromBase(cmd, base))
	for _, warning := range warnings {
		if !changed(cmd, warning) {
			continue
		}
		cmd.PrintErrln(warning)
	}
	return selection
}

func changed(cmd *cobra.Command, warning string) bool {
	name := strings.TrimPrefix(strings.SplitN(warning, ":", 2)[0], "--")
	return cmd.Flags().Changed(name)
}
