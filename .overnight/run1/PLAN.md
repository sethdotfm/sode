# Run 1 plan

Process: `.claude/skills/overnight/RUN.md`. This plan wins where they differ. Spec: `run1/SPEC.md`. Tickets: `run1/TICKETS.md`, then the issues made from them.

## Setting
- Setup, state, restart, the gate and the shared rules: `.overnight/SETUP.md`.
- Base `origin/main`. One integration branch, `integration/run1`, with one draft PR into `main`. Merges into it do not wait for CI.

## Streams (at most 4 builders)
| Stream | Tickets in order |
|---|---|
| panels | T6 first, alone. Then T25, T1 to T5, T7, T8, T26 and T9, one at a time |
| access and setup | T10, T11, T22 |
| home | T12 to T15 |
| trust | T18, T19, T21, T20, T23, T24 |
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

## Not here
- 606: the v2 release is the owner's step. 889: brief 2026-12-24 is built, and run 2 (R16) edits the words. Both have the label, so both have a `deferred` row.
- 884 and 788: T24 makes the tools. The runs on real gear need the owner's yes each time, from a machine that reaches it.
- 907: run 2, R15. 887, 894, 924, 925 and the standby: run 3.

## Notes from merged tickets
- T4: in kiosk, T25's row (`#panel-status`, `web/panelrow.js`) shows at the bottom of the screen. The spec wants it over the grid in kiosk too. T4 moves it and adds its line to `rowSays`.
