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

//go:build linux

package privilege

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

// Reference documentation:
// https://www.kernel.org/doc/html/latest/i2c/dev-interface.html
// https://github.com/torvalds/linux/blob/master/include/uapi/linux/i2c-dev.h
// https://github.com/torvalds/linux/blob/master/include/uapi/linux/i2c.h
const (
	i2cSlave       = 0x0703
	i2cSmbus       = 0x0720
	smbusByteData  = 2
	smbusWordData  = 3
	smbusBlockData = 5
	smbusRead      = 1

	smbusBlockMax  = 32
	smbusBufferLen = 34
)

type smbusIoctlData struct {
	readWrite uint8
	command   uint8
	_         [2]uint8
	size      int32
	data      [smbusBufferLen]byte
}

func (LinuxBackend) ReadSMBus(bus, address, register, size int) ([]byte, error) {
	file, err := os.OpenFile(fmt.Sprintf("/dev/i2c-%d", bus), os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	if err := ioctl(file.Fd(), i2cSlave, uintptr(address)); err != nil {
		return nil, err
	}

	args := smbusIoctlData{
		readWrite: smbusRead,
		command:   uint8(register),
		size:      smbusSizeFor(size),
	}
	if err := ioctl(file.Fd(), i2cSmbus, uintptr(unsafe.Pointer(&args))); err != nil {
		return nil, err
	}
	return smbusResult(args)
}

func smbusSizeFor(bytes int) int32 {
	switch {
	case bytes <= 1:
		return smbusByteData
	case bytes == 2:
		return smbusWordData
	default:
		return smbusBlockData
	}
}

func smbusResult(args smbusIoctlData) ([]byte, error) {
	switch args.size {
	case smbusByteData:
		return []byte{
			args.data[0],
		}, nil
	case smbusWordData:
		return []byte{
			args.data[0],
			args.data[1],
		}, nil
	}

	n := int(args.data[0])
	if n > smbusBlockMax {
		return nil, ErrProtocol
	}
	out := make([]byte, n)
	copy(out, args.data[1:1+n])
	return out, nil
}

func ioctl(fd, request, arg uintptr) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, request, arg)
	if errno != 0 {
		return errno
	}
	return nil
}
