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

type labelRef struct {
	Tab   string
	Label string
}

func label(tab, name string) labelRef {
	return labelRef{
		Tab:   tab,
		Label: name,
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

var detailSectionDescriptions = map[fieldRef]string{
	ref("Motherboard", "Motherboard", "Model"): "The model name of the motherboard.",
	ref("Motherboard", "Chipset", "Model"):     "The model name of the chipset, the chip that connects the processor to peripherals and I/O.",
}

var detailDescriptions = map[labelRef]string{
	label("CPU", "Vendor"):                       "The vendor that designed the processor, such as Intel, AMD, or Arm.",
	label("CPU", "Implementer"):                  "The company that designed the processor core. Arm processors report it; x86 processors do not.",
	label("CPU", "Variant"):                      "The architecture revision of an Arm processor core.",
	label("CPU", "Part Number"):                  "The model number Arm assigns to a processor core design.",
	label("CPU", "Revision"):                     "The minor revision of an Arm processor core.",
	label("CPU", "Code Name"):                    "The development name of the processor's microarchitecture, such as Zen 4 or Raptor Lake.",
	label("CPU", "Package"):                      "The physical socket or package the processor plugs into.",
	label("CPU", "Technology"):                   "The semiconductor manufacturing process the processor was built on, usually given in nanometers.",
	label("CPU", "Specification"):                "The full marketing name of the processor, including its model and clock speed.",
	label("CPU", "Family"):                       "The processor family, a broad identifier for the generation it belongs to.",
	label("CPU", "Disp. Family"):                 "The display family, the family number software uses to identify the processor's generation after accounting for extended family bits.",
	label("CPU", "Model"):                        "The model number within the processor family.",
	label("CPU", "Disp. Model"):                  "The display model, the model number software uses to identify the exact processor design after accounting for extended model bits.",
	label("CPU", "Stepping"):                     "A silicon revision of the processor, where a later stepping usually includes hardware fixes.",
	label("CPU", "Temp."):                        "The current temperature of the processor, usually in degrees Celsius.",
	label("CPU", "Instructions"):                 "The instruction set extensions the processor supports, such as SSE2, AVX2, or NEON.",
	label("CPU", "L1 Data"):                      "The size of the level 1 data cache, the fastest cache that holds data the core is working on.",
	label("CPU", "L1 Instruction"):               "The size of the level 1 instruction cache, which holds the machine code the core executes.",
	label("CPU", "L2"):                           "The size of the level 2 cache, the second level of cache between the cores and main memory.",
	label("CPU", "L3"):                           "The size of the level 3 cache, the largest cache on the processor and usually shared by its cores.",
	label("CPU", "Voltage"):                      "The voltage supplied to the processor cores, usually in volts.",
	label("CPU", "Cores"):                        "The number of physical cores in the processor or core type.",
	label("CPU", "Threads"):                      "The number of logical processors, equal to the core count times the number of threads each core can run.",
	label("CPU", "Core Speed"):                   "The current clock speed of the processor core, usually in megahertz or gigahertz.",
	label("CPU", "Multiplier"):                   "The ratio of the core clock to the base clock, which sets the core's operating frequency.",
	label("CPU", "Bus Speed"):                    "The base clock of the processor, the reference frequency the other clocks are derived from.",
	label("CPU", "Usage"):                        "The percentage of processor time spent working rather than sitting idle.",
	label("Caches", "Size"):                      "The capacity of the cache level, along with how many identical caches exist and their associativity.",
	label("Caches", "Associativity"):             "The number of ways each cache set is divided into, which sets how flexibly data can be stored.",
	label("Caches", "Line Size"):                 "The number of bytes a cache reads or writes at once, known as the cache line size.",
	label("Caches", "Speed"):                     "The measured read bandwidth of the cache, usually in megabytes per second.",
	label("Caches", "Selected"):                  "The cache test currently selected, which sets the memory span the benchmark reads.",
	label("Motherboard", "Manufacturer"):         "The company that made the motherboard.",
	label("Motherboard", "Revision"):             "The hardware revision of the motherboard, which distinguishes board versions.",
	label("Motherboard", "Brand"):                "The company that made the firmware installed on the motherboard.",
	label("Motherboard", "Version"):              "The version of the firmware installed on the motherboard.",
	label("Motherboard", "Date"):                 "The release date of the installed firmware.",
	label("Motherboard", "ROM Size"):             "The capacity of the firmware chip that stores the BIOS or UEFI code.",
	label("Motherboard", "EFI PK"):               "The Platform Key, the top-level signing key that controls Secure Boot on the machine.",
	label("Motherboard", "Vendor"):               "The company that made the chipset.",
	label("Memory", "Manufacturer"):              "The company that made the memory module.",
	label("Memory", "Part Number"):               "The manufacturer's part number for the memory module.",
	label("Memory", "Type"):                      "The generation of memory technology the module uses, such as DDR4 or DDR5.",
	label("Memory", "Type Detail"):               "Additional technical attributes of the module, such as whether it is unbuffered, registered, or error-correcting.",
	label("Memory", "Device Locator"):            "The label of the memory slot the module is installed in.",
	label("Memory", "Bank Locator"):              "The label of the memory bank the slot belongs to.",
	label("Memory", "Size"):                      "The capacity of the memory module, such as 8 GB or 16 GB.",
	label("Memory", "Rank"):                      "The number of ranks of memory chips on the module, which affects how the memory controller addresses it.",
	label("Memory", "Speed"):                     "The data rate the module is rated for, usually in megatransfers per second.",
	label("Memory", "Voltage"):                   "The nominal operating voltage of the memory module.",
	label("System", "Operating System Platform"): "The operating system family the machine runs.",
	label("System", "Name"):                      "The name and version of the operating system installed on the machine.",
	label("System", "Kernel"):                    "The version of the operating system kernel, the core that manages hardware and processes.",
	label("System", "Hostname"):                  "The name the computer uses on a network.",
	label("System", "Uptime"):                    "How long the computer has been running since it last booted.",
	label("System", "Used"):                      "The amount of memory currently in use by the operating system and running programs.",
	label("System", "Buffers"):                   "The amount of memory the kernel keeps for temporary disk and device buffers.",
	label("System", "Cached"):                    "The amount of memory the kernel uses to cache file data for faster access.",
	label("System", "Free"):                      "The amount of memory available to programs without swapping.",
	label("System", "Swap"):                      "The amount of swap space or page file in use, which is disk space used as overflow for memory.",
	label("System", "UEFI Boot"):                 "Whether the computer booted with UEFI, the modern firmware interface, instead of the legacy BIOS.",
	label("System", "Secure Boot"):               "Whether Secure Boot is enabled, a firmware feature that only runs signed operating system loaders.",
	label("System", "HVCI (Windows Only)"):       "Hypervisor-enforced Code Integrity (also called Memory Integrity), a security feature that checks kernel code before it runs.",
	label("Graphics", "Vendor"):                  "The company that made the graphics adapter.",
	label("Graphics", "Driver"):                  "The software driver the operating system uses to talk to the graphics adapter.",
	label("Graphics", "UMD Version"):             "The version of the user-mode driver, the part of the graphics driver that runs alongside applications.",
	label("Graphics", "Model"):                   "The model name of the graphics adapter.",
	label("Graphics", "Compute Unit"):            "A processing block inside the GPU that contains many shader cores; the count shows how many the adapter has.",
	label("Graphics", "Device ID"):               "The identifier of the specific graphics chip.",
	label("Graphics", "VBIOS"):                   "The version of the firmware stored on the graphics card.",
	label("Graphics", "Interface"):               "The link between the graphics adapter and the motherboard, usually PCI Express, with its generation and width.",
	label("Graphics", "Temperature"):             "The current temperature of the graphics processor, usually in degrees Celsius.",
	label("Graphics", "Usage"):                   "The percentage of the GPU's processing time that is busy.",
	label("Graphics", "Core Voltage"):            "The voltage supplied to the graphics processor.",
	label("Graphics", "Power Avg"):               "The average power the graphics card draws, usually in watts.",
	label("Graphics", "Core Clock"):              "The current clock speed of the graphics processor.",
	label("Graphics", "Memory Clock"):            "The current clock speed of the graphics card's memory.",
	label("Graphics", "Memory"):                  "The amount of video memory (VRAM) on the graphics card, used for textures and frame buffers.",
	label("Graphics", "Resizable BAR"):           "A feature that lets the processor reach all of the graphics card's memory instead of a small window of it.",
	label("Graphics", "OpenGL"):                  "The version of the OpenGL graphics API available on the machine.",
	label("Graphics", "Vulkan"):                  "The version of the Vulkan graphics API available on the machine.",
	label("Graphics", "OpenCL"):                  "The version of the OpenCL compute API available on the machine.",
	label("Graphics", "Vulkan Ray Tracing"):      "Whether the Vulkan API can use hardware ray tracing on the graphics adapter.",
	label("Graphics", "Bus"):                     "The location of the adapter on the PCI bus, given as bus, device, and function numbers.",
	label("Bench", "Test"):                       "The benchmark's workload mode, either Fast or Slow.",
	label("Bench", "Threads"):                    "The number of processor threads the benchmark uses.",
	label("Bench", "Duration"):                   "How long the benchmark runs.",
	label("Bench", "State"):                      "Whether the benchmark is currently running.",
	label("Bench", "Score"):                      "The number of primes the benchmark has found, which measures processor throughput.",
	label("Bench", "Time Remaining"):             "How much time is left in the benchmark run.",
	label("About", "Version"):                    "The version of the program.",
	label("About", "Author"):                     "The person or organization that created the program.",
	label("About", "Site"):                       "The project's website.",
	label("About", "Copyright"):                  "The copyright notice for the program.",
	label("About", "License"):                    "The license under which the program is distributed.",
	label("About", "Warranty"):                   "The warranty terms that come with the program.",
	label("User", "Username"):                    "The name the user logs in with.",
	label("User", "Display Name"):                "The user's full name, as recorded in the account.",
	label("User", "User ID (UID)"):               "The number the operating system uses to identify the account; on Windows it is a security identifier (SID) instead.",
	label("User", "Group ID (GID)"):              "The identifier of the user's primary group.",
	label("User", "Home Directory"):              "The folder that holds the user's personal files.",
}

func lookupDetail(ref fieldRef) DetailMeta {
	value, ok := detailRegistry[ref]
	if !ok {
		value.Source = "collector:" + ref.Tab
		value.ReadPath = "collector"
	}
	value.Description = detailSectionDescriptions[ref]
	if value.Description == "" {
		value.Description = detailDescriptions[label(ref.Tab, ref.Label)]
	}
	return value
}
