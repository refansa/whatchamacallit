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
	"io"
)

const (
	opReadMSR    byte = 1
	opReadPCI    byte = 2
	opReadSMBus  byte = 3
	opLoadModule byte = 4
	opReadDMI    byte = 5

	statusOK    byte = 0
	statusError byte = 1

	frameMagic      = "WHA1"
	frameVersion    = 2
	frameHeaderSize = 10

	maxPayload      = 1024
	maxDMIEntrySize = 64
	maxDMITableSize = 64 * 1024

	dmiLengthSize      = 4
	maxResponsePayload = dmiLengthSize + maxDMIEntrySize + maxDMITableSize
)

func writeFrame(w io.Writer, code byte, payload []byte, limit int) error {
	if len(payload) > limit {
		return ErrProtocol
	}
	head := make([]byte, frameHeaderSize)
	copy(head[0:4], frameMagic)
	head[4] = frameVersion
	head[5] = code
	binary.BigEndian.PutUint32(head[6:10], uint32(len(payload)))
	if _, err := w.Write(head); err != nil {
		return err
	}
	if len(payload) == 0 {
		return nil
	}
	_, err := w.Write(payload)
	return err
}

func readFrame(r io.Reader, limit int) (byte, []byte, error) {
	head := make([]byte, frameHeaderSize)
	if _, err := io.ReadFull(r, head); err != nil {
		return 0, nil, err
	}
	if string(head[0:4]) != frameMagic {
		return 0, nil, ErrProtocol
	}
	if head[4] != frameVersion {
		return 0, nil, ErrProtocol
	}
	size := int(binary.BigEndian.Uint32(head[6:10]))
	if size > limit {
		return 0, nil, ErrProtocol
	}
	payload := make([]byte, size)
	if size > 0 {
		if _, err := io.ReadFull(r, payload); err != nil {
			return 0, nil, err
		}
	}
	return head[5], payload, nil
}

func readResponse(r io.Reader) ([]byte, error) {
	status, payload, err := readFrame(r, maxResponsePayload)
	if err != nil {
		return nil, err
	}
	if status == statusError {
		return nil, errorFromPayload(payload)
	}
	if status != statusOK {
		return nil, ErrProtocol
	}
	return payload, nil
}

func encodeDMI(entryPoint, table []byte) ([]byte, error) {
	if len(entryPoint) == 0 || len(entryPoint) > maxDMIEntrySize {
		return nil, ErrProtocol
	}
	if len(table) == 0 || len(table) > maxDMITableSize {
		return nil, ErrProtocol
	}
	out := make([]byte, dmiLengthSize+len(entryPoint)+len(table))
	binary.BigEndian.PutUint32(out[0:dmiLengthSize], uint32(len(entryPoint)))
	copy(out[dmiLengthSize:], entryPoint)
	copy(out[dmiLengthSize+len(entryPoint):], table)
	return out, nil
}

func decodeDMI(payload []byte) ([]byte, []byte, error) {
	if len(payload) <= dmiLengthSize {
		return nil, nil, ErrProtocol
	}
	size := int(binary.BigEndian.Uint32(payload[0:dmiLengthSize]))
	if size == 0 || size > maxDMIEntrySize || dmiLengthSize+size >= len(payload) {
		return nil, nil, ErrProtocol
	}
	entryPoint := payload[dmiLengthSize : dmiLengthSize+size]
	table := payload[dmiLengthSize+size:]
	if len(table) > maxDMITableSize {
		return nil, nil, ErrProtocol
	}
	return entryPoint, table, nil
}

type payloadError string

func (e payloadError) Error() string { return string(e) }

func errorFromPayload(payload []byte) error {
	if len(payload) == 0 {
		return ErrProtocol
	}
	return payloadError(payload)
}
