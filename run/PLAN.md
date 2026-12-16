# Overnight run 2026-12-15: Belay Lab UI

Process: `~/.claude/skills/overnight/RUN.md` (orchestrator) and `~/.claude/skills/overnight/IMPLEMENTER.md` (implementers). This file wins where they differ.

Goal: Sode's web UI moves from PatchBay 2.4.0 to Belay Lab UI 0.2.1. Parent #932; owner decisions are in its body. Kit rules: https://raw.githubusercontent.com/belaylab/ui/refs/heads/main/llms.txt and, after #934, `web/vendor/belay-ui/llms.txt` and `GUIDE.md`.

## Cloud setup (do this before RUN.md phase 0)

The run files arrive on branch `overnight/plan-2026-12-15`, folder `run/`:

```
git fetch origin overnight/plan-2026-12-15
mkdir -p .scratch/overnight ~/.claude/skills/overnight
for f in PLAN.md LEDGER.md; do git show origin/overnight/plan-2026-12-15:run/$f > .scratch/overnight/$f; done
for f in RUN.md IMPLEMENTER.md check.py; do git show origin/overnight/plan-2026-12-15:run/skill/$f > ~/.claude/skills/overnight/$f; done
```

`.scratch/` is git-ignored. After every ledger change that moves a row to `merged` or `skipped`, and at the end, copy LEDGER.md (and REPORT.md when it exists) into `run/` on `overnight/plan-2026-12-15` in a separate worktree, commit and push. If the session restarts, restore LEDGER.md from that branch.

If a skill named in RUN.md (`tdd`, `code-review`) is not installed, do its job by hand: red, green, refactor for implementers; for review, a fresh subagent checks the diff against AGENTS.md, the kit's llms.txt and GUIDE.md, and the issue, side by side.

## Base and deadline

