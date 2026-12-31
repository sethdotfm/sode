# Run 2 spec: a hostile review of each page, then the fixes, then the cleanup

Owner request, 2026-12-30: "NITPICK NITPICK. I am tired of this sloppy code that I can't deploy." Base: `main` after run 1. Kit: Belay Lab UI 0.2.5.

## Goal

The owner can deploy the result without finding a sloppy screen. Run 2 looks at each page and state in pictures and in use, fixes what it finds, uses the kit in full, and leaves less code than it found.

## Owner decisions
1. Reviewers can change layout, words, sizes and steps on any page.
2. A bad feature can go. The removal needs a written reason, what replaces it, what stored data does, and a line in the changelog and the report. A take safeguard, a security control and an accessibility aid can never go. When in doubt, keep it and list it in the report.
3. Buttons never move. Take safety, Protect and Rights stay as strong as they are.
4. Kit first. A part that the kit has is used. A part that it lacks is an issue on `belaylab/ui`. A cheat is fixed. Looks that the owner approved by name stay: the Lock before the refresh, the large composer, `sode-chip` and `sode-level`, Role colors, Cell colors, the rounded level block, Sode's own tip, the churning letter, and the producer buttons of run 1.
5. The cleanup covers the whole repo and changes no behavior. It comes after the design work.
6. A large token bill is fine. A massive one is not. Usage limits set the pace.

## Part A. Ground work
- Kit 0.2.5 is in since run 1. Take a later release if there is one. An inventory from its `llms.txt`: one row for each class, script and attribute, with "used", "should be used, where" or "no use here, why". This is how a part that Sode ignores is found.
- Sode's `bigscroll.js` goes and the kit's takes its place, if the kit's does each job in Sode's list of scrollers. If it lacks one, that is an issue, and Sode's file stays for that job only.
- The kit's rules for control panels (`panels/SPEC.md`, GUIDE.md rule 10) apply to each panel page. Run 1 did the Multiview Pages. Go through each rule for the other cells: follow it, or write why not. Take modes, Protect and the panel theme stay as they are, and a rule against one of them goes to the owner as a question in the report.
- Scale Auto is the default for a person who chose none. Sode's layered prefs still decide.
- `TestChromeAuditCapture` covers each page, dialog, menu, toast, error and empty state, also Multiview, the editor's popups, the setup wizard and the docs. A list of dialogs and UI modules that no picture shows is empty or explained.
- **Pictures:** each state at 1440 x 900 in dark. One main state of each page also in light, at 390 x 844 touch and at 1180 x 820 touch. Ten pages also at 3840 x 2160, Scale 130, and Density 1 and 3. About 350 in all. Beside each picture: a JSON file with the box, font size and colors of each visible control, and the accessibility tree that the check already writes. So "3 px lower" is measured and not guessed.

## Part B. The kit audit
- One row for each `ALLOW` entry in `kitlook.test.mjs`, each KIT-FEEDBACK.md entry, each `sode-` class with a look, and each hand-made control. Verdict: **use the kit**, **gap**, **cheat** or **approved by the owner** with the ADR line.
- Check each gap on 0.2.5 first. Merge the ones that say the same thing. Search the kit's open and closed issues. Then open one issue for each real gap, with a link to a picture, the need, the workaround and the disclosure badge. Record the link. At most 25 issues, the most useful first. If `gh` cannot write there, put the drafts in the report.
- R1 changes the rule in AGENTS.md and KIT-FEEDBACK.md: agents check, merge and open the issues.

## Part C. The review
The reviewers look for what is wrong and never for praise. They did not build what they review.

| Reviewer | Gets | Looks for |
|---|---|---|
| Design director | pictures, JSON | hierarchy, alignment, spacing, density, type, one main action on each screen, what can go |
| Kit enforcer | the DOM, the inventory, CSS | each part that is not the kit's, or is the kit's used in a wrong way |
| Show operator | a running Sode, jobs | a live show at 2 am: speed, wrong presses, what a mistake costs, keyboard only |
| Grandma Sally | a running Sode, jobs | each word, icon and state that a person who never saw a router does not understand. She also owns labels, errors and empty states |
| Customer | a running Sode, the README and docs, `CUSTOMER.md` | reasons not to buy: setup from nothing, trust, recovery. Must cover Presets, Panels, phone takes, backup and restore, Secured access, two named users at once |
| Accessibility | a running Sode, the trees | screen reader, focus, contrast, target size, zoom, reduced motion |
| Breaker | a running Sode, bad data | long names, no names, 2690 sources, no router, slow link, offline, no Rights, narrow window |

