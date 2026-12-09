# wha-helper

`wha-helper` is the privileged half of whatchamacallit. It runs as root, listens on a unix socket, and performs the hardware reads that an ordinary user process cannot: MSRs, PCI configuration space, SMBus registers, and loading kernel modules. The main CLI stays unprivileged and asks the helper over that socket.

## What it does

The helper serves four requests:

| Request | Reads |
| --- | --- |
| `ReadMSR` | eight bytes at an MSR index from `/dev/cpu/N/msr` |
| `ReadPCI` | up to 256 bytes of configuration space from a device’s `config` file in sysfs |
| `ReadSMBus` | one byte, one word, or a block of up to 32 bytes from `/dev/i2c-N` |
| `LoadModule` | runs `modprobe` for a module name |

Each connection carries one request and is then closed. A frame is a four-byte magic (`WHA1`), a version byte, an opcode or status byte, and a big-endian payload length. The server checks the payload length and the per-request bounds before it touches a device.

The program is Linux-only. On Windows it prints the unsupported error and exits with status 1.

## Why it exists

Linux exposes `/dev/cpu/N/msr`, a PCI device’s `config` file, and `/dev/i2c-N` only to root or to a privileged group. Running the whole CLI as root to reach them would give every field and every parser that access. The helper keeps the privileged surface to four operations, and the client keeps the rest.

Windows has no user-mode path to the same data without a kernel driver, so the client reports unavailable there and the affected fields stay empty rather than guessed.

## Security model

The helper checks the peer’s uid with `SO_PEERCRED` and accepts only root or the uid in `PKEXEC_UID`, which Polkit sets on the process it launches. The socket is created with mode `0600` and, when `PKEXEC_UID` names a normal user, chowned to that user. If `PKEXEC_UID` is absent, the allowed uid is 0, so only root can connect.

`data/io.github.refansa.whatchamacallit.helper.policy.in` contains the Polkit action. It is a template: replace `@HELPER_PATH@` with the installed helper path before dropping it in `/usr/share/polkit-1/actions/`.

## How it is used in the project

The client lives in `internal/privilege`. `privilege.NewClient()` dials `/run/whatchamacallit/helper.sock`, or the path in `WHA_HELPER_SOCKET`, once per request and gives each request a two-second deadline. `Available()` reports whether the socket can be dialled and is the check callers use before offering a privileged field.

The CPU collector calls the client for the voltage MSR and the bus MSR fallback. The PCI and SMBus verbs have no production caller yet. The client reaches `cpu`, `report`, and `tui` through `NewCPUWithConfig`.

## How it is started

The helper is not meant to be started by hand. The supported path is for the CLI to launch it through `privilege.Launch`, which runs it with `pkexec` under the Polkit action in `data/io.github.refansa.whatchamacallit.helper.policy.in`. Packaging installs that action with `@HELPER_PATH@` replaced by the helper’s installed path, so the policy names the binary the CLI may launch and nothing else.

The helper builds with the rest of the module (`go build ./...`) and is installed beside the CLI. Once it runs, it creates the socket directory, removes a stale socket at the same path, and accepts connections until it is killed.

The CLI starts it by default: `privilege.Ensure` calls `privilege.Launch`, which runs `pkexec` on the installed helper with `--socket`, then waits for the socket before the collectors run. A cancelled prompt, a missing `pkexec`, or a socket that never appears prints a warning and leaves the fields on their fallbacks. Set `daemon_autostart` to `false` to leave the helper to an external start. The helper is not a systemd service; the launch is a Polkit prompt. `scripts/install.sh` installs the helper beside the CLI and renders this action with the helper's absolute path. The tests exercise the protocol over an in-memory pipe with an injected backend, which needs neither the helper nor root.