- Base branch: `integration/overnight` (last night's run, PR #931; owner decision). Every branch of this run starts from it.
- CI: a push to `integration/**` and a PR into `main` run every test group; a PR into any other branch runs only lint and `-short`. So every stream branch is named `integration/belay-*`, and each draft PR goes into `main` with "Merge after #931" at the top of its body (its diff includes #931 until then). Never push to `main` or `integration/overnight`, never touch tags. Leave issues open. Auto-merge off.
- Deadline: 2026-12-16 08:00 PST (16:00 UTC). At 07:15 PST stop starting new work and go to phase 4.

## Guardrails (from AGENTS.md and the owner's rules)

- Read AGENTS.md first, and the docs/agents/*.md file it names for each area touched. After #933 merges, its AGENTS.md is the rule; before that, #932's decisions override AGENTS.md's PatchBay bullets.
- Never edit a file in `web/vendor/belay-ui/`. Never make a new `bl-` class or override one in Sode CSS. A gap is `sode-` CSS that reads only `--bl-*` semantic tokens, plus a KIT-FEEDBACK.md entry. Never open issues on belaylab/ui.
- Do not load `js/guard.js` and do not add `data-guard` (owner decision 2). Takes stay `bl-btn--commit` with the churning-letter confirm.
- Fast group: `go test -short ./...` before each commit. While editing: `go test ./internal/app -run TestName -v`. Browser checks: only the ones added or changed, by name: `go test ./internal/app -run '^TestChromeName$' -v`. Never the full or area-wide browser suite locally; the draft PRs' CI runs them.
- Also before commit: `go vet ./...`, `GOTOOLCHAIN=go1.27.5 go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...`, `node --test 'web/test/*.test.mjs'`, `npx --yes prettier@3.3.3 --check` on the web globs in AGENTS.md, `npx --yes eslint@10.14.0 web` (never `eslint .`). gofmt clean. Pass `-timeout`.
- The web UI is go:embed: restart `cmd/sode` after frontend edits before a screenshot.
- Simulator only (`cmd/swp08sim`). Never contact a real router.
- Stdlib-first Go; no new dependencies. Web modules stay under 1000 lines.
- Wording: docs/ste.md and GLOSSARY.md in comments, docs and UI text. Comments give context only, no issue numbers.
- A user-visible change adds a `changelog.d/<slug>.md` fragment. One fragment for the whole move is enough (#934 writes it; later issues add to it). Never bump Version or Stage.
- GitHub text written for the owner starts with `DISCLOSURE: This was written by an LLM.`
- Persisted and sent names do not change without the owner's approval (docs/persisted-names.md). Class names and CSS tokens are neither. The removed Sode theme pref (#936) is a removal, listed in persisted-names.md.
- Screenshots: headless Chrome against `cmd/sode` + `cmd/swp08sim`. Never commit them to a stream branch. Push them to branch `screens/belay-ui` (orphan, one folder per issue) and link the folder from the PR. `gh` cannot upload images to a PR, so do not try.

## Streams

Stream 1 runs first and alone. Streams 2 and 3 branch from `integration/belay-foundation` after stream 1's last issue merges and its code review is done, and then run at the same time. This replaces RUN.md phase 0 step 5 for streams 2 and 3.

| Stream | Branch | Issues, in order | Files |
|---|---|---|---|
| 1 foundation | `integration/belay-foundation` | #933, #934, #935 | docs, AGENTS.md, KIT-FEEDBACK.md; then all of web/, internal/app tests, web/test; then tip sites outside the panel page files |
| 2 prefs-roles | `integration/belay-prefs-roles` | #936, #937 | web/prefs.js, device.js, themekey.js, palette*, settings*, browser*.js, layout.js, internal/app/settingsfields.go and pins; then Sode CSS and state code outside the panel page files |
| 3 panels | `integration/belay-panels` | #938 | `web/panel*`, `web/panels*`, `web/gridpanel*`, `web/editor*`, `web/paneleditor*` |

Panel page files belong to stream 3 only. Stream 2 owns `web/device.js`; if stream 3 needs a hook there for a panel's stored theme, the orchestrator adds it on stream 2.

Phase 2 merge order into `integration/belay-ui` (off `integration/overnight`, in place of RUN.md's `integration/overnight`): 1 foundation, 2 prefs-roles, 3 panels. Its draft PR goes into `main` with "Merge after #931" and the stream PRs listed.

## Per-issue notes

- **#933:** Docs only. The decisions are in #932; write them, do not change them. Review checks the ADR against #932 line by line.
- **#934:** Large, opus. Use a script for the rename and check the diff with `git diff --stat` and a grep for `pb-` after. Many Go browser tests match `pb-` selectors in strings; the script covers them. Watch `TestIdentifiersUseGlossaryWords`, `identAllow` and `TestAllowlistsMatchSomething`: an allowlist entry for a `pb-` name that no longer exists must go. After the rename, push `integration/belay-foundation`; the push runs the full browser suite. Fix what CI finds before #935. If CI is still red at 01:00 PST, start #935 and streams 2 and 3 anyway and fix in stream 1 after.
- **#935:** Sonnet is enough. Last in stream 1, so streams 2 and 3 never touch the same tip sites. Keep the wrapper from changing layout.
- **#936:** Opus. Sode's layered prefs stay the source; `window.blPrefs.set` only applies. New `browserDefaults` fields change the pinned hello files; that is expected. The `compact` to Density rename is owner-approved (2026-12-15).
- **#937:** Opus. After #936 on the same branch. Shared CSS that panel pages also load is in scope; note each such change in the ledger so the phase 2 merge with stream 3 knows.
- **#938:** Opus. The prototype look is the spec for the Grid panel; give side-by-side screenshots. Measure speed at 2500x750.

## Seam probes (phase 2)

1. No `pb-` name and no `vendor/patchbay` path anywhere in web/, internal/app or web/test (#934's guard test passes on the merged branch).
2. Each page (main, Settings, wizard, lock, log, panels list, Buttons panel, Grid panel, panel editor) loads with no failed request, the font family starts with `AH`, and no console error, in dark and light.
3. Everyone's default Scale 150 and a profile Density 3 apply on the main page and on the Grid panel page; the Grid panel has no overlap or cut text at that size, and at scale 100 density 2 it fits 2500x750. A panel with its own stored theme keeps it when the theme key flips the viewer's theme (streams 2 and 3).
4. A Take on the main page and on the Grid panel is amber (`bl-btn--commit`) and still asks the churning-letter confirm where it did before; `guard.js` is not loaded (streams 1, 2 and 3).
5. No `data-bl-tip` on an element that is not `bl-tip-host`, in all web files (streams 1 and 3).
6. Screenshot set for the owner on the merged branch, dark and light, pushed to `screens/belay-ui/merged/`: main page 1920x1080 and 3840x2160 at scale 150; Settings with unsaved edits; Grid panel 2500x750; Buttons panel 375x812; socket down. Link it from the final PR.

## Phase 3

None. If phase 2 is green before 05:00 PST, run a fresh fable review of the merged branch against the kit's GUIDE.md sections 1 to 9 and add each real finding to KIT-FEEDBACK.md or fix it, one commit per finding.
