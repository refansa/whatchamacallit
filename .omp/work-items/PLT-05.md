# PLT-05: Privileged read helper

**Section:** Platform foundations · **Milestone:** M6 · **Status:** done
**Depends on:** PLT-02 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

MSR reads, PCI configuration space, and SMBus all need root on Linux, and CPU-X reaches them through a Polkit-launched daemon with a fixed command set. Windows blocks all three from user mode. This item builds the Linux helper and a Windows stub behind one interface, so every privileged collector calls the same four verbs and the unprivileged path stays testable.

## How to do it

1. Define the interface in `internal/privilege/privilege.go`: `Available() bool`, `ReadMSR(cpu int, index uint32) (uint64, error)`, `ReadPCI(bus, dev, fn, off, size int) ([]byte, error)`, `ReadSMBus(bus, addr, reg, size int) ([]byte, error)`, and `LoadModule(name string) error`.
2. Implement the wire protocol as a length-prefixed binary frame: 4-byte magic, 1-byte version, 1-byte opcode, 2-byte payload length, payload. Keep request and response structs in one file used by both ends so the layout cannot drift.
3. Write the server in `cmd/wha-helper/main.go`. Create the socket with `net.ListenUnix`, set `SO_PEERCRED` checks, and refuse any peer whose UID is neither root nor the invoking user. Handle one request per connection, then close.
4. Implement the Linux client in `internal/privilege/client_linux.go`. It dials the socket, and `Available` returns false when the dial fails. Implement `internal/privilege/stub_windows.go` returning `ErrUnsupported` from every verb and false from `Available`.
5. Add the Polkit policy as `data/io.github.refansa.whatchamacallit.helper.policy.in` with `auth_admin` defaults, and a launcher that calls `pkexec` on the helper path. Follow CPU-X’s policy file, which is the working reference for this exact shape.
6. For tests, put the backend behind a small interface with a fake in-memory implementation, so the protocol can be tested over `net.Pipe` without root.
7. Implemented: the client dials one connection per request; the helper reads `PKEXEC_UID` to decide the allowed peer, chowns the socket to that uid, and accepts root as well; SMBus supports 1 byte, 2 bytes, and block reads up to 32 bytes; the client does not auto-launch the helper, `Launch` starts it through pkexec and the caller decides when.

## Verification

- `go test ./internal/privilege -run TestProtocolRoundTrip` passes for all four verbs over `net.Pipe`.
- `go test ./internal/privilege -run TestPeerRejected` asserts a client connection from a different UID is closed before any verb is served.
- A root integration test, gated behind `//go:build linux && integration`, reads one MSR and one PCI header and skips when not root.
- `GOOS=windows GOARCH=amd64 go build ./...` succeeds and a Windows test asserts every verb returns `ErrUnsupported` and `Available()` is false.
- `Available()` is checked before any collector calls a verb; a test with the stub asserts no collector surfaces an error, only `StateUnavailable`.
