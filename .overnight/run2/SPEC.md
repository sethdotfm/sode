# Run 2 spec: a hostile review of each page, then the fixes, then the cleanup

Owner request, 2026-12-30: "NITPICK NITPICK. I am tired of this sloppy code that I can't deploy." Base: `main` after run 1. Kit: Belay Lab UI 0.2.5.

## Goal

The owner can deploy the result without finding a sloppy screen. Run 2 looks at each page and state in pictures and in use, fixes what it finds, uses the kit in full, and leaves less code than it found.

## Owner decisions
1. Reviewers can change layout, words, sizes and steps on any page.
2. A bad feature can go. The removal needs a written reason, what replaces it, what stored data does, and a line in the changelog and the report. A take safeguard, a security control and an accessibility aid can never go. When in doubt, keep it and ask.
3. Buttons never move. Take safety, Protect and Rights stay as strong as they are.
4. Kit first. A part that the kit has is used. A part that it lacks is an issue on `belaylab/ui`. A cheat is fixed. Looks that the owner approved by name stay: the Lock before the refresh, the large composer, `sode-chip` and `sode-level`, Role colors, Cell colors, the rounded level block, Sode's own tip and the churning letter.
5. The cleanup covers the whole repo and changes no behavior. It comes after the design work.
6. A large token bill is fine. A massive one is not. Usage limits set the pace.

## Part A. Ground work
- Kit 0.2.5 in, from its release files. Sode's `bigscroll.js` goes, and the kit's takes its place, if the kit's does each job on Sode's list of scrollers. If it lacks one, that is an issue, and Sode's file stays for that job only.
- Scale Auto is the default for a person who chose none. Sode's layered prefs still decide. Panel pages follow it when they fit.
- The capture check `TestChromeAuditCapture` covers each page and state, also Multiview, the editor's popups, each dialog, menu, toast and error, the setup wizard and the docs. Sizes: 1440 x 900, 3840 x 2160, 1180 x 820 touch, 390 x 844 touch. Themes: dark and light. Also Scale 130 and Density 1 and 3 on one picture of each page. Each picture has a name, a state and a way to reach it. A list of UI modules and dialogs that no picture shows must be empty or explained.

## Part B. The kit audit
- One row for each of the 52 `ALLOW` entries, the 71 KIT-FEEDBACK.md entries, each `sode-` class with a look, and each hand-made control. Verdict: **use the kit**, **gap**, **cheat** or **approved by the owner** with the ADR line.
- Check each gap on 0.2.5 first. Merge the ones that say the same thing. Search the kit's open and closed issues. Then open one issue for each real gap, with a picture, the need, the workaround and the disclosure badge. Record the link. Aim for issues that a maintainer can act on: at most about 25.
- AGENTS.md and KIT-FEEDBACK.md get the new rule: agents check, merge and open the issues.

## Part C. The review
Each reviewer gets pictures, a running Sode on simulators and one area. They do not get the code or the reasons. They look for what is wrong and never for praise.

| Reviewer | Looks for |
|---|---|
| Design director | hierarchy, alignment to the pixel, spacing, density, type, one main action on each screen |
| Kit enforcer | each part that is not the kit's, or is the kit's used in a wrong way |
| Show operator | a live show at 2 am: speed, wrong presses, what a mistake costs, keyboard only |
| Grandma Sally | has never seen a router: each word, icon and state that she does not understand |
| Accessibility | screen reader, focus, contrast, target size, zoom, reduced motion |
| Words | labels, errors, empty states, one word for one thing, length |
| Breaker | long names, no names, 2690 sources, no router, slow link, offline, no rights, narrow window |

- Rounds 1 and 2 go over all areas: Home and Confirm; History, Log and status; Settings and setup; Lock, users and sharing; panels list and live panels; panel editor; Grid panels; docs; phone.
- Sally and the Show operator work with jobs and not with pictures. Each area has at least two jobs for each of them, written before round 1.
- A finding has a picture with the place marked, what is wrong in one sentence, who it hurts, a rule or a measured value, a severity and a proposed fix. "Feels off" is not a finding. "The label is 3 px lower than the field beside it" is one.
- Severity: **must** (wrong, confusing, unreachable, unsafe, a cheat, or breaks a rule), **should** (a professional would not ship it), **nit** (small, and still fixed when the area is open).
- Fable judges: it opens each picture, removes doubles and wrong claims with a reason, and groups the rest by cause. One cause gets one fix over all pages. It also asks for each page: what can go?

## Part D. The fixes
- One ticket for each area, made from the judged findings. Shared causes are fixed first in one ticket.
- A page that needs a new structure gets two or three quick prototypes, a choice with its reason, and pictures before and after in the report.
- The builder looks at the pictures of the area before and after, and fixes what the change broke.

## Part E. The cleanup
- After the last design merge. By area, with `thermo-nuclear-code-quality-review`, then one builder.
- Out: dead code and exports that only tests use, wrappers that only pass on, patches on patches, options with one value, copies of one rule, CSS that matches nothing, checks that test the mechanism and not the behavior, and comments that say what the code says, tell history or repeat a doc.
- Go and web alike. The names that AGENTS.md lists as persisted or sent stay.
- Behavior stays: the full CI passes with no weaker check, and the pictures before and after are the same. A deleted test names the test that still covers the behavior.
- The report gives lines before and after for Go, JS, CSS, tests and docs. The number is a result and not a target. Do not pack code to make it smaller.
- AGENTS.md and `docs/agents/` lose what is no longer true.

## Done
- Two rounds in a row, by new reviewers, find no **must**. Rounds after the second look at changed areas and one random area. The limit is five rounds. What is open then goes in the report as "not ready", first line.
- Each open **should** and **nit** is fixed or has a reason.
- CI is green with no flaky warning.
- One page for the owner first: is it ready to deploy, what changed most, what was removed and why, what to try by hand. Then a gallery with before and after for each page.

## Out of scope
A real router, the production server, a release or tag, new features that no finding needs, and sethdotfm/sode#894, 924 and 925.
