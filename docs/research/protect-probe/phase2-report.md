# Protect probe, Phase 2 (writes), 2026-11-16

Router: Ross Ultrix at 172.17.60.101:8910, matrix 0. SPARE_DST = `UDX 01` (wire 26, display 27). PROBE_DEV = 126. The probe used only `UDX 01` for protects and connects. Cleanup also read and restored `UDX 02` to `UDX 04`.

Logs are in `phase2/`: `phase2a-144110-*` (steps 1-5) and `phase2b-144547-*` (steps 7, 8 and cleanup). The baseline is `pre2a/phase1-results.json`, read just before 2a. It is the same as the Phase 1 run.

No NAK, no bad frame, no dropped link. The longest time from an rx to the probe's DLE ACK was 7.9 ms.

## Answers

| Step | Question | Answer | Proof |
| --- | --- | --- | --- |
| 1 | Does 0x8C protect a destination? | Yes, in 23 ms | A tx `8C 00 00 00 1A 00 7E`, A rx `8D 00 00 01 00 1A 00 7E` |
| 1 | Does B get the 0x8D? | No | No rx on B in 1.5 s |
| 1 | 0x8D layout | Same as 0x8B: matrix, level, details, dstHi, dstLo, devHi, devLo. Details is 1. | above |
| 1 | 0x11 for device 126 | `12 00 7E` + `dev00126` in 6 ms | A rx `12 00 7E 64 65 76 30 30 31 32 36` |
| 2 | One level or all? | Level 0 only | Dump: wire 26 is `10 7E` (state 1, device 126) on level 0, `00 00` on levels 1-16 |
| 3 | Is A's connect refused? | Yes, with no reply. The router ACKs the message, then sends no NAK and no 0x84. | A tx `82 00 00 00 1A 00 63`, then 0x83 says src 98 (`00 62`), not 99 |
| 3 | Is B's connect refused? | Yes, the same way | B tx `82 00 00 00 1A 00 63`, B rx `83 00 00 00 1A 00 62` |
| 3 | By device or by session? | It blocks every SW-P-08 session, the one that set it too. A connect has no device number, so this does not show if a device could pass. | above |
| 4 | Is B's 0x8E with device 127 refused? | Yes, with no reply. The protect stays. | B tx `8E 00 00 00 1A 00 7F`, nothing back; then `8B 00 00 01 00 1A 00 7E` |
| 5 | Does the protect outlive the session? | Yes | After A closed, A2's dump and `8B 00 00 01 00 1A 00 7E` |
| 5 | Does B get a message when A closes? | No | No rx on B |
| 6 | Does DashBoard show the lock? | Yes, on `UDX 01` level 0 (VID) only | Seth, DashBoard |
| 6 | Can a Ross panel take the destination? | No, on VID | DashBoard log 14:44:23: `Panels: UDX [10]`, "Route Protected", BLUE to UDX 01, VID |
| 7 | Does 0x8E with PROBE_DEV clear it? | Yes, in 25 ms | A tx `8E 00 00 00 1A 00 7E`, A rx `8F 00 00 00 00 1A 00 00` (details 0, device 0) |
| 7 | Does B get the 0x8F? | No | No rx on B |
| 8 | Standard 0x0C | Protects level 0, in 22 ms | tx `0C 00 00 1A 7E`, rx `0D 00 01 00 1A 7E` |
| 8 | Standard 0x0E | Clears it, in 17 ms | tx `0E 00 00 1A 7E`, rx `0F 00 00 00 1A 00` |

The standard 0x0D/0x0F layout that fits the frames is: matrix/level, details, multiplier, dst mod 128, device mod 128. This is the extended order. Dst 26 and device 126 are below 128, so the multiplier bits are not tested.

## Cleanup

Cleanup found `UDX 01` on src 15 on levels 1-16, and `UDX 02` on src 15 on all 17 levels. The probe did not make these routes. The only connects it sent before cleanup were the two refused step 3 connects on level 0. The most probable cause is the panel test in step 6 (BLUE to UDX 01): the VID level was refused and the other levels were not. Cleanup put all 33 back to the baseline sources, and each one got an 0x84. Then the protect dump matched the baseline, and the sources on `UDX 01` to `UDX 04` matched it too. There is no protect left from device 126.

The restore 0x84s have 7 data bytes, for example `84 00 01 00 1A 09 C2 00`. The last byte is 00. Sode reads the first 6.

## Problem found in Sode

`swp08.Parse` reads a 7-byte 0x8B/0x8D/0x8F as details, matrix, level, dst, device. The Ultrix sends matrix, level, details, dst, device. Thus Sode would read the 0x8D in step 1 as level 1, matrix 0, not protected. The router sends 0x8D/0x8F only to the session that sent the protect, so Sode sees them only for protects it makes itself.

## Not proved

- What owner name DashBoard shows for device 126, and if DashBoard or a panel can clear the protect. These were not checked before 2b cleared it.
- What details 1 and 2 mean. The probe's protect is 1. Device 9's protect (wire 64, display 65) is 2.
- If a protect on one level can be set on all levels with one message. Each 0x8C and 0x0C protected only the level it named.
- If the router lets a connect through for a session that sends some device number. SW-P-08 connects have no device field.
- If 0x11 and the standard protect messages split numbers at 128 or at 256. All numbers used were below 128.
- Which source BLUE is (src 15 is a guess from the cleanup data).
