# Run 2 report

## Is it ready to deploy?
Yes, for a first use on one desk, after you did the five things under "Try by hand". Agents and headless Chrome tested it against the simulator only. No person and no real router did.

## What changed most
- Panels: the line at the top says what is staged, what Take does, and that a take failed. Long names get smaller before they are cut. The current source stays on each destination, also in a small window.
- Home: "Currently on" heads both sides. The header says "Sode". Undo shows the same table as a take.
- One word for one thing: "Staged", "Currently on", "Showing here", the verbs on buttons, the names of dialogs.
- Settings, setup and Lock: the texts say what a choice does. Focus goes to a useful place.
- History and Log: who did it, on which panel, and problems only.
- Motion: no key waits for a motion. A scroll to a place takes 1 s.

## Removed, and why
- Filters on the panels list that no panel has: a press on them found nothing.
- The fade of a theme change: presses were lost in it.
- The delay after a PIN.

## Try by hand
1. Make a take, a failed take and an Undo on a Buttons panel. Read the line at the top.
2. Use a panel on a real phone, also with "Hold to take".
3. Lock, type the PIN and press Enter by habit. Nothing must open.
4. Jump between Settings topics, and judge the 1 s scroll.
5. Open a panel of many columns in a narrow window.

## Set by the owner on 2026-12-31
- Usage: 20% in total by the end of run 2. The meter was at 11% when run 2 started.
- The goal: "UI and UX improvements and consistency". So the design tickets come first. R1 and R11 follow if usage is left. R3, R12 and the cleanup (R13 to R16) are deferred, and their issues stay open.
- One pull request, `integration/run2-design` into `main`, in place of three. The first of the three would hold tools for the review only.
- A new panel stays Public by default ("Public is fine").
- "Staged" is the word for a route that waits for Take ("Staged is clearer? Next? Next what?"). It replaces "Next" on the buttons. The owner did not decide the color: it is still orange on Home and Grid panels, and yellow on the buttons.
- Models: Sonnet and Opus, with Fable for the key review only.

## The owner must confirm
- Home and phone (R8): while you type, the phone's "Currently on" card is at the top. Esc clears a text with no match in one press. The phone's "Protected" badge is on a second line, and a History row there can be 112 px high (100 before). The Undo Confirm shows the same table as a take.
- Lock: the number pad comes with the frame, not after it. A change of theme has no fade.
- After a sign-out the sign-in has the last name again, as the docs say.
- C51 is not built: the Find/Filter switch keeps the look of 2026-11-21.

## Choices
- Motion audit (asked by the owner on 2026-12-31): `docs/research/motion-2026-12-31.md`. The keys work 145 ms after a PIN (1861 before), each jump to a place takes 1 s (the owner set it after the audit), and no key waits for it. Kept on purpose: the Lock's frame and the flight of its name, the row of a new History entry, the pulses of staged and lost things, each safety time.
- After the PIN, one Enter by habit is dropped for a second, since the Lock no longer covers it.
- Review: one round, four reviewers (three Opus on a running Sode, one Fable on 366 pictures, who also judged). 115 findings, 59 fixes to build. Five faults were planted: the three live reviewers found theirs. The judge did not name its one (a button 5 px too low on the panels list), so small misalignments can be left.
- Not built, and they break a must: the wizard keeps 17 levels for a router with fewer (it needs a server probe; a sentence warns now), and a Guest can take after Sign out on the Lock (the owner was asked).
- `TestChromeAuditCompare` differs in 4 older states between two runs on the same code (focus, order of History rows). It matters for the cleanup, which is deferred.

- Kit and words (R6): the tie line picker keeps its button places. The phone's Presets strip says only "No presets yet." The desktop asks before it leaves after one added destination, the phone from two. After a sign-in the focus goes to Source.
- Setup and Settings (R10): with no router answer, a second Next goes on without it. A panel's client reads "kept" only while it is live. Roles under Administrator see no reason in the Log.
- History and Log (R9): time with Sode off still counts as down, and the docs say "no data". A take with a panel's own key says "by Guest on panel X". Lost counts as a problem.
- Panels (R7): new API field `instancesLost`. A page that a person closed is not lost. Fewer than three columns of buttons in a narrow window. A cell no longer grows with a long name.
- Last look: under 768 px a panel of many columns scrolls sideways, and its rows get higher. A caption on Take that has no room is still cut in the middle on a 320 px phone at Scale 150.

## The last look
One Opus reviewer read the whole change and did the main jobs. No wrong take, no leak and no keyboard trap. It found 12 faults, 2 of them serious (both in small windows). Nine are fixed. CI then found four more small-window faults, which are fixed too: Take cut to "Hol…o take" on a phone, small text on Take of a Grid panel, the editor's menu past the window, and cut names in the panels list.

## Left
- A Public panel says "Signed in as X" while History says "by Guest" for its takes.
- To add a Standard user takes 11 steps and three Saves.
- Add user moves the controls under it down. This is older than run 2.
- 768 px at Scale 150: the user's name in a panel's header is cut.
- 844x390 at Scale 150: cells of a panel with many rows are too low for names.
- Two routers: checked in code, pictures and browser checks, not by the last reviewer in a running Sode.
- Deferred, issues open: R1 (scroll bars, Scale Auto), R3 (kit audit), R11 (docs pages), R12 (more review rounds), R13 to R16 (cleanup).

## Deferred issues, all still open
- #606 Integrate and release Sode v2.0
- #889 v2 gate: Human-written docs and an offline user manual with UI links
- #1114 Run 2, R1: Kit inventory, big scroll bars and Scale Auto
- #1116 Run 2, R3: Kit audit and kit issues
- #1124 Run 2, R11: Docs pages
- #1125 Run 2, R12: Later review rounds
- #1126 Run 2, R13: Cleanup of the web code
- #1127 Run 2, R14: Cleanup of the Go code
- #1128 Run 2, R15: Cleanup of the tests
- #1129 Run 2, R16: Docs and agent notes agree with the product
