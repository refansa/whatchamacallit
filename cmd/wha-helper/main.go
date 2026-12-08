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

package main

import (
	"errors"
	"flag"
	"io/fs"
	"log"
	"net"
	"os"
	"path/filepath"
	"strconv"

	"github.com/refansa/whatchamacallit/internal/privilege"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (err error) {
	socket := flag.String("socket", privilege.DefaultSocket, "unix socket path")
	flag.Parse()

	uid := uint32(0)
	if value := os.Getenv("PKEXEC_UID"); value != "" {
		if parsed, err := strconv.ParseUint(value, 10, 32); err == nil {
			uid = uint32(parsed)
		}
	}

	if err := os.MkdirAll(filepath.Dir(*socket), 0o755); err != nil {
		return err
	}
	if err := os.Remove(*socket); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	listener, err := net.ListenUnix("unix", &net.UnixAddr{
		Name: *socket,
		Net:  "unix",
	})
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := listener.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	if err := os.Chmod(*socket, 0o600); err != nil {
		return err
	}
	if uid != 0 {
		if err := os.Chown(*socket, int(uid), -1); err != nil {
			return err
		}
	}

	backend := privilege.NewLinuxBackend()
	for {
		conn, err := listener.AcceptUnix()
		if err != nil {
			return err
		}
		go serve(conn, uid, backend)
	}
}

func serve(conn *net.UnixConn, uid uint32, backend privilege.Backend) {
	defer func() {
		if err := conn.Close(); err != nil {
			log.Print(err)
		}
	}()
	if err := privilege.Authorize(conn, uid); err != nil {
		log.Print(err)
		return
	}
	if err := privilege.Serve(conn, backend); err != nil {
		log.Print(err)
	}
}
