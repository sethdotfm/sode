# Overnight run 2026-12-14

Process: `~/.claude/skills/overnight/RUN.md` (orchestrator) and `~/.claude/skills/overnight/IMPLEMENTER.md` (implementers). This file wins where they differ.

## Cloud setup (do this before RUN.md phase 0)

This run happens in a cloud session. The run files arrive on branch `overnight/plan-2026-12-14`, folder `run/`:

```
git fetch origin overnight/plan-2026-12-14
mkdir -p .scratch/overnight ~/.claude/skills/overnight
for f in PLAN.md LEDGER.md; do git show origin/overnight/plan-2026-12-14:run/$f > .scratch/overnight/$f; done
for f in RUN.md IMPLEMENTER.md check.py; do git show origin/overnight/plan-2026-12-14:run/skill/$f > ~/.claude/skills/overnight/$f; done
```

`.scratch/` is git-ignored. The container can be lost, so after every ledger change that moves a row to `merged` or `skipped`, and at the end, copy LEDGER.md (and REPORT.md when it exists) into `run/` on `overnight/plan-2026-12-14` in a separate worktree, commit, and push. That branch is the owner's record in the morning. If the session restarts, restore LEDGER.md from that branch, not from the first copy.

If a skill named in RUN.md (`tdd`, `code-review`) is not installed here, do its job by hand: red, green, refactor for implementers; for review, a fresh subagent checks the diff against AGENTS.md and against the issue spec, side by side.

## Base and deadline

- Base branch: `main`. Never push to `main` or touch tags. Draft PRs into `main` only. Leave issues open. Auto-merge off.
- Deadline: 2026-12-15 08:00 PST (16:00 UTC). At 07:15 PST stop starting new work and go to phase 4.

## Guardrails (from AGENTS.md and the owner's rules)

- Read AGENTS.md first, and the docs/agents/*.md file it names for each area touched.
- Fast group: `go test -short ./...` before each commit. While editing: `go test ./internal/app -run TestName -v`. Browser checks: only the ones added or changed, by name: `go test ./internal/app -run '^TestChromeName$' -v`. Never the full or area-wide browser suite locally; the draft PRs' CI runs them.
- Also before commit: `go vet ./...`, `GOTOOLCHAIN=go1.27.5 go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...`, `node --test 'web/test/*.test.mjs'`, `npx --yes prettier@3.3.3 --check` on the web globs in AGENTS.md, `npx --yes eslint@10.14.0 web` (never `eslint .`). gofmt clean. Pass `-timeout`.
- Full check after each stream merge (orchestrator): the fast group, vet, staticcheck, Node tests, lint. Then the browser checks that the merged issues added or changed, by name.
- Simulator only (`cmd/swp08sim`). Never contact a real router.
- Stdlib-first Go; no new dependencies. Web modules stay under 1000 lines.
- Wording: docs/ste.md and GLOSSARY.md in comments, docs and UI text. Comments give context only, no issue numbers.
- A user-visible change adds a `changelog.d/<slug>.md` fragment. Never bump Version or Stage.
- GitHub text written for the owner starts with `DISCLOSURE: This was written by an LLM.`
- Persisted and sent names do not change without the owner's approval (docs/persisted-names.md).
- Proof branches `proof/890-config`, `proof/891-takes`, `proof/892-routers`, `proof/893-commit`, `proof/894-packages` hold evidence and proof tests. Read or cherry-pick tests from them. Never merge them whole.

## Streams

| Stream | Branch | Issues, in order | Main files |
|---|---|---|---|
| 1 config | `overnight/config` | #890, #898, #893 | http.go (`inMsg`), policy.go, settings.go, ownpin.go, token code |
| 2 takes | `overnight/takes` | #895, #896, #897 | take*.go, tie Retry, api take paths |
| 3 routers | `overnight/routers` | #900, #899, #901, #904, #902, #903, #905 | web/core.js, web/filter.js, web/filterstore.js, brokencheck.go, swap.go, routeradd.go, exportfile.go, `unitOrFirst` |
| 4 filestore | `overnight/filestore` | #922 | new internal/filestore, panel, inbox, template and icon stores |
| 5 misc | `overnight/misc` | #846, #915 | web/editorside.js; the six scan tests, .github/workflows/ci.yml, AGENTS.md |

Phase 2 merge order into `integration/overnight`: 5 misc, 4 filestore, 2 takes, 1 config, 3 routers.

## Per-issue notes

- **#890:** Spec in the body. Port the 10 tests of the `config` message to the one Save before deleting it. `proof/890-config` has the proof test.
- **#898:** Write the failing test for both windows first (token promote and prune before the config swap). If neither window can be shown failing, write that in the ledger and do the move only if the spec still asks for it.
- **#893:** Spec in the body. The six allowed behavior changes are listed there; stop and skip on any other.
- **#895, #896, #897:** Spec in #891's body. #896 then #897 in order.
- **#900, #899, #904, #902, #903, #905:** Spec in #892's body and each child.
- **#901:** Owner decision, revised (second comment, 2026-12-14): a blank router means **no router**, the ticket's recommended decision. It replaces the first comment. Number terms need a router when Sode has two or more routers; Settings gets a router select beside Hidden destinations. #899 and #905 follow this meaning; #905 never maps a blank router to the default router.
- **#922:** Owner decision on #894 (comment 2026-12-14): go ahead. Spec in #894 and #922.
- **#846:** Only C2-33's Cell to Artwork tab rename is open (docs/research/design-review/findings-C2.md). Rename the Grid editor's tab; check whether the Buttons editor's Cell tab is the same control before changing it there. Grep TestChrome* and web/test for the string first. The ticket's branch rules (`integration/design-review`, `alpha-notes-2`) are out of date: work on the stream branch.
- **#915:** Owner decision, revised (second comment, 2026-12-14): make the six scans faster and keep them in `-short` (one shared file walk, target under 5 s together). Only a scan still over a second afterwards gets `slowTest(t)` and runs in CI's `lint` job. It replaces the first comment.
- **#921 (phase 3):** Move-only. Redo the line ranges against the merged tree; the ticket's ranges are from ae34d826.
- **#923 (phase 3):** After #921. History gets its own actor record type (spec in #894 and #923).

## Seam probes (phase 2)

1. A take during a Settings save still gets its result, and pages still get the hello (streams 1 and 2).
2. After #890 deletes the `config` message, a WebSocket message with a blank router UID goes through #905's resolver and is never read as the default router (streams 1 and 3).
3. The six scans sped up by #915 pass in `-short` on `integration/overnight`, with all streams' new docs and UI text in (stream 5 against all).
4. Panel save and load still work after #922, with any panel fields the routers stream added (streams 3 and 4).

## Phase 3

#921, then #923, one at a time on green `integration/overnight`, each with phase 2's full checks after merging. Stop at the deadline.
