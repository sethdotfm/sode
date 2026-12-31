# Run 1 plan

Process: `.claude/skills/overnight/RUN.md`. This plan wins where they differ. Spec: `run1/SPEC.md`. Tickets: `run1/TICKETS.md`, then the issues made from them.

## Setting
- Setup, state, restart, the gate and the shared rules: `.overnight/SETUP.md`.
- Base `origin/main`. One integration branch, `integration/run1`, with one draft PR into `main`. Merges into it do not wait for CI.

## Streams (at most 4 builders)
| Stream | Tickets in order |
|---|---|
| panels | T6 first, alone. Then T1 to T5 and T7 to T9, one at a time |
| access and setup | T10, T11 |
| home | T12 to T15 |
| trust | T18, T19, T20 |
| last | T16, T17, `code-review`, CI, gate |

RUN.md's phases 1 and 2 are one here: there are no stream branches and no `integration/overnight`. Each builder merges `integration/run1` into its branch before it reports.

## Rules
- AGENTS.md applies in full. Fix a cause and not its symptom. No new flag, wrapper or special case where a deletion or a clearer rule does the work.
- Builders use `tdd`. UI builders read `impeccable` (Operate mode) before they draw. Where it and the kit differ, the kit wins. Comments: a reason in one line, or none.
- Models: opus builds, sonnet for T11, T12, T15 and T16, fable reviews and judges T17. The builder of a ticket never reviews it.

## Done
1. Each ticket is merged or skipped with a reason, `code-review` has no open must-fix, and CI is green with no flaky warning.
2. REPORT.md: before and after pictures of the popup and the picker, choices made, and what is left.
3. The gate in SETUP.md.

## Deferred, with reasons
- 606: the release is the owner's step. 889: brief 2026-12-24 is built, and the owner edits the words. Both have the label, so both have a `deferred` row. 1026: needs a real Windows keyboard. 989: its parts are built, except 1026.
- 884, 788: need the real router. 887: comes after v2. 907: its findings go to run 2, R15.
- A frozen idle router shows as connected for about 14 s: the probe time needs a test on the real router, with 884. Failover and a scheduled backup: new features, for the owner.
- 894, 924, 925: package moves that touch almost each file. The owner left them out of both runs.
