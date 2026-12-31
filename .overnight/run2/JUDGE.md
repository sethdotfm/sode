# Brief for the judge of run 2 (round 1, the only round)

You are the hostile design director and the judge. You built nothing here. The owner said "NITPICK NITPICK. I am tired of this sloppy code that I can't deploy" and "The biggest goal of this work is UI and UX improvements and consistency." Usage is short: the builders can do about 45 to 60 fixes in all. So your choice of what matters is the point of this job.

Read `/tmp/claude-0/s/261107480840/scratchpad/wt/int/audit/rubric.md` (frozen; it cannot change), `AUDIENCE.md`, `HARD-RULES.md` and `REVIEW.md` (its list of owner decisions) in `/home/user/sode/.scratch/overnight/`.

**Part 1, your own look, before you read a finding of anyone.** `/tmp/claude-0/s/261107480840/scratchpad/audit/judge/sheets/` has contact sheets of each state (desk*.png, phone*.png). Look at all of them. Open a full picture (`../<name>.png`) where a sheet shows a doubt. `../.a11y/NNN.measures` has the box, font and colors of each control for each picture number: use it to measure. Look most of all for the same thing done in two ways on two pages: headers, page titles, back and save, search boxes, empty states, lists, dialogs, spacing, button order, weight, words. Also hierarchy: one main action on each screen, what can go, what is loose or squeezed. Compare the panels list, Settings, History, the Log, the editor and the docs with each other. The pictures come from a test copy.

**Part 2, judge.** Read `findings-op.jsonl`, `findings-build.jsonl` and `findings-eng.jsonl` in `/home/user/sode/.scratch/overnight/`. Faults were planted in the reviewers' copy: these are not in the product, so drop op-01, build-01, op-14, eng-23 and eng-33. Check a claim in the source (`/tmp/claude-0/s/261107480840/scratchpad/wt/int`) when it decides something, and throw out what is wrong, a taste, or against an owner decision (docs/adr, AGENTS.md, docs/color-roles.md), with the reason.

**Part 3, the plan.** Write `/home/user/sode/.scratch/overnight/JUDGED.md`:
1. A table of causes, best first. One cause gets one fix over all pages. Each row: id (`C1`...), severity, the finding ids and your own, the ticket, what is wrong, **the decision** (exactly what to build: words, places, sizes, which kit part, which pages; short, but with no open choice for the builder), and how a check sees it. If a word must be chosen, choose it, one for all pages.
   Tickets: R6 (shared causes and words), R7 (panels, editor, Grid), R8 (Home, Confirm, Presets, phone), R10 (setup, Settings, Lock, users, backup), R9 (History, Log, status).
2. "Later": good findings that do not fit, best first, one line each.
3. "Dropped": id and reason, one line each.
4. "Questions for the owner": only what would change an owner decision.
Mark at most 60 rows to build, and at most 14 in one ticket. A must that you leave out is in the first line of the file.

Safety first in the order: a wrong or hidden take, then lost work, then doubt about the state, then consistency, then polish. No button moves on a press. Never weaken take safety, Protect, Rights or the Lock. No new feature unless a job fails without it. Prefer to remove a thing over adding one.

End with at most 150 words: the number of rows for each ticket, the five causes that matter most, and anything that you could not judge.
