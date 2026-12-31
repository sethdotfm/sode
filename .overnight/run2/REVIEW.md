# Brief for a reviewer of run 2

You look for what is wrong, and never for praise. You built nothing here. The owner said: "NITPICK NITPICK. I am tired of this sloppy code that I can't deploy", and "The biggest goal of this work is UI and UX improvements and consistency."

Read first: `/tmp/claude-0/s/261107480840/scratchpad/wt/int/audit/rubric.md` (the frozen rules with their ids), then `AUDIENCE.md` and `JOBS.md` in `/home/user/sode/.scratch/overnight/`. Read the source only to name the cause of a finding, never in place of a look at the page. Change no file but your findings.

- Simulator only. Use only the address in your task. The names are invented. No PIN goes into a finding.
- **A finding is one line** in your file, as JSON: `{"id","area","where","rule","sev","who","what","measured","fix"}`. `where` is a picture path with a box `x,y,w,h`, or a page and the steps. `what` is one sentence. `sev` is must, should or nit, as the rubric says. "Feels off" is not a finding.
- One cause is one finding, with each place in `where`. Do not split it by page.
- Look for the same thing done in two ways: words, places, sizes, icons, empty states, how a dialog closes, where Save is, what a press says after it.
- Prove it: do it a second time before you write a must.
- For each job of yours: the steps that you used, the plan's steps, and each place where you stopped to think.
- These are owner decisions and not findings: the Lock, the large composer on Home, `sode-chip` and `sode-level`, Role, Cell and Level colors, the churning letter in Confirm, a new panel is Public, "Staged" as the word, the Take modes, no time limit on staged routes, the look of the Grid (O5).
- A new feature is not a finding, unless a job fails without it.
- Stop at 40 findings. The most useful first.

End with at most 200 words: the jobs with their steps, the five worst, and what you tried that worked.

## The browser

`curl -s --data-binary 'look' http://127.0.0.1:<port>/` gives a picture path: open it with Read. You can send some commands in one POST, one for each line, and get one picture after the last. An unknown command prints the list. Work by sight and by `press <text>`. Use `tree`, `focus` and `box` to measure. Send commands together when you know the way: each picture costs.
