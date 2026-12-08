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

package privilege_test

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/refansa/whatchamacallit/internal/privilege"
)

func unixPair(t *testing.T) (*net.UnixConn, net.Conn) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "helper.sock")
	listener, err := net.ListenUnix("unix", &net.UnixAddr{
		Name: path,
		Net:  "unix",
	})
	if err != nil {
		t.Fatal(err)
	}

	accepted := make(chan *net.UnixConn, 1)
	go func() {
		conn, err := listener.AcceptUnix()
		if err == nil {
			accepted <- conn
		}
	}()

	client, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}

	server := <-accepted
	t.Cleanup(func() {
		server.Close()
		client.Close()
		listener.Close()
	})
	return server, client
}

func TestAuthorizeAcceptsSameUser(t *testing.T) {
	server, _ := unixPair(t)

	if err := privilege.Authorize(server, uint32(os.Getuid())); err != nil {
		t.Fatalf("Authorize: %v", err)
	}
}

func TestAuthorizeRejectsOtherUser(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root is always allowed")
	}
	server, _ := unixPair(t)

	if err := privilege.Authorize(server, uint32(os.Getuid()+1)); !errors.Is(err, privilege.ErrDenied) {
		t.Fatalf("err = %v, want ErrDenied", err)
	}
}

func TestAuthorizeRejectsNonUnix(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()

	if err := privilege.Authorize(server, uint32(os.Getuid())); !errors.Is(err, privilege.ErrDenied) {
		t.Fatalf("err = %v, want ErrDenied", err)
	}
}