- **Areas:** Home and Confirm; History, Log and status; Settings and setup; Lock, users and sharing; panels list and live panels; panel editor; Grid panels; docs; phone.
- **Each screen is judged for its group** (`.overnight/AUDIENCE.md`). Sally reviews producer screens as her own, and the other screens only for words and errors. A producer screen with engineer detail on its first view is a must. An engineer screen that hides an exact value is a must too.
- **The hard rules** (`.overnight/HARD-RULES.md`) are musts in the rubric. Known breaks to start from: an uptime strip that looks the same for a router that is up and one that is down, two icons for Protected, `eye` and `loader-circle` with two meanings each, "Success" and "Connected" for one result, "Go" and "Take" for one button, Undo in Instant mode that does not name what it restores, amber "1 change" in the tie line picker, and green for the current source where the kit has it for attention.
- **The rubric is frozen before round 1.** `audit/rubric.md` has rule ids for the look. Extend it with rules for words, flow, errors, states and access, and with Sode's own rules. A later round cannot add or soften a rule.
- **Jobs are frozen too.** Two or more for each area for Sally and the operator, one sentence each, with the number of steps that a good design needs.
- **A finding** has a picture name and a box, what is wrong in one sentence, who it hurts, a rule id or a failed job, a measured value where there is one, a severity and a proposed fix. "Feels off" is not a finding.
- **Severity.** **Must**: breaks a rubric rule marked must, or fails a job. **Should**: a professional would not ship it. **Nit**: small, and still fixed when the area is open.
- **The judge (fable)** opens each picture, removes doubles and wrong claims with a reason, and groups the rest by cause. One cause gets one fix over all pages. It can lower a severity only by naming the rule that allows it. Each one that it lowers is in the report.
- A reviewer that finds nothing shows what it tried. The judge sends one known fault, planted in a test copy, to each reviewer type in round 1. A reviewer type that misses it gets a better brief and runs again.

## Part D. The fixes
- Shared causes first, in one ticket. Then one ticket for each area.
- A page that needs a new structure gets two quick prototypes and a choice with its reason. At most three pages.
- A removal of a feature is its own commit. It says why the feature is bad, what replaces it and what stored data does. It never touches an API route, or a persisted or sent name. The report lists each one first.
- The builder looks at the area's pictures before and after, and fixes what the change broke.

## Part E. The cleanup
- After the last design merge, in its own PR. One commit for each area, so that each can be read and undone alone.
- Out: dead code and exports that only tests use, wrappers that only pass on, patches on patches, options with one value, copies of one rule, CSS that matches nothing, and comments that say what the code says, tell history or repeat a doc.
- First ask what can be deleted, then what can be simpler. No file moves, no renames of persisted or sent names, no new abstraction with one user.
- Behavior stays. `TestChromeAuditCompare` shows no difference with motion off, in the tree and in the boxes. The full CI passes. Go coverage of each package does not drop.
- Tests are cleaned in separate commits after the code. A deleted test names the test that still covers the behavior.
- The report gives lines before and after for Go, JS, CSS, tests and docs. The number is a result and not a target. Do not pack code to make it smaller.

## Done
- Two rounds in a row, by new reviewers, have no must, and Sally and the operator do each job in the planned steps plus one at most. Round 1 is over all areas. Later rounds are over changed areas and one random area. The limit is four rounds. A must that the last look finds goes in the report as not ready. No round follows it. What is open then is the first line of the report: "not ready", with the list.
- Each open should and nit is fixed or has a reason that names a rule or an owner decision.
- CI is green with no flaky warning.
- One page for the owner first: is it ready to deploy, what changed most, what was removed and why, what to try by hand. Then the gallery with before and after for each page.

## Out of scope
A real router, the production server, a release or tag, and new features that no finding needs. Package moves are in run 3.
