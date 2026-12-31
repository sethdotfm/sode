# State

run: 1
phase: building
session: session_01EGyR6Mq3UnVmipbzDiQohn
last step: 2026-12-31T07:51:10Z Early reviews done, no must-fix; fixes on work/review-1; T26 is built
heartbeat: 2026-12-31T07:52:20Z

Approved: run 1 with its merge into main after the gate, then run 2 with no merge. Run 3 after the owner merged run 2.

## Tools (step 5)

- Go 1.27.5, Node 22, Prettier, ESLint and staticcheck: work.
- Chrome: works. All `TestChromeButtonsStayInPlace*` checks passed on `main`.
- `gh` write to sethdotfm/sode: works (REST only. `gh auth status` and `gh issue list` fail here since GraphQL is off, so `check.py` reads the issues through a REST stand-in outside the repo).
- `belaylab/ui`: read works (0.2.5 is there). No write, so run 1 does without it, as SETUP.md allows.
- Docker: no daemon here. Compose checks run in CI.
