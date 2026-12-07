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

	statusOK    byte = 0
	statusError byte = 1

	frameMagic        = "WHA1"
	frameVersion byte = 1
	maxPayload        = 1024
)

func writeFrame(w io.Writer, code byte, payload []byte) error {
	if len(payload) > maxPayload {
		return ErrProtocol
	}
	head := make([]byte, 8)
	copy(head[0:4], frameMagic)
	head[4] = frameVersion
	head[5] = code
	binary.BigEndian.PutUint16(head[6:8], uint16(len(payload)))
	if _, err := w.Write(head); err != nil {
		return err
	}
	if len(payload) == 0 {
		return nil
	}
	_, err := w.Write(payload)
	return err
}

func readFrame(r io.Reader) (byte, []byte, error) {
	head := make([]byte, 8)
	if _, err := io.ReadFull(r, head); err != nil {
		return 0, nil, err
	}
	if string(head[0:4]) != frameMagic {
		return 0, nil, ErrProtocol
	}
	if head[4] != frameVersion {
		return 0, nil, ErrProtocol
	}
	size := int(binary.BigEndian.Uint16(head[6:8]))
	if size > maxPayload {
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
	status, payload, err := readFrame(r)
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

type payloadError string

func (e payloadError) Error() string { return string(e) }

func errorFromPayload(payload []byte) error {
	if len(payload) == 0 {
		return ErrProtocol
	}
	return payloadError(payload)
}
