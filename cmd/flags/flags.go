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
	typeIndex, _ := cmd.Flags().GetInt("type")
	coreIndex, _ := cmd.Flags().GetInt("core")
	stickIndex, _ := cmd.Flags().GetInt("stick")
	gpuIndex, _ := cmd.Flags().GetInt("gpu")
	return model.Selection{
		Type:  typeIndex,
		Core:  coreIndex,
		Stick: stickIndex,
		GPU:   gpuIndex,
	}
}

func ApplySelection(cmd *cobra.Command, data *model.Data) model.Selection {
	selection, warnings := model.ClampSelection(data, SelectionFrom(cmd))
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
