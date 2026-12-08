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
	"strconv"
	"strings"

	"github.com/refansa/whatchamacallit/internal/format"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/cpuid"
	"github.com/refansa/whatchamacallit/pkg/dmi"
)

type CPU struct {
	Vendor func() cpuid.Vendor
	Leaf1  func() (uint32, bool)
	Brand  func() (string, string)
	ARM    func() cpuid.ArmIdentity
	DMI    func() (*dmi.Table, error)
}

func NewCPU() CPU {
	return CPU{
		Vendor: cpuid.DetectVendor,
		Leaf1:  cpuid.Leaf1,
		Brand:  cpuid.Brand,
		ARM:    cpuid.ReadArmIdentity,
		DMI:    dmi.Read,
	}
}

func (c CPU) Name() string {
	return "cpu"
}

func (c CPU) Fill(ctx context.Context, d *model.Data) error {
	frame := d.Tab("CPU").Frame("Processor")
	frame.Set("Vendor", model.Known(c.Vendor().String()))

	if arm := c.ARM(); arm.Present {
		frame.Set("Implementer", model.Known(format.CPUID(arm.Implementer, false)))
		frame.Set("Variant", model.Known(format.CPUID(arm.Variant, false)))
		frame.Set("Part Number", model.Known(format.CPUID(arm.Part, false)))
		frame.Set("Revision", model.Known(strconv.FormatUint(uint64(arm.Revision), 10)))
		return nil
	}

	leaf1, ok := c.Leaf1()
	if !ok {
		for _, name := range x86IdentityLabels {
			frame.Set(name, model.Unknown("CPUID unavailable"))
		}
	} else {
		baseFamily := cpuid.BaseFamily(leaf1)
		baseModel := cpuid.BaseModel(leaf1)
		displayFamily := cpuid.DisplayFamily(baseFamily, cpuid.ExtendedFamily(leaf1))
		displayModel := cpuid.DisplayModel(baseModel, cpuid.ExtendedModel(leaf1))
		detail := detailFor(leaf1)
		brand, raw := c.Brand()
		codename, codenameFound := cpuid.LookupCodename(c.Vendor(), displayFamily, displayModel, brand)
		frame.Set("Code Name", codenameValue(codename, codenameFound))
		frame.Set("Package", c.packageValue(codename, codenameFound, brand))
		frame.Set("Technology", technologyValue(codename, codenameFound))
		if brand == "" {
			frame.Set("Specification", model.Unknown("no brand string"))
		} else {
			frame.Set("Specification", knownDetail(brand, raw))
		}
		frame.Set("Family", knownDetail(format.CPUID(baseFamily, false), detail))
		frame.Set("Disp. Family", knownDetail(format.CPUID(displayFamily, false), detail))
		frame.Set("Model", knownDetail(format.CPUID(baseModel, false), detail))
		frame.Set("Disp. Model", knownDetail(format.CPUID(displayModel, false), detail))
		frame.Set("Stepping", knownDetail(strconv.FormatUint(uint64(cpuid.Stepping(leaf1)), 10), detail))
	}
	return nil
}

var x86IdentityLabels = []string{
	"Family",
	"Disp. Family",
	"Model",
	"Disp. Model",
	"Stepping",
}

func (c CPU) packageValue(codename cpuid.CodenameEntry, codenameFound bool, brand string) model.Value {
	if table, err := c.DMI(); err == nil {
		if processor, ok := table.Processor(); ok && usableSocket(processor.Socket) {
			return model.Known(processor.Socket)
		}
	}
	if codenameFound {
		if socket, ok := cpuid.SocketFor(c.Vendor(), codename.Name, brand); ok {
			return model.Known(socket)
		}
	}
	return model.Known("")
}

func usableSocket(socket string) bool {
	if socket == "" {
		return false
	}
	for _, rejected := range []string{
		"CPU",
		"Microprocessor",
		"SOCKET 0",
	} {
		if strings.Contains(socket, rejected) {
			return false
		}
	}
	return true
}

func codenameValue(codename cpuid.CodenameEntry, found bool) model.Value {
	if !found {
		return model.Known("unknown")
	}
	return model.Known(codename.Name)
}

func technologyValue(codename cpuid.CodenameEntry, found bool) model.Value {
	if !found {
		return model.Known("")
	}
	return model.Known(codename.Technology)
}

func detailFor(leaf1 uint32) string {
	return "leaf1=0x" + strconv.FormatUint(uint64(leaf1), 16)
}

func knownDetail(text, detail string) model.Value {
	value := model.Known(text)
	value.Detail = detail
	return value
}
