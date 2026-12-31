# Orders of the orchestrator for the fixes (they win over JUDGED.md)

Read your rows in `JUDGED.md`, sections 1 and 3, then these.

- The judge's pictures are in `/tmp/claude-0/s/261107480840/scratchpad/audit/judge/` (`index.md` names them; `.a11y/NNN.measures` has the boxes). They come from a copy with planted faults: `#panels-new` was 5 px too low there, "New person" and "Undo the last take?" are not in the product.
- Look at the real page before you change it. If a row is wrong or the page already does it, skip it and say so. If a decision breaks an owner decision (AGENTS.md, docs/adr), keep the owner's and say so.
- A test that holds an old word or place changes with it. A test that holds a safety rule never gets weaker.
- Vocabulary: a changed word goes in GLOSSARY.md, the docs in `web/docs` and the checks too. One `changelog.d` file for each ticket, not for each row.
- **C5:** the look of Multiview stays as the owner approved it (white "Showing here"). On a plain Buttons panel the current source keeps its green and gets the words "Showing here" in the strip. The dashed edge does not run through a strip.
- **C25:** no feature goes away. The kiosk and width buttons show only to a signed-in person who can edit the panel. The width button gets a name that agrees with its state.
- **C33:** the phone header stays as the owner decided it (icons only for Server and Router). The large "Sode" title on Home stays.
- **C27:** only controls that are off for a reason that a person can act on. Do not touch a button that is off for a moment while a request is out.
- **Take and Clear order on Home, Tab on Home, the Lock:** do not change them. The owner was asked.
- **R10, also:** the wizard's Levels field says beside it that a take fails on a level that the router does not have, so set the number that the router has. No server probe.
- Pictures before and after: at most 8 for each ticket, in `/home/user/sode/.scratch/overnight/pictures/<ticket>/`, named `<row>-before.png` and `<row>-after.png`. The capture (`SODE_AUDIT_DIR=<dir>`, `-test.run 'TestChromeAuditCapture/^<group>$'`) makes them for you.
