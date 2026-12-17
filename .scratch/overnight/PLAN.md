# Overnight plan 2026-12-16 (cloud)

Process: `.scratch/overnight/skill/RUN.md` (a copy of the owner's overnight skill, since the cloud has no `~/.claude/skills`). Wherever RUN.md or IMPLEMENTER.md says `~/.claude/skills/overnight/`, use `.scratch/overnight/skill/`. Implementers get `.scratch/overnight/skill/IMPLEMENTER.md`.

## Cloud notes

- This run starts on branch `overnight/2026-12-16`, which holds only these run files on top of `integration/kit-look`. Never merge it into anything.
- `.scratch/` is git-ignored. After every ledger change, `git add -f .scratch/overnight && git commit && git push origin overnight/2026-12-16`, so the owner can read the ledger and REPORT.md from the branch.
- If `gh` is missing or not signed in, use the GitHub tools you have for issue reads and draft PRs. If neither works, say so in REPORT.md and stop after pushing branches.

## Base and goal

Base branch: `integration/kit-look` (now at 509290fd, which adds the owner-approved proposal `docs/research/kit-look-allowances.md`). Its draft PR #947 goes into `integration/belay-ui`; leave #947 and #943 alone.

Goal: the kit look keeps the Belay Lab UI kit but feels like the first demo (`integration/belay-ui`): tall boxes, large text, big Sode title, filled level colors, a rounded Grid. The proposal's Status block is the owner's decisions; per-issue notes below win over the issue text.

## Guardrails (from AGENTS.md and the owner's memory)

- Simulator only (`go run ./cmd/swp08sim`, :8910). Never connect to a real router or the Ultrix.
- Tests: `go test -short ./...` before every commit; `go vet ./...`; staticcheck `go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...`; `node --test 'web/test/*.test.mjs'`; Prettier 3.3.3 and ESLint 10.14.0 on touched web files (no hook in the cloud, so run them by hand: see AGENTS.md "Format and lint"). Browser checks only by name for the ones you add or change: `go test ./internal/app -run '^TestChromeName$' -v`. Do not run area-wide browser suites. PRs into integration/* run only lint and -short in CI, so name in REPORT.md every TestChrome check that a change may affect and was not run.
- Never edit `web/vendor/belay-ui/`. New looks only through the ALLOW entries #948 adds.
- Writing follows docs/ste.md and GLOSSARY.md; the wording tests enforce it.
- Commit and push as you go. PRs are drafts into `integration/kit-look`. Never touch `main`, tags, or close issues. Anything written on GitHub starts with `DISCLOSURE: This was written by an LLM.`

## Streams

| stream | branch | issues in order | files |
|---|---|---|---|
| 1 kit | `overnight/kit` off `integration/kit-look` | #948, then #949, then #950 | docs/adr/0014, AGENTS.md, KIT-FEEDBACK.md, web/test/kitlook.test.mjs; then web/index.html, web/base.css, web/desktop.css, web/history.css, header modules; then web/levelbox.js, web/gridpanellevels.js, web/gridpopup.js, level slot CSS |

One stream: #949 and #950 both read the ALLOW list from #948, and both touch base.css. Run them one after the other.

## Per-issue notes

- #948: the proposal's "How to record it" section is the checklist. Keep the ADR addendum short.
- #949: match `integration/belay-ui` visually (start the 8082 build in a second worktree on `:8082` with `SODE_LISTEN=:8082` and compare). Box height `calc(var(--bl-control-h) + var(--bl-space-9))` as proposed.
- #950: Option 2 (Level colors setting) for every level color. Check contrast on all 17 default colors.
- Screenshots: if headless Chrome or Playwright is available, push before and after shots (dark and light, 1920x1080, Scale 130, phone 390 px) to `screens/kit-allowances` with a README table. If not, say so in REPORT.md.

## Seam probes

With one stream, phase 2 is: merge `overnight/kit` into `integration/overnight` off the base, run the full checks above, then check:
1. Main page at Density 1 and 3: the Take button and the three boxes stay one row high and aligned; Levels picks wrap without overlap.
2. The same level has the same color on the main page pick, a History slot, the Grid pie and a Grid panel pick, after changing that level's color in Settings.
3. Phone layout at 390 px, Scale 150: nothing cut off (WCAG 1.4.10).
4. `node --test 'web/test/*.test.mjs'` passes, including kitlook and kitseams, and no ALLOW entry matches nothing.
Open the final draft PR into `integration/kit-look`, not `main`.

## Phase 3

None.

## Deadline

Stop new work at 2026-12-17 07:00 America/Los_Angeles, then write REPORT.md.

## Report extras

List for the owner the 26 built issues that wait on PR #943 and the doubts in the ledger notes (#893, #899, #903, #904, #905, #935, #606, #846), so they can be closed or answered.
