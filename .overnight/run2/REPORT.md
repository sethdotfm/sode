# Run 2 report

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

## Left
