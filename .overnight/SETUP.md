# Setup, state and restart for both runs

The plan branch is `overnight/next-list`. It holds `.overnight/` and is never merged.

## Start of each session
1. `git fetch origin`, then read `.overnight/STATE.md` on the plan branch. It has the run, the phase, the session and the time of the last step.
2. If a different session wrote STATE.md less than 30 minutes ago (`git log -1 --format=%cI origin/overnight/next-list -- .overnight/STATE.md`, not the time in the text), stop: that session works. If run 2 is done and its PRs are not merged by the owner, stop. When they are merged, run 3 starts. If run 3 is done, stop.
3. Else take over: write your session and the time in STATE.md, and push. If the push is refused, a different session was first: stop.
4. Copy `run<N>/PLAN.md`, `SPEC.md`, `TICKETS.md`, `LEDGER.md`, plus `LIST.md`, `CUSTOMER.md`, `AUDIENCE.md`, `HARD-RULES.md`, the pictures and `jobs/` when it is there, to `.scratch/overnight/` with its absolute path. Subagents get these absolute paths.
5. Install the tools, then prove them before any ticket: Go, Node, Chrome for the browser checks (one `TestChrome*` passes), `gh auth status`, and one read of `belaylab/ui`. Write what is missing in STATE.md. With no Chrome, or no `gh` write to sethdotfm/sode, stop. With no write to `belaylab/ui`, go on.
6. Skills: copy those on `origin/overnight/plan-2026-12-24b`. Get `impeccable` from `pbakaus/impeccable` (Apache-2.0) and missing ones from `mattpocock/skills` (MIT), outside the repo. Do not commit a skill. If one cannot be installed, the rules in the spec are enough: go on.
7. Check out the base or the integration branch. Continue from the ledger.

8. Your goal: `python3 -I .claude/skills/overnight/check.py --stop` exits 0 for this run, and the steps after it in this file are done. Do not end your turn before that, unless a usage limit stops you. After the gate of run 1, go on with run 2 in the same session.
9. Before any ticket, replace each `T<n>`, `R<n>` or `P<n>` in LEDGER.md with its issue number as `#<n>`. `check.py` does not see rows that start with T, R or P, so with one left it can pass with nothing built.

## One session at a time
- At take-over, start a background loop that pushes the time in STATE.md every 10 minutes for 2 hours. Start it again at each ledger change. The loop stops when STATE.md names a different session. Keep your session id in `.scratch/overnight/SESSION`.
- At take-over, a `running` row is reset only when its branch got no push for 30 minutes.
- Before each merge, each push to an integration branch, each new issue and each new subagent, fetch STATE.md. If it names a different session, stop at once and push nothing more.

## State
- After each ledger change, push LEDGER.md, STATE.md, findings and REPORT.md to the plan branch. A step that is not pushed did not happen.
- Work branches are pushed after each commit.
- A `running` row whose session is gone is `todo` again. Its pushed branch is the start.

## Restart
- A scheduled cloud task starts a session every two hours in the cloud environment **Sode** (the default one is for a different project), with one line: "Follow `.overnight/SETUP.md` on the branch `overnight/next-list` of sethdotfm/sode until its goal is reached." Step 2 makes extra starts harmless. So a usage limit or a lost session costs at most about two hours after the limit resets.
- A usage limit pauses a session, and the docs do not say that a cloud session goes on by itself after it. So this task is the safety net. If the first session goes on by itself, step 2 stops the new one.
- The task is turned off when run 3 is done.

## From run 1 to run 2
1. T17 passed, CI is green, and `code-review` has no open must-fix.
2. A new agent that built nothing does the Builder and Producer jobs on the final commit. This is the gate.
3. The run marks the PR ready and merges it with a merge commit, on the owner's approval. The PR body closes the run 1 issues.
4. The run adds `ready-for-agent` to the run 2 issues and sets STATE.md to run 2.
5. Remove `ready-for-agent` from each run 1 issue that is still open, and list them in the report.
6. Move `.scratch/overnight/` to `.scratch/overnight-run1/`. Then do steps 4 and 9 of the start for run 2.
7. If the gate fails after three rounds, nothing is merged. The PR stays a draft, the report says why, and run 2 starts from `integration/run1`, with its PR 1 into that branch.

## Pictures
Pictures go to the orphan branch `overnight/gallery`, with an index page for each run. Kit issues and reports link to it. Simulator pictures only.

## Rules for both runs
- Simulator only. Never a real router, `~/.sode-main`, a production server or the `mcp__sode__` tools.
- The repo is public. Invented names in code, pictures, findings and issues. No facility, client, person or device names, no PINs and no keys.
- Nobody answers questions. Take the choice nearest to the spec and past owner decisions, and list it in the report. When it could be unsafe or lose a feature, keep what is there and list it.
- GitHub text starts with the disclosure badge. No `@claude` in an issue or a comment, since it starts a workflow.
- No release, tag, version bump, repo setting or package move.
