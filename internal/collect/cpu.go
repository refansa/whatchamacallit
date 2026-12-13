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

// Reference documentation:
// https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html
// https://www.amd.com/system/files/TechDocs/24594.pdf

import (
	"context"
	"errors"
	"math"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/format"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/privilege"
	"github.com/refansa/whatchamacallit/pkg/cache"
	"github.com/refansa/whatchamacallit/pkg/cpufreq"
	"github.com/refansa/whatchamacallit/pkg/cpuid"
	"github.com/refansa/whatchamacallit/pkg/cpuusage"
	"github.com/refansa/whatchamacallit/pkg/dmi"
	"github.com/refansa/whatchamacallit/pkg/hwmon"
	"github.com/refansa/whatchamacallit/pkg/topology"
)

// Reference documentation:
// https://www.amd.com/system/files/TechDocs/55901_1.04_PPR.pdf
// https://github.com/anrieff/libcpuid/blob/master/libcpuid/rdmsr.c

const (
	voltageCPU       = 0
	voltageMSR       = 0xC0010000
	cpuVidShift      = 32
	cpuVidMask       = 0x3F
	cpuVidBase       = 1.55
	cpuVidStep       = 0.0125
	usageWarmupDelay = 100 * time.Millisecond
)

type CPU struct {
	Vendor       func() cpuid.Vendor
	Leaf1        func() (uint32, bool)
	Brand        func() (string, string)
	ARM          func() cpuid.ArmIdentity
	Instructions func(threads, cores int) string
	DMI          func() (*dmi.Table, error)
	Topology     func() (topology.Topology, error)
	Usage        func() (float64, error)
	Temperature  func(core int) (float64, error)
	Voltage      func() (float64, error)
	Caches       func() ([]cache.Level, error)
	Current      func(core int) (float64, string, error)
	Bus          func() (float64, error)
	MinMax       func(core int) (float64, float64, error)
	Unit         format.TemperatureUnit
	Decimal      bool
	Warmup       bool
	WarmupDelay  time.Duration
	usageReady   bool
}

func NewCPU() *CPU {
	sampler := cpuusage.NewSampler()
	return &CPU{
		Vendor:       cpuid.DetectVendor,
		Leaf1:        cpuid.Leaf1,
		Brand:        cpuid.Brand,
		ARM:          cpuid.ReadArmIdentity,
		Instructions: cpuid.InstructionSet,
		DMI:          dmi.Read,
		Topology:     topology.Read,
		Usage:        sampler.Sample,
		Temperature:  hwmon.Temperature,
		Voltage:      hwmon.Voltage,
		Caches:       cache.Read,
		Current:      cpufreq.Current,
		Bus:          cpufreq.NewBus(0, true, true),
		MinMax:       cpufreq.MinMax,
		Unit:         format.Celsius,
	}
}

func NewCPUWithConfig(cfg *config.Config) *CPU {
	c := NewCPU()
	c.Bus = cpufreq.NewBus(cfg.BusClock, !cfg.DisabledSubsystem("dmi"), !cfg.DisabledSubsystem("msr"))
	c.Voltage = voltageSource(cfg)
	if cfg.DisabledSubsystem("dmi") {
		c.DMI = disabledDMI
	}
	if cfg.DisabledSubsystem("hwmon") {
		c.Temperature = disabledTemperature
	}
	c.Unit = cfg.TemperatureUnit
	c.Decimal = cfg.CPUIDDecimal
	return c
}

func (c *CPU) Name() string {
	return "cpu"
}

func (c *CPU) Fill(ctx context.Context, d *model.Data) error {
	frame := d.Tab("CPU").Frame("Processor")
	frame.Set("Vendor", model.Known(c.Vendor().String()))

	if arm := c.ARM(); arm.Present {
		frame.Set("Implementer", model.Known(format.CPUID(arm.Implementer, c.Decimal)))
		frame.Set("Variant", model.Known(format.CPUID(arm.Variant, c.Decimal)))
		frame.Set("Part Number", model.Known(format.CPUID(arm.Part, c.Decimal)))
		frame.Set("Revision", model.Known(strconv.FormatUint(uint64(arm.Revision), 10)))
		c.fillTypes(d)
		c.fillTopology(d)
		c.fillClocks(d)
		c.fillUsage(d)
		c.fillTemperature(d)
		c.fillCaches(d)
		c.fillVoltage(d)
		return nil
	}

	leaf1, ok := c.Leaf1()
	var codename cpuid.CodenameEntry
	var codenameFound bool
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
		codename, codenameFound = cpuid.LookupCodename(c.Vendor(), displayFamily, displayModel, brand)
		frame.Set("Code Name", codenameValue(&codename, codenameFound))
		frame.Set("Package", c.packageValue(&codename, codenameFound, brand))
		frame.Set("Technology", technologyValue(&codename, codenameFound))
		if brand == "" {
			frame.Set("Specification", model.Unknown("no brand string"))
		} else {
			frame.Set("Specification", knownDetail(brand, raw))
		}
		frame.Set("Family", knownDetail(format.CPUID(baseFamily, c.Decimal), detail))
		frame.Set("Disp. Family", knownDetail(format.CPUID(displayFamily, c.Decimal), detail))
		frame.Set("Model", knownDetail(format.CPUID(baseModel, c.Decimal), detail))
		frame.Set("Disp. Model", knownDetail(format.CPUID(displayModel, c.Decimal), detail))
		frame.Set("Stepping", knownDetail(strconv.FormatUint(uint64(cpuid.Stepping(leaf1)), 10), detail))
	}
	c.fillTypes(d)
	c.fillTopology(d)
	c.fillInstructions(d)
	c.fillClocks(d)
	c.fillUsage(d)
	c.fillTemperature(d)
	c.fillCaches(d)
	c.fillVoltage(d)
	return nil
}

