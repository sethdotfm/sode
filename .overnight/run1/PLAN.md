# Run 1 plan

Process: `.claude/skills/overnight/RUN.md`. This plan wins where they differ. Spec: `run1/SPEC.md`. Tickets: `run1/TICKETS.md`, then the issues made from them.

## Setting
- One cloud session is the orchestrator. Setup is as in the plan of 2026-12-24: check out `overnight/next-list`, copy the plan, ledger and skills into place, then check out the base. Never merge that branch.
- Base `origin/main`. One integration branch, `integration/run1`, with one draft PR into `main`. Merges into it do not wait for CI.
- Nobody is watching. Never stop for a question. Take the choice nearest to the spec and past owner decisions, and list it.
- A usage limit can stop the run. Push after each step and keep the ledger exact, so that a new session can continue.

## Streams (at most 4 builders)
| Stream | Tickets in order | Owns |
|---|---|---|
| 0 | T1 | all files, alone |
| editor | T2, T3 | the panel editor |
| panel | T4, T5, T6 | the live panel page |
| access and setup | T7, T10 | Lock, PIN, setup, tie lines |
| home | T8, T9 | Home, History, phone, Log |
| last | T11, then code-review, then CI | |

`panels.css` is shared by editor and panel. Each stream touches only its own block. The merger checks the pictures of both after each merge.

## Rules
- Simulator only. No real router and no production server. The repo is public: invented names in code, pictures and text. No PINs or keys.
- AGENTS.md applies in full. Fix a cause and not its symptom. No new flag, wrapper or special case where a deletion or a clearer rule does the work.
- Builders use `tdd`. UI builders also read `impeccable` (Operate mode) before they draw. Comments: a reason in one line, or none.
- Models: opus builds, sonnet for T9 and T10, fable reviews and judges T11.
- The builder of a ticket never reviews it.

## Done
1. All tickets merged or skipped with a reason, T11 passed, `code-review` has no open must-fix, and CI is green with no flaky warning.
2. REPORT.md: pictures before and after for the popup and the picker, choices made, and what is left.
3. The orchestrator marks the PR ready. It does not merge.

## Gate before run 2 (the planning session, not this run)
The owner approved the merge on these terms, 2026-12-30, and is asleep. The planning session checks the CI, opens the build, does the Builder and Producer jobs of T11 itself, then merges. If a job fails, it sends the finding back and does not merge.

## Deferred, with reasons
- 606: the release is the owner's step. 889: the docs exist, and the owner edits the words. 1026: needs a real Windows keyboard. 989: its parts are built, except 1026.
- 894, 924, 925: package moves that touch almost each file. The owner left them out of both runs.
