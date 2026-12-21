DISCLOSURE: This was written by an LLM.

# Owner pass after the style repair (2026-12-20)

Status: agreed with the owner, nothing built. Each item has its own issue with an agent brief. The issue's brief is the contract for that item. This file gives the order, the shared rules and the decisions that join the items.

## Source

On 2026-12-20 the owner used the style repair (`integration/style-repair`, #987) on two simulators. They were 2500 by 750 and 2000 by 600, with 32 tie line names each way. The notes became issues #989 to #1006. #1004 was closed: it was not a bug, since only the A to B tie lines had been accepted.

## Base

All work starts from `integration/style-repair` after #987, or from main after #987 merges. Do not start from an older main: these items change the new look.

## Rules for every item

- AGENTS.md, docs/color-roles.md, ADR 0013, ADR 0014 and ADR 0015 apply. Sode CSS is layout only, and a new look needs an `ALLOW` entry in `kitlook.test.mjs` with the owner's decision.
- Write docs, UI text and comments to docs/ste.md and GLOSSARY.md.
- A user-visible change adds a `changelog.d/` fragment.
- A control keeps one size in every state.
- Numbers use the kit's mono digits. Words use the text font, also on a button (#988).
- Check each UI change at 1920, 1280 and 1000 px, Density 1 to 3, Scale 150 and phone 390, in dark and light. Add a browser check for what can break again.

## Owner decisions

| Item | Decision |
|---|---|
| Presets and Bookmarks (#989) | Presets only. The Bookmark concept goes. The strip is nine keys, Opt+1 to Opt+9, and each chip shows its digit. Decision record: #989. |
| Cell colors (#1005) | Any color. Only the cells that show and cannot be pressed: Current, Panel name, Instance name, Page name and Info. Each cell has Saturated or Muted, default Muted. A cell's own color wins over a Sode-wide color. |
| Sode-wide colors (#1006) | One color each for Source, Destination, Preset and Take, for all of Sode. No color for each item, no named sets, nothing for each profile. |
| Protect device (#994) | The Protect device number defaults to 0. If the router has a `salvoGroup`, the field takes that number. |
| Main page Grid (#999) | The main page Grid is not a panel. A route across routers uses the main page's tie line logic. |

Two calls in the #1006 brief wait for the owner's check. Do not build #1006 before the owner confirms them:

1. The Take color also colors an unsaved Save, because docs/color-roles.md gives them one role.
2. Sode sets the kit's `--bl-source`, `--bl-dest` and `--bl-commit` from these settings. This is an exception to "Sode never sets a kit token". Record it in an ADR addendum and in AGENTS.md.

## Work streams

Items in one stream touch the same files, so one agent does them in order. Streams A to E can run at the same time. Stream F starts after phase 1 of the presets rework is planned in its own issue.

### A. Main page and History

1. #997 Level swatch: center the number and make it bold.
2. #998 History: denser rows, smaller level swatches and Before. Do it after #997, since both change swatch sizes.
3. #1003 Select All and Select None keep one size.
4. #1002 Confirm dialog: hide the white key cap. The churning letter and the lockout stay.

### B. Page header

1. #1000 Server and Routers status act the same on hover and click.
2. #1001 Hide Inbox when it is empty and nothing waits.

### C. Settings and the setup wizard

1. #992 Setup wizard: a clearer step header.
2. #996 Settings: bigger section headings.
3. #993 Suggested tie lines: accept many at once, group them, keep the list still after one Accept or Dismiss.
4. #994 Protect device takes the `salvoGroup` number.

### D. Grid

1. #999 Main page Grid uses the Tie line picker.
2. #995 Gently round the Grid's names and role bars. Crosspoints, grid lines and the 72 px cells stay.

### E. Colors

1. #1006 Sode-wide colors, after the owner confirms the two calls above.
2. #1005 Colors for each display cell. It can go first if #1006 waits, since the two touch different cell kinds. If both are built, a cell's own color wins.

### F. Presets rework (#989)

The decision record on #989 holds the design and four phases. Phase 1 deletes no data:

1. The preview table: one component for the take confirm, shared with the phone, the Grid and tie lines.
2. Save as preset beside Take (#750).
3. Save for defaults to Mine.
4. #990 Preset organizer spacing.
5. #991 Panel builder search matches the kind word.

Phases 2 to 4 delete Bookmarks and change persisted names. They need the owner's approval of the names first (AGENTS.md, "Kept old names"). The forks under "Still open" on #989 also need the owner's answer before phase 2.

## Done for this pass

- Each issue's acceptance criteria pass, with CI green on its PR.
- One visual acceptance round over the changed screens, at the sizes in "Rules for every item", finds nothing open.
- #989 phase 1 is built. Phases 2 to 4 are planned in issues.
