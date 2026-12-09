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

package cpuid

// Reference documentation:
// https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html
// https://www.felixcloutier.com/x86/cpuid
// https://git.kernel.org/pub/scm/linux/kernel/git/torvalds/linux.git/tree/Documentation/arch/x86/cpuinfo.rst

import (
	"encoding/binary"
	"strings"
)

type Vendor uint8

const (
	VendorUnknown Vendor = iota
	VendorIntel
	VendorAMD
	VendorCyrix
	VendorNexGen
	VendorTransmeta
	VendorUMC
	VendorCentaur
	VendorRise
	VendorSiS
	VendorNSC
	VendorHygon
	VendorARM
	VendorBroadcom
	VendorCavium
	VendorDEC
	VendorFujitsu
	VendorHiSilicon
	VendorInfineon
	VendorFreescale
	VendorNVIDIA
	VendorAPM
	VendorQualcomm
	VendorSamsung
	VendorMarvell
	VendorApple
	VendorFaraday
	VendorMicrosoft
	VendorPhytium
	VendorAmpere
)

var vendorNames = map[Vendor]string{
	VendorIntel:     "Intel",
	VendorAMD:       "AMD",
	VendorCyrix:     "Cyrix",
	VendorNexGen:    "NexGen",
	VendorTransmeta: "Transmeta",
	VendorUMC:       "UMC",
	VendorCentaur:   "Centaur",
	VendorRise:      "Rise",
	VendorSiS:       "SiS",
	VendorNSC:       "National Semiconductor",
	VendorHygon:     "Hygon",
	VendorARM:       "ARM Holdings",
	VendorBroadcom:  "Broadcom",
	VendorCavium:    "Cavium",
	VendorDEC:       "Digital Equipment Corporation",
	VendorFujitsu:   "Fujitsu",
	VendorHiSilicon: "HiSilicon",
	VendorInfineon:  "Infineon",
	VendorFreescale: "Motorola or Freescale Semiconductor",
	VendorNVIDIA:    "NVIDIA",
	VendorAPM:       "Applied Micro Circuits",
	VendorQualcomm:  "Qualcomm",
	VendorSamsung:   "Samsung",
	VendorMarvell:   "Marvell",
	VendorApple:     "Apple",
	VendorFaraday:   "Faraday",
	VendorMicrosoft: "Microsoft",
	VendorPhytium:   "Phytium",
	VendorAmpere:    "Ampere Computing",
}

var vendorIdentifiers = map[string]Vendor{
	"GenuineIntel": VendorIntel,
	"AuthenticAMD": VendorAMD,
	"CyrixInstead": VendorCyrix,
	"NexGenDriven": VendorNexGen,
	"GenuineTMx86": VendorTransmeta,
	"TransmetaCPU": VendorTransmeta,
	"UMC UMC UMC ": VendorUMC,
	"CentaurHauls": VendorCentaur,
	"RiseRiseRise": VendorRise,
	"SiS SiS SiS ": VendorSiS,
	"Geode by NSC": VendorNSC,
	"HygonGenuine": VendorHygon,
}

func (v Vendor) String() string {
	if name, ok := vendorNames[v]; ok {
		return name
	}
	return "unknown"
}

func VendorFromString(identifier string) Vendor {
	if vendor, ok := vendorIdentifiers[identifier]; ok {
		return vendor
	}
	trimmed := strings.TrimRight(identifier, " ")
	if vendor, ok := vendorIdentifiers[trimmed]; ok {
		return vendor
	}
	return VendorUnknown
}

func DetectVendor() Vendor {
	if CurrentArchitecture() != ArchitectureX86 {
		return VendorUnknown
	}
	identifier := vendorIdentifier()
	if identifier == "" {
		identifier = fallbackVendorIdentifier()
	}
	return VendorFromString(identifier)
}

func vendorIdentifier() string {
	_, ebx, ecx, edx := cpuid(0, 0)
	if ebx == 0 && ecx == 0 && edx == 0 {
		return ""
	}
	return vendorFromRegisters(ebx, ecx, edx)
}

func vendorFromRegisters(ebx, ecx, edx uint32) string {
	var identifier [12]byte
	binary.LittleEndian.PutUint32(identifier[0:4], ebx)
	binary.LittleEndian.PutUint32(identifier[4:8], edx)
	binary.LittleEndian.PutUint32(identifier[8:12], ecx)
	return string(identifier[:])
}
