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
	"flag"
	"log"
	"net"
	"os"
	"path/filepath"
	"strconv"

	"github.com/refansa/whatchamacallit/internal/privilege"
)

func main() {
	socket := flag.String("socket", privilege.DefaultSocket, "unix socket path")
	flag.Parse()

	uid := uint32(0)
	if value := os.Getenv("PKEXEC_UID"); value != "" {
		if parsed, err := strconv.ParseUint(value, 10, 32); err == nil {
			uid = uint32(parsed)
		}
	}

	if err := os.MkdirAll(filepath.Dir(*socket), 0o755); err != nil {
		log.Fatal(err)
	}
	os.Remove(*socket)

	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: *socket, Net: "unix"})
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	if err := os.Chmod(*socket, 0o600); err != nil {
		log.Fatal(err)
	}
	if uid != 0 {
		if err := os.Chown(*socket, int(uid), -1); err != nil {
			log.Fatal(err)
		}
	}

	backend := privilege.NewLinuxBackend()
	for {
		conn, err := listener.AcceptUnix()
		if err != nil {
			continue
		}
		go func(conn *net.UnixConn) {
			defer conn.Close()
			if err := privilege.Authorize(conn, uid); err != nil {
				return
			}
			privilege.Serve(conn, backend)
		}(conn)
	}
}
