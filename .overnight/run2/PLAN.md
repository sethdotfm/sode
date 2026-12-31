# Run 2 plan

Process: `.claude/skills/overnight/RUN.md` and `.overnight/SETUP.md`. This plan wins where they differ. Spec: `run2/SPEC.md`. Tickets: `run2/TICKETS.md`, then the issues.

## Setting
- Base: `origin/main` when run 1 is merged, else `integration/run1`.
- Three draft PRs, one on top of the other. The run merges none of them. The owner tries the last one and deploys it.

## Size
- At most 10 reviewers at one time, read only, and at most 4 builders. Reviewers and builders do not work at the same time, except R3 with R4.
- Budget: 120 agent runs. 30 in round 1, 7 for the planted fault, 5 judges, 16 builders for R1 to R11, 6 in each of at most three later rounds, 12 builders between rounds, 10 in the last look, 6 for code reviews and their fixes, 16 for the cleanup. The orchestrator merges. At 100, it writes what it cuts. Nits go first. The judge, tests and R17 never go.
- Round 1: before it starts, write each pair of reviewer and area with its reason. At most 40 pictures for each reviewer.
- Each live reviewer has its own Sode and simulator on its own ports, from one seed with invented names. The orchestrator starts and stops them. Reviewers use one small driver script: open, press by position, type, picture, tree. R2 makes it from the browser checks' own code.
- Models: opus reviews and builds. Fable judges, and does R17 and the code reviews. Sonnet does small fixes and pictures. Haiku does lookups.

## Skills
`impeccable` (critique, audit, polish) for the design director and UI builders, and the kit wins where they differ. `code-review`, `tdd`, `unslop` for text, `writing-for-agents` for AGENTS.md. `thermo-nuclear-code-quality-review` has no clear license, so it is not copied: its main rules are in Part E.

## Deferred
As run 1. sethdotfm/sode#606 and 889 need rows.
