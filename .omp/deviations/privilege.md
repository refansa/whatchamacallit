# Privileged helper deviations

## PLT-15: protocol version 2

**Item**: PLT-15, privileged DMI read.

**Asked**: add a bounded DMI verb to the helper and extend the protocol.

**Shipped**: frame version 2 with a 4 byte length field, so one response can carry the 24 to 31 byte entry point plus a table up to the 64 KiB SMBIOS limit. Version 1 used a 2 byte length capped at 1 KiB, which cannot hold that pair.

**Why**: keeping the 2 byte length would have forced either a chunked verb or a fake size cap below the specification's maximum. The version byte exists to make this kind of change explicit.

**Risk**: a root helper left running from a build older than this change rejects version 2 frames. `PLT-14`'s "an already running helper is not relaunched" check will not replace it, so upgrading the CLI requires stopping the old helper once.
