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

package gpu

import (
	"testing"
)

const vulkanFixture = `==========
VULKANINFO
==========

Vulkan Instance Version: 1.3.275

Device Properties and Extensions:
=================================
GPU0:
VkPhysicalDeviceProperties:
---------------------------
	apiVersion        = 1.3.280 (4202824)
	driverVersion     = 2286559232 (0x884c0000)
	vendorID          = 0x10de
	deviceID          = 0x2484
	deviceName        = NVIDIA GeForce RTX 3070
	driverID          = DRIVER_ID_NVIDIA_PROPRIETARY
	driverName        = NVIDIA
	driverInfo        = 550.54.14

	VkPhysicalDevicePCIBusInfoPropertiesEXT:
	----------------------------------------
		pciDomain   = 0
		pciBus      = 1
		pciDevice   = 0
		pciFunction = 0

GPU1:
VkPhysicalDeviceProperties:
---------------------------
	apiVersion        = 1.3.280 (4202824)
	driverVersion     = 25174016 (0x1802000)
	vendorID          = 0x1002
	deviceID          = 0x73bf
	deviceName        = AMD Radeon RX 6800 (RADV NAVI21)
	driverID          = DRIVER_ID_MESA_RADV
	driverName        = radv
	driverInfo        = Mesa 24.0.9

	VkPhysicalDevicePCIBusInfoPropertiesEXT:
	----------------------------------------
		pciDomain   = 0
		pciBus      = 3
		pciDevice   = 0
		pciFunction = 0
`

const vulkanNoPCIFixture = `Vulkan Instance Version: 1.3.275

GPU0:
	deviceName        = llvmpipe (LLVM 17.0.6, 256 bits)
	driverInfo        = Mesa 24.0.9
`

const openCLRawFixture = `[AMD Accelerated Parallel Processing/*] Platform Name                  AMD Accelerated Parallel Processing
[AMD Accelerated Parallel Processing/*] Platform Version               OpenCL 2.1 AMD-APP (3584.0)
[AMD Accelerated Parallel Processing/0] Device Name                     gfx1030
[AMD Accelerated Parallel Processing/0] Device Vendor ID                0x1002
[AMD Accelerated Parallel Processing/0] Driver Version                  3584.0 (HSA1.1,LC2.2)
[AMD Accelerated Parallel Processing/0] Max compute units               30
[AMD Accelerated Parallel Processing/0] Graphics IP MAJOR (AMD)         10
[AMD Accelerated Parallel Processing/0] Graphics IP MINOR (AMD)         3
[AMD Accelerated Parallel Processing/0] Device PCI bus info (KHR)       PCI-E, 0000:03:00.0

[NVIDIA CUDA/*] Platform Name                                    NVIDIA CUDA
[NVIDIA CUDA/0] Device Name                                     NVIDIA GeForce RTX 3070
[NVIDIA CUDA/0] Device Vendor ID                                0x10de
[NVIDIA CUDA/0] Driver Version                                  550.54.14
[NVIDIA CUDA/0] Max compute units                               46
[NVIDIA CUDA/0] Device PCI bus (NV)                             1
[NVIDIA CUDA/0] Device PCI slot (NV)                            0
[NVIDIA CUDA/0] Device PCI domain (NV)                          0
`

const openCLHumanFixture = `  Platform Name                                   AMD Accelerated Parallel Processing
  Device Name                                     Radeon RX 6800
  Device Vendor ID                                0x1002
  Driver Version                                  3584.0
  Max compute units                               30
  Graphics IP (AMD)                               10.3
  Device Topology (AMD)                           PCI-E, 0000:03:00.0
`

func TestParseVulkanDevices(t *testing.T) {
	devices := parseVulkanDevices([]byte(vulkanFixture))
	if len(devices) != 2 {
		t.Fatalf("devices = %d, want 2", len(devices))
	}
	nvidia := devices[0]
	if nvidia.BusID != "0000:01:00.0" || nvidia.DriverVersion != "550.54.14" {
		t.Errorf("nvidia = %+v", nvidia)
	}
	if nvidia.VersionSource != VersionVulkan {
		t.Errorf("nvidia source = %v", nvidia.VersionSource)
	}
	amd := devices[1]
	if amd.BusID != "0000:03:00.0" || amd.DriverVersion != "Mesa 24.0.9" {
		t.Errorf("amd = %+v", amd)
	}
}

