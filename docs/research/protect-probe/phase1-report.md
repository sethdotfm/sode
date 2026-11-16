# Protect probe, Phase 1 (read only), 2026-11-16

Router: Ross Ultrix at 172.17.60.101:8910, matrix 0, wire levels 0-16. Tool: `cmd/swp08probe` on branch `spike/protect-probe`.
The probe sent only 0x66, 0x93, 0x81, 0x8A and 0x11. The code refuses every other command in Phase 1.

Logs:

- `phase1-names-stop-hex.log`: the first try. It stopped at the name check because the prompt gave `UDX  01` (two spaces) and the router has `UDX 01` (one space). Seth approved the one-space names.
- `phase1-hex.log`, `phase1-results.json`: the full Phase 1 run.
- `run2/`: a second run of the same reads, with 0x8A on levels 0, 1, 5 and 16. It confirms the 0x8B byte order. The baseline, sources and device list are the same in both runs.

No NAK, no bad frame, no dropped link. The probe sent each DLE ACK at most 4.1 ms after the rx (run 1) and 0.25 ms after the rx (run 2).

## Allowed destinations

| Name | Wire dst | Display |
| --- | --- | --- |
| `UDX 01` (SPARE_DST) | 26 | 27 |
| `UDX 02` | 27 | 28 |
| `UDX 03` | 28 | 29 |
| `UDX 04` | 29 | 30 |

Each name matches one destination. The match is exact.

## Results

1. Protect dump (0x93), 17 levels: 12 messages of 0x94 per level, 720 entries. There is one protect on each level, wire dst 64 (display 65), raw `20 09` (state 2, device 9). There are no other protects. Devices in use: 9 only. PROBE_DEV 126 is free. A full dump of one level takes 44-121 ms.
2. 0x8A (matrix, level, dstHi, dstLo) works. The router answers with a 0x8B in 5-9 ms. The 0x8B has 7 data bytes, in this order: **matrix, level, details, dstHi, dstLo, devHi, devLo**. Proof:
   - `8A 00 00 00 40` gets `8B 00 00 02 00 40 00 09` (level 0, details 2, dst 64, device 9).
   - `8A 00 10 00 40` gets `8B 00 10 02 00 40 00 09` (level 16).
   - `8A 00 00 00 1A` gets `8B 00 00 00 00 1A 00 00` (UDX 01: details 0, device 0).
   - The details value 2 agrees with the dump's state bits (`20` = state 2).
3. 0x11 `11 00 09` gets `12 00 09 64 65 76 30 30 30 30 39` in 5-6 ms: devHi/devLo (or div/mod 128, which is the same for 9), then 8 characters, `dev00009`.
4. Sources by wire level (wire src), the same on both runs:

   | Dst | Level 0 | Levels 1-2 | Levels 3-16 |
   | --- | --- | --- | --- |
   | UDX 01 | 98 | 2498 | 98 |
   | UDX 02 | 99 | 2498 | 99 |
   | UDX 03 | 100 | 2498 | 100 |
   | UDX 04 | 101 | 2498 | 101 |

   The router answers each 0x81 with a 0x83 in 5-9 ms.

## Problem found in Sode

`swp08.Parse` reads a 7-byte 0x8B/0x8D/0x8F as details, matrix, level, dst, device. The Ultrix sends matrix, level, details, dst, device. For dst 64, Parse gives level 2, matrix 0 and Protected false, but the destination is protected. Sode does not send 0x8A today, so this only affects 0x8D/0x8F broadcasts, if the router sends them in the same order. Phase 2 checks that. This probe does not change product code.

## Not proved

- The name of the details values. 0 is "not protected" and 2 is the state the router uses for device 9. What 1 and 3 mean is not known.
- If 0x8D and 0x8F use the same order as 0x8B. Phase 2 checks that.
- If 0x11 uses a 7-bit (div/mod 128) or 8-bit (hi/lo) device split. Device 9 cannot tell them apart.
- The full SW-P-08 spec was not found. Lawo's driver list confirms only that 139 (0x8B) is the extended protect tally.
