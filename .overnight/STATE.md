# State

run: 2
phase: building
session: session_01EGyR6Mq3UnVmipbzDiQohn
last step: 2027-01-02T01:11:55Z All safety fixes merged into integration/run2-cleanup, with docs/safety.md. CI runs; then one pull request for the owner
heartbeat: 2027-01-02T01:24:47Z

Approved: run 1 with its merge into main after the gate, then run 2 with no merge. Run 3 after the owner merged run 2.

## Tools (step 5)

- Go 1.27.5, Node 22, Prettier, ESLint and staticcheck: work.
- Chrome: works. All `TestChromeButtonsStayInPlace*` checks passed on `main`.
- `gh` write to sethdotfm/sode: works (REST only. `gh auth status` and `gh issue list` fail here since GraphQL is off, so `check.py` reads the issues through a REST stand-in outside the repo).
- `belaylab/ui`: read works (0.2.5 is there). No write, so run 1 does without it, as SETUP.md allows.
- Docker: no daemon here. Compose checks run in CI.

## Usage cap (owner, in the session of run 1, 2026-12-31 07:52Z)
The owner said: "This project has used 10% of my limit so far. I don't want to use more than 20% in total by the end of round 2."
- This goes before the plans of run 1 and run 2. A session cannot read the owner's usage meter.
- No agent that the plan does not need. One builder at a time where it can be. No speculative reviews.
- After run 1 is merged, stop and ask the owner for the meter. Do not start run 2 before the owner answers. A session that the schedule starts obeys this too: it ends at once if the state is "waits for the owner's meter".
- The owner's goal, 2026-12-31: "The biggest goal of this work is UI and UX improvements and consistency." When usage is short, that work comes first.
- Models (owner, 2026-12-31): "Let's lean on Sonnet and Opus over Fable except for the key reviews." This goes before the model lines of PLAN.md. Fable: the one final review of run 1, and R5 of run 2. Opus: hard builds, the judge of the cold test, the gate. Sonnet: mechanical work, small fixes and the cold test's testers.
- Order of run 2 (the owner answered "Seems legit" to it, 2026-12-31): R2, R4, R5, then R6, then R7 and R8, then R10 and R9. If usage is left: R1, R11. Not now: R3, R12, R13 to R16; their issues stay open. A short R17 for each pull request. The owner's meter reading after run 1 decides how much of it is built.
- Run 2 started after the owner's meter reading (2026-12-31): 11%. The owner: "Public is fine" (a new panel stays Public) and "Staged is clearer? Next? Next what?" (the word on the buttons).
- When run 2's pull request is ready, stop and ask the owner. Do not start R1 or R11 without a new meter reading.
- Owner, 2026-12-31, during run 2: "I don't like the blank space. Make a decision." (the empty title room in Home's header: it now says "Sode"). "doublecheck animations throughout too. They can be a useful tool when scrolling to keep operator awareness, but they can also be pointless delay. Audit them."
- Owner, 2026-12-31, on the motion audit: "I think we target 1s animations. Too fast and it breaks the point." So a motion that shows a place or a change takes about 1 s, and no input waits for it. Hover, press and menu feedback stays quick.
- Owner, 2027-01-01 (UTC), after run 2's report: "Merge and build edge". So PR 1140 was merged on the owner's order. Run 3 does not start before the owner gives a new meter reading.
- Owner, 2027-01-02 (UTC): "Usage at 18 now. Let's limit future work today to 25 total." So the meter was 18% after run 2, and work stops at 25% in total. The owner reads this by text message: keep messages very short.
- Owner, 2027-01-02, for a beta review with stakeholders on Monday: "I'd rather put the effort into reviews and code cleanup." "good bones and very very solid structure and safety over all else". "We need to prove that this tool is safe, reliable, never lies, always does what it's asked, logs everything, etc." The demo rehearsal is separate and not ours. So: R12 as a safety review, then R13 to R15 for structure. Cap 25% in total.
- Owner's answers: whether a Guest can take after Sign out depends on the access level (as it is now, no change). Home gets Clear before Take. Tab on Home stays (Enter and Esc cover it).
- Messages to the owner: text-message length, no suggestions at the end.
