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
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
)

func TestDMIPayloadRoundTrip(t *testing.T) {
	entryPoint := []byte{
		0x5F,
		0x53,
	}
	table := []byte{
		0x00,
		0x01,
		0x02,
		0x03,
	}
	payload, err := encodeDMI(entryPoint, table)
	if err != nil {
		t.Fatalf("encodeDMI: %v", err)
	}
	gotEntry, gotTable, err := decodeDMI(payload)
	if err != nil {
		t.Fatalf("decodeDMI: %v", err)
	}
	if !bytes.Equal(gotEntry, entryPoint) || !bytes.Equal(gotTable, table) {
		t.Errorf("dmi = %v/%v", gotEntry, gotTable)
	}
}

func TestEncodeDMIRejectsBadSizes(t *testing.T) {
	entryPoint := []byte{
		0x00,
	}
	table := []byte{
		0x00,
	}
	cases := map[string]struct {
		entryPoint []byte
		table      []byte
	}{
		"empty entry point": {
			entryPoint: nil,
			table:      table,
		},
		"oversized entry point": {
			entryPoint: make([]byte, maxDMIEntrySize+1),
			table:      table,
		},
		"empty table": {
			entryPoint: entryPoint,
			table:      nil,
		},
		"oversized table": {
			entryPoint: entryPoint,
			table:      make([]byte, maxDMITableSize+1),
		},
	}
	for name, testCase := range cases {
		if _, err := encodeDMI(testCase.entryPoint, testCase.table); !errors.Is(err, ErrProtocol) {
			t.Errorf("%s: err = %v, want ErrProtocol", name, err)
		}
	}
}

func TestDecodeDMIRejectsBadPayloads(t *testing.T) {
	badEntrySize := make([]byte, 8)
	binary.BigEndian.PutUint32(badEntrySize[0:4], maxDMIEntrySize+1)
	cases := map[string][]byte{
		"header only":    make([]byte, dmiLengthSize),
		"zero entry":     make([]byte, dmiLengthSize+2),
		"entry past end": badEntrySize,
	}
	for name, payload := range cases {
		if _, _, err := decodeDMI(payload); !errors.Is(err, ErrProtocol) {
			t.Errorf("%s: err = %v, want ErrProtocol", name, err)
		}
	}
}

func TestReadFrameEnforcesLimit(t *testing.T) {
	var buffer bytes.Buffer
	if err := writeFrame(&buffer, statusOK, []byte("0123456789"), maxResponsePayload); err != nil {
		t.Fatalf("writeFrame: %v", err)
	}
	if _, _, err := readFrame(&buffer, 4); !errors.Is(err, ErrProtocol) {
		t.Fatalf("err = %v, want ErrProtocol", err)
	}
}
