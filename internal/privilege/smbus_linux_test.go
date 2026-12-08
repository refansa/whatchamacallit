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
	"bytes"
	"errors"
	"testing"
)

func TestSMBusSizeFor(t *testing.T) {
	tests := []struct {
		bytes int
		want  int32
	}{
		{
			1,
			smbusByteData,
		},
		{
			2,
			smbusWordData,
		},
		{
			3,
			smbusBlockData,
		},
		{
			32,
			smbusBlockData,
		},
	}
	for _, tt := range tests {
		if got := smbusSizeFor(tt.bytes); got != tt.want {
			t.Errorf("smbusSizeFor(%d) = %d, want %d", tt.bytes, got, tt.want)
		}
	}
}

func TestSMBusResultByteAndWord(t *testing.T) {
	byteArgs := smbusIoctlData{
		size: smbusByteData,
		data: [smbusBufferLen]byte{
			0x12,
		},
	}
	if got, err := smbusResult(byteArgs); err != nil || !bytes.Equal(got, []byte{
		0x12,
	}) {
		t.Errorf("byte result = %v, %v", got, err)
	}

	wordArgs := smbusIoctlData{
		size: smbusWordData,
		data: [smbusBufferLen]byte{
			0x34,
			0x12,
		},
	}
	if got, err := smbusResult(wordArgs); err != nil || !bytes.Equal(got, []byte{
		0x34,
		0x12,
	}) {
		t.Errorf("word result = %v, %v", got, err)
	}
}

func TestSMBusResultBlock(t *testing.T) {
	args := smbusIoctlData{
		size: smbusBlockData,
	}
	args.data[0] = 3
	copy(args.data[1:], []byte{
		0xAA,
		0xBB,
		0xCC,
	})

	got, err := smbusResult(args)
	if err != nil {
		t.Fatalf("block result: %v", err)
	}
	if !bytes.Equal(got, []byte{
		0xAA,
		0xBB,
		0xCC,
	}) {
		t.Errorf("block result = %v", got)
	}
}

func TestSMBusResultRejectsOversizedBlock(t *testing.T) {
	args := smbusIoctlData{
		size: smbusBlockData,
	}
	args.data[0] = smbusBlockMax + 1

	if _, err := smbusResult(args); !errors.Is(err, ErrProtocol) {
		t.Fatalf("err = %v, want ErrProtocol", err)
	}
}
