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

package privilege_test

import (
	"bytes"
	"errors"
	"net"
	"testing"

	"github.com/refansa/whatchamacallit/internal/privilege"
)

type fakeBackend struct {
	err error

	cpu, index uint32
	msr        uint64

	bus, device, function, offset, pciSize int
	pci                                    []byte

	smbusBus, smbusAddress, smbusRegister, smbusSize int
	smbus                                            []byte

	module string

	dmiEntry []byte
	dmiTable []byte
}

func (f *fakeBackend) ReadMSR(cpu int, index uint32) (uint64, error) {
	f.cpu = uint32(cpu)
	f.index = index
	return f.msr, f.err
}

func (f *fakeBackend) ReadPCI(bus, device, function, offset, size int) ([]byte, error) {
	f.bus, f.device, f.function, f.offset, f.pciSize = bus, device, function, offset, size
	return f.pci, f.err
}

func (f *fakeBackend) ReadSMBus(bus, address, register, size int) ([]byte, error) {
	f.smbusBus, f.smbusAddress, f.smbusRegister, f.smbusSize = bus, address, register, size
	return f.smbus, f.err
}

func (f *fakeBackend) LoadModule(name string) error {
	f.module = name
	return f.err
}

func (f *fakeBackend) ReadDMI() ([]byte, []byte, error) {
	return f.dmiEntry, f.dmiTable, f.err
}

func pipeClient(backend privilege.Backend) *privilege.Client {
	return privilege.NewClientWithDialer(func() (net.Conn, error) {
		server, client := net.Pipe()
		go privilege.Serve(server, backend)
		return client, nil
	})
}

func TestClientRoundTrip(t *testing.T) {
	backend := &fakeBackend{
		msr: 0x1234567890ABCDEF,
		pci: []byte{
			0x86,
			0x80,
			0x00,
			0x00,
		},
		smbus: []byte{
			0x12,
			0x34,
		},
		dmiEntry: []byte("entry-point"),
		dmiTable: []byte("smbios-table"),
	}
	client := pipeClient(backend)

	msr, err := client.ReadMSR(3, 0x1B)
	if err != nil {
		t.Fatalf("ReadMSR: %v", err)
	}
	if msr != backend.msr {
		t.Errorf("msr = %#x, want %#x", msr, backend.msr)
	}
	if backend.cpu != 3 || backend.index != 0x1B {
		t.Errorf("msr args = %d/%#x", backend.cpu, backend.index)
	}

	pci, err := client.ReadPCI(0, 1, 2, 0x10, 4)
	if err != nil {
		t.Fatalf("ReadPCI: %v", err)
	}
	if !bytes.Equal(pci, backend.pci) {
		t.Errorf("pci = %v, want %v", pci, backend.pci)
	}
	if backend.bus != 0 || backend.device != 1 || backend.function != 2 || backend.offset != 0x10 || backend.pciSize != 4 {
		t.Errorf("pci args = %d/%d/%d/%#x/%d", backend.bus, backend.device, backend.function, backend.offset, backend.pciSize)
	}

	smbus, err := client.ReadSMBus(1, 0x50, 0x00, 2)
	if err != nil {
		t.Fatalf("ReadSMBus: %v", err)
	}
	if !bytes.Equal(smbus, backend.smbus) {
		t.Errorf("smbus = %v, want %v", smbus, backend.smbus)
	}
	if backend.smbusBus != 1 || backend.smbusAddress != 0x50 || backend.smbusRegister != 0 || backend.smbusSize != 2 {
		t.Errorf("smbus args = %d/%#x/%#x/%d", backend.smbusBus, backend.smbusAddress, backend.smbusRegister, backend.smbusSize)
	}

	if err := client.LoadModule("msr"); err != nil {
		t.Fatalf("LoadModule: %v", err)
	}
	if backend.module != "msr" {
		t.Errorf("module = %q", backend.module)
	}

	entryPoint, table, err := client.ReadDMI()
	if err != nil {
		t.Fatalf("ReadDMI: %v", err)
	}
	if !bytes.Equal(entryPoint, backend.dmiEntry) || !bytes.Equal(table, backend.dmiTable) {
		t.Errorf("dmi = %q/%q", entryPoint, table)
	}
}

func TestClientTransfersFullSizeDMITable(t *testing.T) {
	backend := &fakeBackend{
		dmiEntry: bytes.Repeat([]byte{
			0xAA,
		}, 31),
		dmiTable: bytes.Repeat([]byte{
			0x5A,
		}, 64*1024),
	}
	client := pipeClient(backend)

	entryPoint, table, err := client.ReadDMI()
	if err != nil {
		t.Fatalf("ReadDMI: %v", err)
	}
	if !bytes.Equal(entryPoint, backend.dmiEntry) {
		t.Errorf("entry point = %d bytes", len(entryPoint))
	}
	if !bytes.Equal(table, backend.dmiTable) {
		t.Errorf("table = %d bytes, want %d", len(table), len(backend.dmiTable))
	}
}

func TestClientPropagatesBackendError(t *testing.T) {
	client := pipeClient(&fakeBackend{
		err: errors.New("device busy"),
	})

	_, err := client.ReadMSR(0, 0)
	if err == nil || err.Error() != "device busy" {
		t.Fatalf("err = %v, want device busy", err)
	}
}

func TestAvailable(t *testing.T) {
	available := pipeClient(&fakeBackend{})
	if !available.Available() {
		t.Error("pipe client should be available")
	}

	unavailable := privilege.NewClientWithDialer(func() (net.Conn, error) {
		return nil, privilege.ErrUnsupported
	})
	if unavailable.Available() {
		t.Error("failing dialer should not be available")
	}
}

func TestUnsupportedDialerPropagates(t *testing.T) {
	client := privilege.NewClientWithDialer(func() (net.Conn, error) {
		return nil, privilege.ErrUnsupported
	})
	if _, err := client.ReadMSR(0, 0); !errors.Is(err, privilege.ErrUnsupported) {
		t.Fatalf("err = %v, want ErrUnsupported", err)
	}
}
