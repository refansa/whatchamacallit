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

	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/version"
)

type About struct{}

func NewAbout() About {
	return About{}
}

func (c About) Name() string {
	return "about"
}

func (c About) Fill(ctx context.Context, d *model.Data) error {
	frame := d.Tab("About").Frame("About")
	frame.Set("Version", model.Known(version.Version()))
	frame.Set("Author", model.Known(version.Author()))
	frame.Set("Site", model.Known(version.Site()))

	licenseFrame := d.Tab("About").Frame("License")
	licenseFrame.Set("Copyright", model.Known(version.Copyright()))
	licenseFrame.Set("License", model.Known("This software is distributed under the terms of "+version.License()))
	licenseFrame.Set("Warranty", model.Known(version.Warranty()))
	return nil
}
