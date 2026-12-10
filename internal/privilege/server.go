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

package privilege

import (
	"encoding/binary"
	"net"
)

func Serve(conn net.Conn, backend Backend) error {
	code, payload, err := readFrame(conn, maxPayload)
	if err != nil {
		return err
	}
	out, err := execute(backend, code, payload)
	if err != nil {
		return writeFrame(conn, statusError, []byte(err.Error()), maxResponsePayload)
	}
	return writeFrame(conn, statusOK, out, maxResponsePayload)
}

func execute(backend Backend, code byte, payload []byte) ([]byte, error) {
	switch code {
	case opReadMSR:
		if len(payload) != 6 {
			return nil, ErrProtocol
		}
		cpu := int(binary.BigEndian.Uint16(payload[0:2]))
		index := binary.BigEndian.Uint32(payload[2:6])
		value, err := backend.ReadMSR(cpu, index)
		if err != nil {
			return nil, err
		}
		out := make([]byte, 8)
		binary.BigEndian.PutUint64(out, value)
		return out, nil

	case opReadPCI:
		if len(payload) != 7 {
			return nil, ErrProtocol
		}
		bus := int(payload[0])
		device := int(payload[1])
		function := int(payload[2])
		offset := int(binary.BigEndian.Uint16(payload[3:5]))
		size := int(binary.BigEndian.Uint16(payload[5:7]))
		if size < 1 || size > 256 {
			return nil, ErrProtocol
		}
		return backend.ReadPCI(bus, device, function, offset, size)

	case opReadSMBus:
		if len(payload) != 5 {
			return nil, ErrProtocol
		}
		bus := int(payload[0])
		address := int(payload[1])
		register := int(payload[2])
		size := int(binary.BigEndian.Uint16(payload[3:5]))
		if size < 1 || size > 32 {
			return nil, ErrProtocol
		}
		return backend.ReadSMBus(bus, address, register, size)

	case opReadDMI:
		if len(payload) != 0 {
			return nil, ErrProtocol
		}
		entryPoint, table, err := backend.ReadDMI()
		if err != nil {
			return nil, err
		}
		return encodeDMI(entryPoint, table)

	case opLoadModule:
		if len(payload) == 0 || len(payload) > 64 {
			return nil, ErrProtocol
		}
		return nil, backend.LoadModule(string(payload))

	default:
		return nil, ErrProtocol
	}
}
