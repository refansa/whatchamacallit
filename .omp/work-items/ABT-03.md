# ABT-03: Version banner with dependency list

**Section:** About tab · **Milestone:** M9 · **Status:** done
**Depends on:** PLT-10, ABT-01 · **Index:** [09-work-breakdown.md](../plan/09-work-breakdown.md)

## What this is

`--version` should report the build plus every optional dependency actually found at runtime, because a bug report without that is guesswork. CPU-X prints a library version line for each compiled-in feature; this is the Go equivalent.

## How to do it

1. Extend `--version` to print the program version, the Go version, the OS and architecture, and then one line per optional source: whether `pci.ids` was found, whether hwmon is readable, whether the `glxinfo`, `vulkaninfo`, `clinfo`, and `nvidia-smi` probes were found, and whether the privileged helper is available including its DMI verb.
2. Detect each at version time rather than at collection time, and never fail the version command because a dependency is missing.
3. Print in a stable order so a diff of two bug reports lines up.
4. Include the same information in the issue-diagnostics file from PLT-10.

## Verification

- A run on a machine with every dependency present lists each as found.
- A run in a bare container lists each as absent, exits 0, and prints nothing to stderr.
- The output order is identical across two runs on the same machine.

## Status note

`--version` prints the program version, the Go runtime, the OS and architecture, then one line per optional source in a fixed order. The same block heads the issue file. The privileged helper is reported by path presence, and `privhelper-dmi` reports availability of the DMI verb from the protocol version rather than a live handshake. Probe details are recorded in `internal/diagnostics`.