func TestParseVulkanDevicesWithoutPCI(t *testing.T) {
	devices := parseVulkanDevices([]byte(vulkanNoPCIFixture))
	if len(devices) != 1 {
		t.Fatalf("devices = %d, want 1", len(devices))
	}
	if devices[0].BusID != "" || devices[0].DriverVersion != "Mesa 24.0.9" {
		t.Errorf("device = %+v", devices[0])
	}
}

func TestParseOpenCLDevices(t *testing.T) {
	devices := parseOpenCLDevices([]byte(openCLRawFixture))
	if len(devices) != 2 {
		t.Fatalf("devices = %d, want 2", len(devices))
	}
	nvidia := devices[0]
	if nvidia.BusID != "0000:01:00.0" || nvidia.DriverVersion != "550.54.14" {
		t.Errorf("nvidia = %+v", nvidia)
	}
	if nvidia.ComputeUnits != 46 || nvidia.ComputeUnit != computeUnitLabelSM {
		t.Errorf("nvidia compute units = %+v", nvidia)
	}
	amd := devices[1]
	if amd.BusID != "0000:03:00.0" || amd.DriverVersion != "3584.0 (HSA1.1,LC2.2)" {
		t.Errorf("amd = %+v", amd)
	}
	if amd.ComputeUnits != 30 || amd.ComputeUnit != computeUnitLabelWGP {
		t.Errorf("amd compute units = %+v", amd)
	}
}

func TestParseOpenCLDevicesHuman(t *testing.T) {
	devices := parseOpenCLDevices([]byte(openCLHumanFixture))
	if len(devices) != 1 {
		t.Fatalf("devices = %d, want 1", len(devices))
	}
	device := devices[0]
	if device.BusID != "0000:03:00.0" || device.ComputeUnits != 30 || device.ComputeUnit != computeUnitLabelWGP {
		t.Errorf("device = %+v", device)
	}
}

func TestMergeDevices(t *testing.T) {
	vulkan := []Device{
		{
			BusID:         "0000:01:00.0",
			DriverVersion: "550.54.14",
			VersionSource: VersionVulkan,
		},
	}
	opencl := []Device{
		{
			BusID:         "0000:01:00.0",
			DriverVersion: "550.54.14",
			VersionSource: VersionOpenCL,
			ComputeUnits:  46,
			ComputeUnit:   computeUnitLabelSM,
		},
	}
	merged := mergeDevices(vulkan, opencl)
	if len(merged) != 1 {
		t.Fatalf("merged = %d, want 1", len(merged))
	}
	if merged[0].VersionSource != VersionVulkan || merged[0].ComputeUnits != 46 {
		t.Errorf("merged = %+v", merged[0])
	}
}

func TestMergeDevicesUnmatched(t *testing.T) {
	vulkan := []Device{
		{
			DriverVersion: "Mesa 24.0.9",
			VersionSource: VersionVulkan,
		},
	}
	opencl := []Device{
		{
			DriverVersion: "3584.0",
			VersionSource: VersionOpenCL,
			ComputeUnits:  30,
			ComputeUnit:   computeUnitLabelWGP,
		},
	}
	merged := mergeDevices(vulkan, opencl)
	if len(merged) != 1 {
		t.Fatalf("merged = %d, want 1", len(merged))
	}
	if merged[0].DriverVersion != "Mesa 24.0.9" || merged[0].ComputeUnits != 30 {
		t.Errorf("merged = %+v", merged[0])
	}
}

func TestAttachProbes(t *testing.T) {
	adapters := []Adapter{
		{
			BusID: "0000:01:00.0",
		},
		{
			BusID: "0000:03:00.0",
		},
	}
	apis := APIs{
		Devices: []Device{
			{
				BusID:         "0000:03:00.0",
				DriverVersion: "24.0.9",
				VersionSource: VersionOpenCL,
				ComputeUnits:  30,
				ComputeUnit:   computeUnitLabelWGP,
			},
			{
				BusID:         "0000:01:00.0",
				DriverVersion: "550.54.14",
				VersionSource: VersionVulkan,
				ComputeUnits:  46,
				ComputeUnit:   computeUnitLabelSM,
			},
		},
	}
	AttachProbes(adapters, apis.Devices, apis.OpenGLDriver)
	if adapters[0].UMD.Version != "550.54.14" || adapters[0].UMD.Source != VersionVulkan {
		t.Errorf("first umd = %+v", adapters[0].UMD)
	}
	if adapters[0].ComputeUnits.Count != 46 || adapters[0].ComputeUnits.Label != computeUnitLabelSM {
		t.Errorf("first compute units = %+v", adapters[0].ComputeUnits)
	}
	if adapters[1].UMD.Version != "24.0.9" || adapters[1].UMD.Source != VersionOpenCL {
		t.Errorf("second umd = %+v", adapters[1].UMD)
	}
	if adapters[1].ComputeUnits.Count != 30 || adapters[1].ComputeUnits.Label != computeUnitLabelWGP {
		t.Errorf("second compute units = %+v", adapters[1].ComputeUnits)
	}
}

