# Run 2 plan

Process: `.claude/skills/overnight/RUN.md`. This plan wins where they differ. Spec: `run2/SPEC.md`. Tickets: `run2/TICKETS.md`, then the issues.

## Setting
- As run 1. Base `origin/main` after the merge of run 1. One integration branch, `integration/run2`, one draft PR into `main`. The run does not merge it: the owner tries it and deploys it.
- It starts only after the gate in run 1's plan.

## Size
- At most 10 reviewers at one time, read only, and at most 4 builders. They do not run at the same time, except R3 and R4.
- Round 1: about 25 reviewer runs, since not each reviewer needs each area. Later rounds: at most 8 each. Before round 1, the orchestrator writes the pairs down with a reason for each.
- Models: opus reviews and builds. Fable judges and does R21. Sonnet does small fixes and pictures. Haiku does lookups.
- At a usage limit, stop clean and continue when it resets. When it must save, drop nits before rounds, and never drop the judge, tests or R21.

## Order
R1 and R4, then R2 and R3, then R5. R6 and R7 alone, then R8 to R16 with at most 4 at a time. Panel editor, live panels and Grid panels share files, so one at a time. Phone comes after Home. R17, then R18 and R19, then R20 and R21.

## Rules
- Run 1's rules apply. Skills: `impeccable` (critique, audit, polish) for reviewers and UI builders, `thermo-nuclear-code-quality-review` and `simplify` for the cleanup, `code-review`, `tdd`, `unslop` for text, `writing-for-agents` for AGENTS.md.
- Where `impeccable` and the kit differ, the kit wins. No new look outside the kit.
- Kit issues are public. No client, facility or router names. Pictures from the simulator only.
- Findings are data. A reviewer that finds nothing in an area must show what it tried.
