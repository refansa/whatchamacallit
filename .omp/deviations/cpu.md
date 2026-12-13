# CPU deviations

## Unplanned: Ivy Bridge-EP/EX codename and socket rows

**Item**: no work item; a user request after the CPU tab showed `unknown` for an E5-2670 v2.

**Asked**: identify the CPU beyond the CPUID brand string, matching what CPU-Z reports.

**Shipped**: one codename row, `Intel,0x6,0x3E,,Ivy Bridge-EP/EX,22 nm`, one socket row, `Intel,Ivy Bridge-EP/EX,,LGA 2011`, and the removal of the empty-pattern branch in `LookupCodename`. Missing codenames now return `Unknown` with a reason instead of `Known("unknown")`; missing technology and socket data do the same.

**Why**: the 33-row seed belongs to EXTEND-01 and has no row for family 6 model `0x3E`. SMBIOS reports `SOCKET 0` for this board, which `usableSocket` rejects, so the codename has to carry the socket lookup. The empty-pattern branch assigned the fallback entry but never set `found`, so a wildcard row could not resolve at all.

**Risk**: the wildcard row names every family 6 model `0x3E` part Ivy Bridge-EP/EX, which is correct for the E5-2600 v2 and E7-2800 v2 lines but broad by design.

## Unplanned: CPU rows CPU-Z shows that the tab does not

**Item**: no work item; the same user request, after the codename fix.

**Asked**: show what CPU-Z shows for an E5-2670 v2, including Max TDP, QPI Link, Core VID, and the stepping revision.

**Shipped**: the tab identifies codename, socket, and technology. It has no row for Max TDP or QPI Link, no source for Core VID on Windows, and prints the numeric stepping instead of `M0/M1`. Core Speed comes from `NtPowerInformation` and reports the current multiplier.

**Why**: the codename schema has six columns and no TDP field. QPI and VID need MSR or PCI configuration reads, and the privileged helper is a Linux socket, so Windows has no path. Stepping names need a table that does not exist. The table also clips the Specification and Instructions cells; the full strings are in the detail pane and in `report --dump`.

**Risk**: those rows stay blank or `—`, so a reader comparing against CPU-Z will see fewer fields. Under an idle core the speed row shows the current multiplier, not a turbo sample.
