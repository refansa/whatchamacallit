# Write detail descriptions

The TUI detail panel shows one short paragraph for every field. This page records how that paragraph is written, so the voice stays the same as the panel grows. It covers the voice, the wording to leave out, and where the text lives.

## Voice

Describe the thing, not the program. Open the way a reference work opens an entry. Say what the value is, in one or two sentences, in present tense and active voice. “The vendor that designed the processor, such as Intel, AMD, or Arm” is the shape to aim for.

Gloss a term the reader may not know, in the same sentence. Name the mechanism in plain words, as in “the largest cache on the processor and usually shared by its cores”. Keep a unit when the value has one, and say “usually” when the unit is not fixed.

Leave out what the two lines above the text already say. Source and Read path already say where the value comes from. The description never repeats a collector name, a sysfs or registry path, a CPUID leaf, or an SMBIOS record. Wording such as “reported by” or “compiled into the binary” describes the program. That wording belongs in Source or Read path.

Mention the platform only when the value itself changes form. A user ID becomes a security identifier on Windows, so the text says so. Memory free space is the same kind of quantity on both systems. The text explains the quantity, and the two lines above carry the split.

## Wording to avoid

| Instead of | Write |
| --- | --- |
| The vendor ID the processor returns in the CPUID vendor leaf. | The vendor that designed the processor, such as Intel, AMD, or Arm. |
| Device name resolved from the `pci.ids` table, embedded or cached, with the Windows registry as the adapter source. | The model name of the graphics adapter. |
| Core voltage from the MSR or hwmon source. Windows has no user-mode source, so the row shows unavailable there. | The voltage supplied to the processor cores, usually in volts. |
| Primes found so far during the run. It grows with runtime, so compare runs only with the same duration and thread count. | The number of primes the benchmark has found, which measures processor throughput. |

## Where the text lives

The text sits in `internal/tui/detailmeta.go`. `detailDescriptions` is keyed by tab and label. A generated section such as `Stick 3` or `#4 E-core` resolves the same entry as its first instance. A label that means two things in one tab gets an entry in `detailSectionDescriptions`. That entry is checked before the label lookup. A field with no entry shows no paragraph at all; the panel has no fallback sentence.

`TestDetailDescriptions` checks one keyword from a representative description per tab. New wording either keeps that keyword or updates the matching row. The corpus under `internal/tui/testdata/master-detail` freezes the rendered panel, so regenerate it whenever the text changes.
