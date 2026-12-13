# First native Windows run

**Status:** proposed. No code is part of this document; the work items below carry it.

## Trigger

The project had only ever cross-compiled for Windows. On 2026-12-12 the first native run on an AMI X79 host exposed failures the Linux suite cannot see. The evidence is recorded per area in [the deviations](../deviations/README.md): MB-01, CAC-03, GPU-01, GPU-02, and the Windows test and lint lane.

The run produced four classes of problem:

- The SMBIOS parser rejects the firmware table, which blanks the Motherboard and Memory tabs and the CPU bus clock.
- The non-Linux cache clock reads the wall clock, so short measurements report 0.0 MB/s.
- `task test` and `task lint` cannot pass on a Windows checkout, because of CRLF line endings, Linux-only test expectations, and Linux-only helpers that the Windows build leaves unused.
- Several Windows rows are empty or wrong: GPU names and bus address, CPU temperature and usage in one-shot commands, and the way failures render in reports.

## Scope

In scope: `pkg/dmi`, the cache clock, test and lint portability, the Windows PCI and GPU metadata, the CPU temperature and usage fills, and the report states.

Out of scope: Windows GPU telemetry, VRAM, VBIOS, API versions, and Resizable BAR, which are deliberate deviations in [graphics.md](../deviations/graphics.md); the Windows EFI PK row, which is deliberate in [motherboard.md](../deviations/motherboard.md); the codename table, which is EXTEND-01; and the CI workflows, which are CI-01 through CI-05.

## Items

| Item | Fixes | Depends on |
| --- | --- | --- |
| [WIN-01](../work-items/WIN-01.md) | Recover from a malformed SMBIOS structure | MB-01 |
| [WIN-02](../work-items/WIN-02.md) | WMI fallback for board, BIOS, and DIMMs | MB-01, MEM-01, WMI-01 |
| [WIN-03](../work-items/WIN-03.md) | Monotonic cache clock on non-Linux | CAC-03 |
| [WIN-04](../work-items/WIN-04.md) | Force LF in the checkout | - |
| [WIN-05](../work-items/WIN-05.md) | Gate Linux-semantics collector tests | WIN-04 |
| [WIN-06](../work-items/WIN-06.md) | Clean the Windows lint lane | WIN-04, WIN-05 |
| [WIN-07](../work-items/WIN-07.md) | Resolve the PCI bus address and names on Windows | GPU-01, GPU-02 |
| [WIN-08](../work-items/WIN-08.md) | Honest CPU temperature and usage rows | CPU-11, CPU-16 |
| [WIN-09](../work-items/WIN-09.md) | One degradation policy and detail in reports | WIN-01, WIN-02 |

## Order

WIN-04, WIN-05, and WIN-06 come first because they make the Windows suite trustworthy; without them every later item is judged by a red run. WIN-01 and WIN-02 restore the Motherboard and Memory tabs. WIN-03 restores the cache numbers. WIN-07 through WIN-09 are the output corrections.

## Verification

A Windows host is the judge. Each item carries its own checks, and the plan is complete when `go build ./...`, `go vet ./...`, `test -z "$(gofmt -l .)"`, `go test ./...`, and `task lint` pass on Windows, and `whatchamacallit memory`, `motherboard`, `cpu`, `graphics`, and `caches` show no blank or zero row that has a source on that machine.