func (c *CPU) fillTopology(d *model.Data) {
	frame := d.Tab("CPU").Frame("Count")
	value, err := c.Topology()
	if err == nil && value.Cores > 0 {
		cores := value.Cores
		threads := value.Threads
		if selected, ok := selectedType(&value, d.Selection.Type); ok {
			cores = selected.Cores
			threads = selected.Threads
		}
		if threads <= 0 {
			threads = runtime.NumCPU()
		}
		frame.Set("Cores", model.Known(strconv.Itoa(cores)))
		frame.Set("Threads", model.Known(strconv.Itoa(threads)))
		return
	}
	cores := model.Known(strconv.Itoa(runtime.NumCPU()))
	if err != nil {
		cores.Detail = err.Error()
	} else {
		cores.Detail = "topology returned no cores"
	}
	frame.Set("Cores", cores)
	frame.Set("Threads", model.Known(strconv.Itoa(runtime.NumCPU())))
}

func (c *CPU) fillTypes(d *model.Data) {
	topo, err := c.Topology()
	if err != nil {
		return
	}
	tab := d.Tab("CPU")
	next := 0
	frames := tab.Frames[:0]
	for _, frame := range tab.Frames {
		if frame.Kind != model.KindCPUType {
			frames = append(frames, frame)
			continue
		}
		if next >= len(topo.Types) {
			continue
		}
		frames = append(frames, typeFrame(next, topo.Types[next]))
		next++
	}
	for ; next < len(topo.Types); next++ {
		frames = append(frames, typeFrame(next, topo.Types[next]))
	}
	tab.Frames = frames
}

func typeFrame(index int, coreType topology.CoreType) model.Frame {
	frame := model.CPUTypeFrame(index, coreType.Purpose, nil)
	frame.Set("Cores", model.Known(strconv.Itoa(coreType.Cores)))
	frame.Set("Threads", model.Known(strconv.Itoa(coreType.Threads)))
	return frame
}

func selectedType(topo *topology.Topology, index int) (topology.CoreType, bool) {
	if len(topo.Types) == 0 {
		return topology.CoreType{}, false
	}
	if index < 0 || index >= len(topo.Types) {
		index = 0
	}
	return topo.Types[index], true
}

func (c *CPU) selectedCore(d *model.Data) int {
	core := d.Selection.Core
	if core == model.AllFrames {
		core = 0
	}
	topo, err := c.Topology()
	if err != nil {
		return core
	}
	selected, ok := selectedType(&topo, d.Selection.Type)
	if !ok {
		return core
	}
	return selected.FirstCPU + core
}

func (c *CPU) fillUsage(d *model.Data) {
	frame := d.Tab("CPU").Frame("Clocks")
	if c.Warmup && !c.usageReady {
		_, _ = c.Usage()
		delay := c.WarmupDelay
		if delay <= 0 {
			delay = usageWarmupDelay
		}
		time.Sleep(delay)
		c.usageReady = true
	}
	value, err := c.Usage()
	if err != nil {
		frame.Set("Usage", model.Unknown(err.Error()))
		return
	}
	if !c.usageReady {
		c.usageReady = true
		if value == 0 {
			frame.Set("Usage", model.Unknown("needs two samples"))
			return
		}
	}
	frame.Set("Usage", model.Known(format.Percent(value)))
}

func (c *CPU) fillTemperature(d *model.Data) {
	frame := d.Tab("CPU").Frame("Processor")
	value, err := c.Temperature(c.selectedCore(d))
	if err != nil {
		if errors.Is(err, hwmon.ErrNoThermalZone) {
			frame.Set("Temp.", model.Unavailable("no ACPI thermal zone on this platform"))
			return
		}
		frame.Set("Temp.", failed(err))
		return
	}
	frame.Set("Temp.", model.Known(format.Temperature(value, c.Unit)))
}

