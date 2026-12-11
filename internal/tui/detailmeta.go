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

type DetailMeta struct {
	Source      string
	ReadPath    string
	Description string
}

func ref(tab, section, label string) fieldRef {
	return fieldRef{
		Tab:     tab,
		Section: section,
		Label:   label,
	}
}

func meta(source, readPath string) DetailMeta {
	return DetailMeta{
		Source:   source,
		ReadPath: readPath,
	}
}

var detailRegistry = map[fieldRef]DetailMeta{
	ref("CPU", "Processor", "Vendor"):                    meta("CPUID 0x0", "cpuid(0x0)"),
	ref("CPU", "#0 P-core", "Cores"):                     meta("sysfs", "/sys/devices/system/cpu"),
	ref("CPU", "Count", "Cores"):                         meta("sysfs", "/sys/devices/system/cpu"),
	ref("CPU", "Count", "Threads"):                       meta("sysfs", "/sys/devices/system/cpu"),
	ref("CPU", "Clocks", "Core Speed"):                   meta("MSR", "msr"),
	ref("CPU", "Clocks", "Bus Speed"):                    meta("MSR", "msr"),
	ref("CPU", "Clocks", "Usage"):                        meta("proc", "/proc/stat"),
	ref("Caches", "L1 Cache", "Size"):                    meta("CPUID 0x4", "cpuid(0x4)"),
	ref("Caches", "Test", "Selected"):                    meta("config", "cache_test"),
	ref("Caches", "L2", "Size"):                          meta("CPUID 0x4", "cpuid(0x4)"),
	ref("Motherboard", "Motherboard", "Manufacturer"):    meta("DMI", "dmi"),
	ref("Motherboard", "Motherboard", "Model"):           meta("DMI", "dmi"),
	ref("Motherboard", "Motherboard", "Revision"):        meta("DMI", "dmi"),
	ref("Motherboard", "BIOS", "Brand"):                  meta("DMI", "dmi"),
	ref("Motherboard", "BIOS", "Version"):                meta("DMI", "dmi"),
	ref("Motherboard", "BIOS", "Date"):                   meta("DMI", "dmi"),
	ref("Motherboard", "BIOS", "ROM Size"):               meta("DMI", "dmi"),
	ref("Motherboard", "Chipset", "Vendor"):              meta("DMI", "dmi"),
	ref("Motherboard", "Chipset", "Model"):               meta("DMI", "dmi"),
	ref("Memory", "Stick 0", "Size"):                     meta("DMI", "dmi"),
	ref("Memory", "Stick 0", "Type"):                     meta("DMI", "dmi"),
	ref("Memory", "Stick 1", "Size"):                     meta("DMI", "dmi"),
	ref("Memory", "Stick 1", "Type"):                     meta("DMI", "dmi"),
	ref("System", "System", "Operating System Platform"): meta("sysfs", "/etc/os-release"),
	ref("System", "System", "UEFI Boot"):                 meta("sysfs", "/sys/firmware/efi"),
	ref("System", "Operating System", "Name"):            meta("sysfs", "/etc/os-release"),
	ref("System", "Operating System", "Kernel"):          meta("sysfs", "/proc/sys/kernel/osrelease"),
	ref("System", "Operating System", "Hostname"):        meta("sysfs", "/proc/sys/kernel/hostname"),
	ref("System", "Operating System", "Uptime"):          meta("sysfs", "/proc/uptime"),
	ref("System", "Memory", "Used"):                      meta("sysfs", "/proc/meminfo"),
	ref("System", "Memory", "Free"):                      meta("sysfs", "/proc/meminfo"),
	ref("System", "Firmware", "UEFI Boot"):               meta("sysfs", "/sys/firmware/efi"),
	ref("System", "Firmware", "Secure Boot"):             meta("sysfs", "/sys/firmware/efi"),
	ref("Graphics", "Card 0", "Model"):                   meta("PCI", "pci"),
	ref("Graphics", "Card 0", "Driver"):                  meta("driver", "driver"),
	ref("Graphics", "Card 0", "Temperature"):             meta("sysfs", "hwmon"),
	ref("Graphics", "Card 1", "Model"):                   meta("PCI", "pci"),
	ref("Graphics", "Card 1", "Driver"):                  meta("driver", "driver"),
	ref("Graphics", "Card 1", "Temperature"):             meta("sysfs", "hwmon"),
	ref("Bench", "Benchmark", "Test"):                    meta("config", "bench_mode"),
	ref("Bench", "Benchmark", "Threads"):                 meta("config", "bench_threads"),
	ref("Bench", "Benchmark", "Duration"):                meta("config", "bench_duration"),
	ref("Bench", "Benchmark", "State"):                   meta("bench", "bench"),
	ref("Bench", "Benchmark", "Score"):                   meta("bench", "bench"),
	ref("Bench", "Benchmark", "Time Remaining"):          meta("bench", "bench"),
	ref("About", "About", "Version"):                     meta("build", "version"),
	ref("About", "About", "Author"):                      meta("build", "version"),
	ref("About", "About", "Site"):                        meta("build", "version"),
	ref("About", "License", "Copyright"):                 meta("build", "version"),
	ref("About", "License", "License"):                   meta("build", "version"),
	ref("About", "License", "Warranty"):                  meta("build", "version"),
	ref("User", "User", "Username"):                      meta("os/user", "user.Current"),
	ref("User", "User", "Display Name"):                  meta("os/user", "user.Current"),
	ref("User", "User", "User ID (UID)"):                 meta("os/user", "user.Current"),
	ref("User", "User", "Group ID (GID)"):                meta("os/user", "user.Current"),
	ref("User", "User", "Home Directory"):                meta("os/user", "user.Current"),
}

func lookupDetail(ref fieldRef) DetailMeta {
	value, ok := detailRegistry[ref]
	if !ok {
		value.Source = "collector:" + ref.Tab
		value.ReadPath = "collector"
	}
	if value.Description == "" {
		value.Description = defaultDescription(ref)
	}
	return value
}

func defaultDescription(ref fieldRef) string {
	if ref.Tab == "CPU" && ref.Label == "Vendor" {
		return "The vendor string reported by the processor."
	}
	return "The " + ref.Label + " value reported by the " + ref.Tab + " collector."
}
