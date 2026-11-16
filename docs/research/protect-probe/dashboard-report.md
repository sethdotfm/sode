# Protect probe with DashBoard, 2026-11-16

Router: Ross Ultrix at 172.17.60.101:8910, matrix 0. The probe ran `-phase live` with sessions A (sends) and B (listens). Seth ran DashBoard and a hardware panel. PROBE_DEV = 126.

Files in `dashboard/`:

- `baseline/`: the read-only baseline from before step 1. The only protect is device 9 on wire 64. `UDX 01` to `UDX 04` (wire 26-29) are on src 58 on all 17 levels.
- `phaselive-150113-*`, `live-session-1.txt`: steps 1-9 (Lock), from 15:01 to 15:27.
- `phaselive-152816-*`, `live-session-2.txt`: the icon check, steps 10-12 (Protect) and cleanup.

No NAK, no bad frame, no dropped link. The longest time from an rx to the probe's DLE ACK was 9.4 ms.

The live output was read in parts during the session, so some presses were found later in the hex logs. Session 1 has a Lock at 15:23:06.384, a Protect at 15:23:07.966 and a release at 15:23:09.753 before the Lock of step 9 at 15:23:14.284. One DashBoard press gives 17 messages in 110-160 ms.

The probe restarted A and B one time, after step 9 (Protect). The restart added a destination argument and the standard protect to live mode.

Seth's words are in double quotation marks.

## Steps

| Step | Question | Answer | Proof |
| --- | --- | --- | --- |
| Before | Which source is BLUE? | Wire src 15 | "Blue is an EVS output channel Router ID 15 (SRC 16)" |
| Before | What is `UDX [10]`? | A matrix panel: sources to 8 destinations, all 17 levels by default | "Panel UDX 10 is the panel open on my screen it shows a matrix of (most) all sources to 8 destinations of UDX 1-4 and DELAY 1-4, I can pick which levels but by default it is all 17." |
| 1 | Where does the probe's protect show, and what owner? | On `UDX 01`, with the owner as a number | A tx `8C 00 00 00 1A 00 7E`, A and B rx `8D 00 00 01 00 1A 00 7E` (23 ms). "UDX 1 shows "VID: Protected \| Owner 126"" |
| 2 | Can DashBoard clear it? | No | "Trying to unlock seems to fail and shows a popup: "Information" "The destination is Protected by Panel: 126"". No rx on A or B. `8B 00 00 01 00 1A 00 7E` after. |
| 3 | Can a hardware panel clear it? | Only a panel whose ID is the same device number | "Trying to unlock from panel "RTR-PNL-EIC-DESK" (112) fails "PROT Off" \*press\* "ProtdBy126"". "Changing the panel id to 126 I see "PROT Local" \*press\* "PROT Off" \*lock clears\*". A and B rx `8F 00 00 00 00 1A 00 00` at 15:11:27.067. Seth set the panel back to 112. |
| 4 | Clear it with 0x8E | Not needed, the panel cleared it | Dump after step 3: only device 9 |
| 5 | Protect on all 17 levels | 17 messages, last 0x8D at 306 ms (about 18 ms each). DashBoard shows one line per level. | A tx `8C 00 LL 00 1A 00 7E`, LL 00-10; A and B rx 17 `8D 00 LL 01 00 1A 00 7E`. Dump `10 7E` on levels 0-16. "It is a list of strings visually: "VID: Protected \| Owner 126" <br> "AUD 1: Protected \| Owner 126"" |
| 6 | Panel take BLUE to `UDX 01` | Refused on all 17 levels. No destination moved. | DashBoard Take Errors: "16/NOV/2026 - 15:14:26 - Panels: UDX [10]" "Route Protected - Route Protected, SOURCES: BLUE, DESTINATIONS: UDX 01, LEVELS: VID, AUD 1, ... AUD 16". No rx on A or B. Interrogates: all four on src 58. |
| 6 | Why did `UDX 02` move on 2026-11-16? | Still open | One press moved only `UDX 01`. "I don't remember putting blue on UDX2 today". |
| 7 | Clear all 17 levels | Cleared. Each 0x8E answered in 10-32 ms. | A tx `8E 00 LL 00 1A 00 7E`; A and B rx `8F 00 LL 00 00 1A 00 00`. Dump as baseline. |
| 8 | Hold kinds in DashBoard | Lock and Protect | "Lock" and "Protect" buttons. "Free" is on the same panel, not tested. |
| 9 Lock | What does a DashBoard Lock look like on the wire? | Details 2, device 10, all 17 levels. A and B both get 0x8D. | A and B rx 17 `8D 00 LL 02 00 1A 00 0A` (15:23:14.284-.445). Dump `20 0A`. `8B 00 00 02 00 1A 00 0A`. `12 00 0A` + `dev00010`. "red padlock icon" |
| 10 Lock | Is a connect refused? | Yes, ACK and no reply | A tx `82 00 00 00 1A 00 63`, nothing; interrogate src 58 |
| 11 Lock | Does 0x8E with device 10 clear it? | Yes | A tx `8E 00 LL 00 1A 00 0A`; A and B rx 17 `8F 00 LL 00 00 1A 00 00`. "It is gone" |
| 9 Protect | What does a DashBoard Protect look like on the wire? | Details 1, device 10, all 17 levels. A and B both get 0x8D. | A and B rx 17 `8D 00 LL 01 00 1A 00 0A` (15:26:05.022-.177). Dump `10 0A`. `8B 00 00 01 00 1A 00 0A`. "Protect set, which shows a blue shield icon" |
| Icon | Which icon do the probe's protects get? | Red padlock, with the word "Protected" | `UDX 03`: tx `8C 00 00 00 1C 00 7E`, rx `8D 00 00 01 00 1C 00 7E`. `UDX 04`: tx `0C 00 00 1D 7E`, A rx `0D 00 01 00 1D 7E`, B rx `8D 00 00 01 00 1D 00 7E`. Both dump `10 7E`. "Both show as red padlocks". "your red padlock uses the "Protected" word in the log, but my red padlock uses "Locked" and my blue shield uses "Protected"" |
| 10 Protect | Is a connect refused? | Not tested under a Protect. At 15:29:11 a DashBoard Lock replaced the Protect on `UDX 01` (A and B rx 17 `8D 00 LL 02 00 1A 00 0A`), before this step. The connect met that Lock: ACK and no reply. | A tx `82 00 00 00 1A 00 63`, nothing; interrogate src 58 |
| 11 Protect | Does 0x8E with device 10 clear it? | Not tested under a Protect. It cleared the Lock from 15:29:11. | A tx `8E 00 LL 00 1A 00 0A`; A and B rx 17 `8F 00 LL 00 00 1A 00 00` |
| Extra | A Lock that Seth set on `UDX 02` | Details 2, device 10, all levels. Seth's unlock reached both sessions. | A and B rx 17 `8D 00 LL 02 00 1B 00 0A` at 15:29:11.914 and 17 `8F 00 LL 00 00 1B 00 00` at 15:34:42.618 |
| 12 | Device 9 on destination 65 | A Lock held by the XSM panel | "65 EMB PGM SEND shows PGM as it should and it is "Locked" with a red padlock". "Device 9 is XSM Panel (Transmission control)". Dump `20 09`. |
| Cleanup | Back to the baseline? | Yes | tx `8E 00 00 00 1C 00 7E` and `8E 00 00 00 1D 00 7E`, rx `8F 00 00 00 00 1C 00 00` and `8F 00 00 00 00 1D 00 00`. Dump and sources match the baseline. Seth: DashBoard shows no hold on `UDX 01` to `UDX 04`. |