func (c *CPU) fillInstructions(d *model.Data) {
	topo, err := c.Topology()
	if err != nil {
		return
	}
	frame := d.Tab("CPU").Frame("Processor")
	frame.Set("Instructions", model.Known(c.Instructions(topo.Threads, topo.Cores)))
}

func (c *CPU) fillCaches(d *model.Data) {
	levels, err := c.Caches()
	if err != nil {
		return
	}
	frame := d.Tab("CPU").Frame("Processor")
	for _, level := range levels {
		if level.SizeKB <= 0 {
			continue
		}
		switch level.Depth {
		case l1Depth:
			name := "L1 Data"
			if level.Kind == cache.Instruction {
				name = "L1 Instruction"
			}
			frame.Set(name, model.Known(format.CacheShort(level.Instances, level.SizeKB, "KB", level.Assoc)))
		case l2Depth:
			if level.Kind != cache.Unified {
				continue
			}
			frame.Set("L2", model.Known(format.CacheShort(level.Instances, level.SizeKB, "KB", level.Assoc)))
		case l3Depth:
			if level.Kind != cache.Unified {
				continue
			}
			frame.Set("L3", model.Known(format.CacheShort(level.Instances, level.SizeKB/bytesPerMegabyte, "MB", level.Assoc)))
		}
	}
}

func (c *CPU) fillVoltage(d *model.Data) {
	frame := d.Tab("CPU").Frame("Processor")
	value, err := c.Voltage()
	if err != nil {
		if runtime.GOOS == "windows" {
			frame.Set("Voltage", model.Unavailable("no user-mode source"))
			return
		}
		frame.Set("Voltage", failed(err))
		return
	}
	frame.Set("Voltage", model.Known(format.Voltage(value)))
}

func voltageSource(cfg *config.Config) func() (float64, error) {
	if cfg.ForcesFallback("volt") {
		return hwmon.Voltage
	}
	return func() (float64, error) {
		client := privilege.NewClient()
		if client.Available() {
			raw, err := client.ReadMSR(voltageCPU, voltageMSR)
			if err == nil {
				return cpuVidBase - cpuVidStep*float64((raw>>cpuVidShift)&cpuVidMask), nil
			}
		}
		return hwmon.Voltage()
	}
}

func (c *CPU) fillClocks(d *model.Data) {
	frame := d.Tab("CPU").Frame("Clocks")
	coreIndex := c.selectedCore(d)
	core, detail, coreErr := c.Current(coreIndex)
	bus, busErr := c.Bus()
	var coreValue model.Value
	if coreErr != nil {
		coreValue = failed(coreErr)
	} else {
		coreValue = model.Known(format.MHzInt(core))
		if detail != "" {
			coreValue.Detail = detail
		}
	}
	frame.Set("Core Speed", coreValue)
	frame.Set("Multiplier", c.multiplierValue(coreIndex, core, coreErr, bus, busErr))
	var busValue model.Value
	switch {
	case busErr != nil:
		busValue = failed(busErr)
	case bus <= 0:
		busValue = model.Unknown("no bus clock")
	default:
		busValue = model.Known(format.MHz(bus))
	}
	frame.Set("Bus Speed", busValue)
}

func (c *CPU) multiplierValue(coreIndex int, core float64, coreErr error, bus float64, busErr error) model.Value {
	if coreErr != nil {
		return failed(coreErr)
	}
	if busErr != nil {
		return failed(busErr)
	}
	if bus <= 0 {
		return model.Unknown("no bus clock")
	}
	minimum, maximum, err := c.MinMax(coreIndex)
	if err != nil {
		minimum, maximum = 0, 0
	} else {
		minimum /= bus
		maximum /= bus
	}
	current := float64(int(math.Round(core))) / bus
	value := format.Multiplier(current, minimum, maximum)
	if value == "" {
		return model.Unknown("no core speed")
	}
	return model.Known(value)
}

var x86IdentityLabels = []string{
	"Family",
	"Disp. Family",
	"Model",
	"Disp. Model",
	"Stepping",
}

func (c *CPU) packageValue(codename *cpuid.CodenameEntry, codenameFound bool, brand string) model.Value {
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
	return model.Unknown("no socket data for this CPU")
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

func codenameValue(codename *cpuid.CodenameEntry, found bool) model.Value {
	if !found {
		return model.Unknown("no codename entry for this CPU")
	}
	return model.Known(codename.Name)
}

func technologyValue(codename *cpuid.CodenameEntry, found bool) model.Value {
	if !found {
		return model.Unknown("no technology for this CPU")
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
