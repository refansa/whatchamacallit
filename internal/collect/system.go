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
	"os"

	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/sysinfo"
)

type System struct {
	OSName     func() string
	Kernel     func() string
	Hostname   func() (string, error)
	Uptime     func() (uint64, error)
	Memory     func() (sysinfo.Memory, error)
	UEFIBoot   func() bool
	SecureBoot func() bool
	HVCI       func() bool
}

func NewSystem() System {
	return System{
		OSName:     sysinfo.GetOSName,
		Kernel:     sysinfo.GetKernel,
		Hostname:   os.Hostname,
		Uptime:     sysinfo.GetUptime,
		Memory:     sysinfo.GetMemory,
		UEFIBoot:   sysinfo.IsUEFIBoot,
		SecureBoot: sysinfo.IsSecureBoot,
		HVCI:       sysinfo.IsHVCI,
	}
}

func (c System) Name() string {
	return "system"
}

func (c System) Fill(ctx context.Context, d *model.Data) error {
	var firstErr error

	system := d.Tab("System").Frame("Operating System")
	system.Set("Name", model.Known(c.OSName()))
	system.Set("Kernel", model.Known(c.Kernel()))

	hostname, err := c.Hostname()
	if err != nil {
		system.Set("Hostname", failed(err))
		if firstErr == nil {
			firstErr = err
		}
	} else {
		system.Set("Hostname", model.Known(hostname))
	}

	seconds, err := c.Uptime()
	if err != nil {
		system.Set("Uptime", failed(err))
		if firstErr == nil {
			firstErr = err
		}
	} else {
		system.Set("Uptime", model.Known(sysinfo.FormatUptime(seconds)))
	}

	memoryFrame := d.Tab("System").Frame("Memory")
	memory, err := c.Memory()
	if err != nil {
		for _, name := range memoryLabels {
			memoryFrame.Set(name, failed(err))
		}
		if firstErr == nil {
			firstErr = err
		}
	} else {
		fillMemory(memoryFrame, memory)
	}

	firmware := d.Tab("System").Frame("Firmware")
	firmware.Set("UEFI Boot", model.KnownFlag(c.UEFIBoot()))
	firmware.Set("Secure Boot", model.KnownFlag(c.SecureBoot()))
	firmware.Set("HVCI (Windows Only)", model.KnownFlag(c.HVCI()))
	return firstErr
}
