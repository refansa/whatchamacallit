# Verification and parity proof

CPU-X proves itself two ways: shell tests that pin its parsing expressions against captured driver output, and a CI step that runs the binary with `--issue-fmt` and fails on an error. Both are cheap and both catch real regressions. This page adapts both, plus the golden-file technique that a closed-source tool like CPU-Z makes necessary.

## What “parity” means as a test

A claim of parity is only testable against a reference. For CPU-X that reference is the binary itself: build CPU-X 5.4.1, run `cpu-x --dump`, and compare its output with ours on the same machine. The comparison is field by field and uses a normalizer, because label text, ordering, and spacing differ.

```text
field key:  tab/frame/label, lowercased, punctuation stripped
field value: trimmed, units normalized (GiB to GiB, MHz to MHz),
             numbers compared with a tolerance where they are measurements
```

Three comparison classes:

| Class | Examples | Rule |
| --- | --- | --- |
| exact | vendor, codename, specification, board model, BIOS version | string equality |
| tolerant | core speed, temperature, voltage, cache bandwidth | within 2 % or one display unit |
| presence | EFI PK, SPD-only fields | both empty is a pass, one empty is a failure to investigate |

## Fixture tests per parser

Every parser reads from an `io.Reader` and is tested against a captured file. This is the CPU-X model, translated to Go.

| Parser | Fixture source | Fixtures to capture |
| --- | --- | --- |
| `cpuid` leaves | a CPUID dump file, same idea as `CPUX_CPUID_RAW` | one Intel hybrid, one AMD Zen, one old AMD, one ARM64 |
| `/proc/meminfo` | real file | two machines with different swap states |
| `/proc/stat` | two snapshots one second apart | idle and loaded |
| `/proc/cpuinfo` | real file | Intel, AMD, ARM64 |
| `/etc/os-release` | real file | Ubuntu, Fedora, Arch, Alpine, missing file |
| sysfs `cache/index*` | directory tree | Intel, AMD |
| hwmon | directory tree with `name`, `temp*_label`, `temp*_input` | `coretemp`, `k10temp`, `zenpower` |
| DMI table | binary `DMI` file | laptop, desktop, VM |
| `pci.ids` | the real file | pin a subset, not the whole 1 MB |
| `nvidia-smi` CSV | text | one GPU, two GPUs, `nvidia-smi` absent |
| `radeon_pm_info` | text | the CPU-X sample set |
| `pp_dpm_sclk` and `pp_dpm_mclk` | text | the CPU-X sample set |
| nouveau `pstate` | text | the CPU-X sample set |
| SPD | binary EEPROM dump | DDR4, DDR5, one empty slot |
| EDID | binary blob | one 1080p, one 4K |

The GPU fixtures can be taken directly from `tests/awk/samples` and `tests/grep/samples` in the CPU-X tree, and the expected values from `tests/awk/results` and `tests/grep/results`. Reusing them is legitimate, keeps the parsers comparable, and means a failure is a genuine behavioural difference rather than a difference of sample.

## Golden output

Three golden files, regenerated only on purpose:

- `testdata/golden/system-info.txt`, the current boxed command output; regenerate only when the layout changes deliberately
- `testdata/golden/dump.txt`, the CPU-X-shaped tree over a fixed model
- `testdata/golden/report.json`, the machine-readable form

The dump golden is built from a model constructed in the test, not read from hardware, so it tests the renderer alone. A second golden, taken from a live machine, is used for the parity comparison in the section above and is never committed, because it contains hostnames and serial numbers.

## Capability matrix test

One test asserts the platform capability table instead of asserting each collector.

```go
type capability struct {
    field     string
    linux     State
    windows   State
}
```

The table lists every field from [04-gap-cpux.md](04-gap-cpux.md) with the state each OS is expected to reach. The test walks the table and fails when a field is `StateUnavailable` on an OS where it should be known, or known on one where it should not be. That catches the common regression where a field silently disappears behind a build tag.

## Privilege tests

Two, and neither needs root in CI.

The unprivileged test runs every collector with a stub `Privileged` that fails every call, then asserts that each field which depends on it reports `StateUnknown` and that no collector returns an error that aborts the command. That is the behaviour that keeps a non-root run useful.

The privileged test runs in a container with a helper, and asserts the four verbs round-trip and that a non-root caller without a policy grant is refused.

## Cross-OS build test

`GOOS=windows go build ./...` and `GOOS=linux go build ./...` must pass, and the tree must build for a third OS or fail loudly rather than producing a binary that reads nothing. The current tree already fails `GOOS=darwin` with four undefined functions, which is the right failure mode, and the new layout should keep it by having each collector declare its build tags.

## Continuous integration

The repository has no CI today. Parity needs three jobs:

1. `go build ./...` for both target OSes, plus `go vet ./...`.
2. `go test ./...` with the fixture suite.
3. A hardware job on at least one Linux and one Windows runner that runs the binary and asserts that no field that should be known is empty. CPU-X’s equivalent is `cpu-x --issue-fmt || error=1`, and its value is that it fails on a crash or an empty field without asserting exact values.

## What cannot be verified here

Three claims stay unproven until hardware is available, and the plan should say so rather than imply coverage:

- per-core temperature and voltage on Windows, which needs vendor APIs we have not chosen
- hwmon behaviour on drivers other than the four CPU-X names
- SPD and memory-timing parsing, which is CPU-Z delta work and needs real modules

Each of those gets a fixture as soon as a sample exists. Until then the collector reports `StateUnknown` and the capability matrix marks it as expected-unknown, so the absence is a recorded decision rather than a silent gap.