func TestAttachProbesOpenGLFallback(t *testing.T) {
	adapters := []Adapter{
		{
			BusID: "0000:01:00.0",
		},
	}
	AttachProbes(adapters, nil, "24.0.0")
	if adapters[0].UMD.Version != "24.0.0" || adapters[0].UMD.Source != VersionOpenGL {
		t.Errorf("umd = %+v", adapters[0].UMD)
	}

	multiple := []Adapter{
		{
			BusID: "0000:01:00.0",
		},
		{
			BusID: "0000:03:00.0",
		},
	}
	AttachProbes(multiple, nil, "24.0.0")
	if multiple[0].UMD.Version != "" || multiple[1].UMD.Version != "" {
		t.Errorf("umd = %+v/%+v", multiple[0].UMD, multiple[1].UMD)
	}
}

func TestAttachProbesSoleDeviceFallback(t *testing.T) {
	adapters := []Adapter{
		{
			BusID: `PCI\VEN_10DE&DEV_2484&SUBSYS_00000000&REV_A1\4&1&0&0008`,
		},
	}
	AttachProbes(adapters, []Device{
		{
			BusID:         "0000:01:00.0",
			DriverVersion: "550.54.14",
			VersionSource: VersionOpenCL,
			ComputeUnits:  46,
			ComputeUnit:   computeUnitLabelSM,
		},
	}, "")
	if adapters[0].UMD.Version != "550.54.14" || adapters[0].ComputeUnits.Count != 46 {
		t.Errorf("adapter = %+v", adapters[0])
	}
}

func TestComputeUnitLabel(t *testing.T) {
	tests := []struct {
		name     string
		vendorID int
		major    int
		want     string
	}{
		{
			name:     "amd gcn",
			vendorID: amdVendorIDValue,
			major:    9,
			want:     computeUnitLabelCU,
		},
		{
			name:     "amd rdna",
			vendorID: amdVendorIDValue,
			major:    10,
			want:     computeUnitLabelWGP,
		},
		{
			name:     "amd unknown generation",
			vendorID: amdVendorIDValue,
			major:    0,
			want:     computeUnitLabelCU,
		},
		{
			name:     "intel",
			vendorID: intelVendorIDValue,
			want:     computeUnitLabelEU,
		},
		{
			name:     "nvidia",
			vendorID: nvidiaVendorIDValue,
			want:     computeUnitLabelSM,
		},
		{
			name:     "unknown",
			vendorID: 0x1234,
			want:     "",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := computeUnitLabel(test.vendorID, test.major); got != test.want {
				t.Errorf("label = %q, want %q", got, test.want)
			}
		})
	}
}

func TestNormalizeBusID(t *testing.T) {
	tests := []struct {
		text string
		want string
	}{
		{
			text: "0000:01:00.0",
			want: "0000:01:00.0",
		},
		{
			text: "00000000:01:00.0",
			want: "0000:01:00.0",
		},
		{
			text: "01:00.0",
			want: "0000:01:00.0",
		},
		{
			text: "PCI-E, 0000:03:00.0",
			want: "0000:03:00.0",
		},
		{
			text: "nonsense",
			want: "",
		},
		{
			text: "",
			want: "",
		},
	}
	for _, test := range tests {
		if got := normalizeBusID(test.text); got != test.want {
			t.Errorf("normalize(%q) = %q, want %q", test.text, got, test.want)
		}
	}
}

func TestParseOpenGLDriver(t *testing.T) {
	mesa := []byte("OpenGL version string: 4.6 (Compatibility Profile) Mesa 24.0.0\n")
	if got := parseOpenGLDriver(mesa); got != "24.0.0" {
		t.Errorf("mesa = %q", got)
	}
	nvidia := []byte("OpenGL version string: 4.6.0 NVIDIA 550.54.14\n")
	if got := parseOpenGLDriver(nvidia); got != "550.54.14" {
		t.Errorf("nvidia = %q", got)
	}
	if got := parseOpenGLDriver([]byte("OpenGL version string: 4.6\n")); got != "" {
		t.Errorf("no driver = %q", got)
	}
	if got := parseOpenGLDriver(nil); got != "" {
		t.Errorf("empty = %q", got)
	}
}