## What the details byte means

On this router, the details byte of 0x8B, 0x8D and 0x8F, and bits 4-5 of a 0x94 entry, have these meanings:

- 0: no hold.
- 1: Protect. DashBoard's word is "Protected". The probe's 0x8C and 0x0C, and DashBoard's Protect button, both set details 1.
- 2: Lock. DashBoard's word is "Locked". DashBoard's Lock button sets details 2. Device 9's hold on destination 65 is details 2, and DashBoard shows it as "Locked".

Details 3 was not seen. SW-P-08 gave no way to set a Lock.

## Router behavior

- When a session sends 0x8C or 0x8E, the router sends 0x8D or 0x8F to that session and to B. B had sent interrogates before each of those steps. In Phase 2 on 2026-11-16, B had sent nothing and got nothing. It is possible that the router sends these messages only to sessions that have sent at least one message. This is not proved.
- The router sends 0x8D and 0x8F for a hold set or cleared on DashBoard or a hardware panel to A and B. So Sode's session gets them.
- The session that sends 0x0C gets 0x0D. B got the extended 0x8D for the same change.
- A hold on a level refuses a panel take on that level, a DashBoard take on that level and a SW-P-08 connect. A take on other levels goes through.
- Only the same device number clears a hold. The router does not check who sends that number. A SW-P-08 client cleared a DashBoard Lock and a DashBoard Protect with device 10. A panel cleared a SW-P-08 protect after its ID was set to 126.

## Phase 2 "Not proved" list, now

| Item | Now |
| --- | --- |
| The owner name that DashBoard shows for device 126, and if DashBoard or a panel can clear it | Proved. DashBoard shows "Owner 126" and cannot clear it. A panel can clear it only with ID 126. |
| What details 1 and 2 mean | Proved: 1 is Protect, 2 is Lock |
| If one message can set a protect on all levels | Still open for SW-P-08: each 0x8C sets one level. DashBoard sets all 17 levels with one press, as 17 0x8D messages. |
| If the router lets a connect through for a session that sends some device number | Still open. SW-P-08 connects have no device field. |
| If 0x11 and the standard messages split numbers at 128 or 256 | Still open. All numbers were below 128. |
| Which source BLUE is | Proved: wire src 15 |

## Still open

- If 0x8E with a panel's number clears that panel's Protect. Steps 10 and 11 met a Lock that replaced the Protect at 15:29:11.
- Why `UDX 02` moved to BLUE on 2026-11-16.
- Why DashBoard shows a red padlock for a device 126 Protect and a blue shield for a device 10 Protect. Both are details 1. The wire data does not show the difference.
- If the router sends protect messages to a session that has sent nothing.
- What DashBoard's "Free" button does.
