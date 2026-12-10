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
	"errors"
	"net"
	"time"
)

var (
	ErrUnsupported = errors.New("privileged helper unsupported on this platform")
	ErrDenied      = errors.New("privileged helper denied the request")
	ErrProtocol    = errors.New("privileged helper protocol error")
)

type Backend interface {
	ReadMSR(cpu int, index uint32) (uint64, error)
	ReadPCI(bus, device, function, offset, size int) ([]byte, error)
	ReadSMBus(bus, address, register, size int) ([]byte, error)
	LoadModule(name string) error
	ReadDMI() ([]byte, []byte, error)
}

type Client struct {
	dial    func() (net.Conn, error)
	timeout time.Duration
}

func NewClient() *Client {
	return NewClientWithDialer(defaultDial)
}

func NewClientWithDialer(dial func() (net.Conn, error)) *Client {
	return &Client{
		dial:    dial,
		timeout: 2 * time.Second,
	}
}

func (c *Client) Available() bool {
	conn, err := c.dial()
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func (c *Client) ReadMSR(cpu int, index uint32) (uint64, error) {
	payload := make([]byte, 6)
	binary.BigEndian.PutUint16(payload[0:2], uint16(cpu))
	binary.BigEndian.PutUint32(payload[2:6], index)

	out, err := c.do(opReadMSR, payload)
	if err != nil {
		return 0, err
	}
	if len(out) != 8 {
		return 0, ErrProtocol
	}
	return binary.BigEndian.Uint64(out), nil
}

func (c *Client) ReadPCI(bus, device, function, offset, size int) ([]byte, error) {
	payload := make([]byte, 7)
	payload[0] = byte(bus)
	payload[1] = byte(device)
	payload[2] = byte(function)
	binary.BigEndian.PutUint16(payload[3:5], uint16(offset))
	binary.BigEndian.PutUint16(payload[5:7], uint16(size))
	return c.do(opReadPCI, payload)
}

func (c *Client) ReadSMBus(bus, address, register, size int) ([]byte, error) {
	payload := make([]byte, 5)
	payload[0] = byte(bus)
	payload[1] = byte(address)
	payload[2] = byte(register)
	binary.BigEndian.PutUint16(payload[3:5], uint16(size))
	return c.do(opReadSMBus, payload)
}

func (c *Client) ReadDMI() ([]byte, []byte, error) {
	out, err := c.do(opReadDMI, nil)
	if err != nil {
		return nil, nil, err
	}
	return decodeDMI(out)
}

func (c *Client) LoadModule(name string) error {
	_, err := c.do(opLoadModule, []byte(name))
	return err
}

func (c *Client) do(code byte, payload []byte) ([]byte, error) {
	conn, err := c.dial()
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	if err := conn.SetDeadline(time.Now().Add(c.timeout)); err != nil {
		return nil, err
	}
	if err := writeFrame(conn, code, payload, maxPayload); err != nil {
		return nil, err
	}
	return readResponse(conn)
}
