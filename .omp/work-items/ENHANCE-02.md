# ENHANCE-02: Descriptions keyed by tab and label, with CPU content

**Section:** Detail panel descriptions · **Milestone:** independent of parity · **Status:** done
**Depends on:** MD-15 · **Index:** [work items](README.md)

## What this is

`internal/tui/detailmeta.go` answers the detail panel’s three questions. Source and read path come from `detailRegistry`, keyed by tab, section, and label. The description comes from `defaultDescription`, which returns “The X value reported by the Y collector.” for every field except CPU Vendor.

That sentence says nothing about the value. A section-keyed description cannot replace it either, because sections are generated (`Stick %d`, `Card %d`, `format.CPUTypeName`), so every index past the ones written down would miss. Descriptions key on tab and label instead. Source and read path keep their current key.

## How to do it

1. Add `labelRef` with `Tab` and `Label` fields, plus `var detailDescriptions map[labelRef]string`.
2. In `lookupDetail`, fill `Description` from that map by tab and label, then fall back to `defaultDescription` until ENHANCE-09 deletes it.
3. Move the CPU Vendor sentence out of `defaultDescription` and into the map.
4. Write the CPU entries below. One or two sentences each, naming where the value comes from or what the number means. Do not paraphrase the label.
5. Regenerate the corpus files whose detail pane or overlay shows a CPU field. The corpus has no update flag, so replace the affected panel lines by hand and review the diff.

| Label | Must convey |
| --- | --- |
| Vendor | CPUID leaf 0 vendor ID. x86 returns three 12-byte chunks that spell GenuineIntel or AuthenticAMD; ARM returns the implementer name. |
| Implementer, Variant, Part Number, Revision | ARM MIDR fields: implementer code, architecture variant, part number, and revision. x86 parts do not emit them. |
| Code Name | Microarchitecture name inferred from vendor, display family and model, and the brand string. It is not a firmware field. |
| Package | Socket or package name looked up from the codename table. |
| Technology | Process node for the codename. It comes from a table, not from the CPU. |
| Specification | Brand string returned by CPUID leaves 0x80000002 through 0x80000004. |
| Family, Disp. Family | Base family from CPUID, and the display family after the extended-family bits are applied. Software identifies microarchitecture by the display value. |
| Model, Disp. Model | The same pair for the model field. |
| Stepping | Silicon revision inside the model. A later stepping is a mask revision. |
| Temp. | Package temperature from hwmon, an ACPI thermal zone, or the platform sensor, depending on the OS. |
| Instructions | Instruction-set extensions detected at runtime, such as SSE2 or AVX2. It is not the full feature list of the model. |
| L1 Data, L1 Instruction, L2, L3 | Cache size for the level with instance count and associativity. The instance count says how many identical caches exist; it does not say whether they are shared. |
| Voltage | Core voltage from the MSR or hwmon source. Windows exposes no user-mode source, so the row shows unavailable there. |
| Cores, Threads | Physical cores and logical threads. Count is the package total; a type frame counts only that core type. |
| Core Speed | Current clock of the selected core, read when the tab fills. |
| Multiplier | Core Speed divided by Bus Speed, checked against the rated minimum and maximum. |
| Bus Speed | Base clock (BCLK) from the clock source. Most desktop parts use 100 MHz. |
| Usage | Share of CPU time spent outside idle between two samples. The first read after launch can report that it needs two samples. |

## Verification

- `TestDetailDescriptionDynamicSection` resolves `ref("CPU", "#4 E-core", "Cores")` and gets the same description as `#0 P-core`.
- A table test checks Vendor, Stepping, Cores, and Usage against their subjects, and fails any description containing “value reported by the”.
- `TestMasterCorpus` passes after regeneration, and `git diff internal/tui/testdata` shows changes only in detail-panel lines for CPU cases.
- `go test ./internal/tui -count=1`, `go build ./...`, `GOOS=windows GOARCH=amd64 go build ./...`, `go vet ./...`, `task lint`, `task addlicense-check`, and an empty `gofmt -l .` pass.

## Result

`detailDescriptions` is keyed by `labelRef`, so generated sections resolve the same entry. One collision surfaced during the work: `Model` in the Motherboard frame means the board, while `Model` in the Chipset frame means the southbridge, so `detailSectionDescriptions` holds those two exact overrides ahead of the label lookup. CPU carries 27 entries. `TestDetailDescriptionDynamicSection`, the extended coverage test, and the representative table all pass, and the corpus goldens were regenerated with changes confined to detail-panel lines.
