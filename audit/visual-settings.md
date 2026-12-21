# Visual audit: two routers, Settings, approval cards

Base: 770374bd. Screens 200-227, 300-357 and 900-907 in `audit/shots/`, light and dark, each opened and read. Findings come from the pictures first. The "likely cause" column was filled in afterwards from `audit/code-settings.md` (CS-) and `audit/code-main.md` (CM-); where neither file names a cause, the cell says what the picture suggests.

Capture notes, not findings: 906/907 are labelled "main" but show Settings (the card sits on the Settings page). 330 and 334 are the same frame (the page cannot scroll further). 224 and 225 show different row counts (capture timing).

| id | area | screenshot or file:line | rule | severity | what is wrong | likely cause |
|---|---|---|---|---|---|---|
| VS-001 | Main, composer levels | 200, 201, 202, 222, 226 | O2 | high | Composer level picks are rounded, outlined and wider than tall. The tall "1" cell is rounded too. O2 wants flat square fills. | `.sode__pick` / `.sode__lpick` are `bl-btn` (CS-11, CM-009, CM-012) |
| VS-002 | Main, History levels | 200, 202, 210 | O2 | medium | History swatches are flat but 2-digit numbers touch the edges ("10", "13" fill the cell). O2 asks for more room around the number. | `.sode__bar > .sode__slot` min size `space-7` (CS-12, CM-011) |
| VS-003 | Levels, everywhere | 200, 202, 224, 312, 316 | G3, O2 | medium | Five swatch looks on these screens: rounded composer picks, cramped History squares, wide-rectangle Log cells, small squares beside hex fields in Level colors, and a tight strip under Default levels. | per-screen overrides of `.sode__slot` (CS-13, L1-L8 in code-settings) |
| VS-004 | Main, History #2 | 210, 211, 222, 226 | O2, G5 | medium | In a one-level route the off levels are bare numbers with no swatch or stripe. The row looks like a different component from the #0 row under it. | `sode__slot-none` has no style (CS-14, CM-011) |
| VS-005 | Main, History #2 | 210, 222, 226 | G4 | low | A grey bar sits under the level grid of the #2 row and nowhere else. It reads as a stray rule or a scroll bar. | `.sode__bar` overflow scroller with native bar (CM-024) |
| VS-006 | Main, levels input | 200, 202, 210 | G5, G3 | medium | The Levels box has a dark left bar like the role bars on Source (sage) and Destination (khaki). Levels has no role, so the bar suggests one. | composer role strip drawn as a CSS gradient on all three boxes (CM-015) |
| VS-007 | Main, router labels | 200, 202, 210 | G3, G5 | medium | "Router A" / "Router B" under the boxes are bold text with the same weight as the "Show all sources" link beside them. They do not read as a state label, and their spacing to the link differs per box (166 px vs 94 px). | label and link in one row with free spacing (taste; no code note) |
| VS-008 | Main, route across routers | 202, 203 | G6 | medium | With A.11 to B.4 typed, nothing in the composer says the route crosses routers and will open the Tie line picker. Only the small "Router A" / "Router B" words differ. | no hint for a cross-router route |
| VS-009 | Main, Sending / Receiving | 202, 203 | G1 | low | "Sending to 1" and "Receiving from 1" sit side by side but the right block has an extra "CURRENTLY ON B.4 STAGE MON" line, so the swatch grids and chips do not line up. | different block structure per side |
| VS-010 | Main, Sending / Receiving | 202, 203 | G5 | low | "Sending to" has a down arrow and "Receiving from" an up arrow. Neither direction matches the left-to-right flow of the composer. | icon choice (taste) |
| VS-011 | Main, Sending / Receiving | 202, 203 | G7 | low | Three small-caps heading levels stack in one block ("RECEIVING FROM 1", "CURRENTLY ON ..."), with the same size and weight. | heading variants (CS-47) |
| VS-012 | Main, chips | 202, 203, 210, 211 | O3 | high | Route chips have identity fills: "A.11 TX 2" and "B.4 Stage Mon" khaki, "B.4 CG1 Key" and "A.11 Zoom 1" sage. In dark these become heavy brown and green blocks. O3 allows identity only as a role bar. | chip builds with role fill, no role bar (CM-004, CM-005, CM-006) |
| VS-013 | Main, chips | 202, 210 | O1 | high | None of the main-page chips has the 1px dark rim or the left role bar. Rim, height and padding differ between the Sending chip, the History chips and the Via chip. | kit pill used unchanged in 14 builders (CS-01, CS-08, CM-004) |
| VS-014 | Main, History route cell | 210, 211, 222, 226 | G1 | medium | In the tie-line History row the destination chip wraps to a second line, and an arrow is left after "Via TIE 1" pointing at empty space. | route cell flex row wraps chip, not the arrow with it (CM-008) |
| VS-015 | Main, History Via chip | 210, 222 | O1, G3 | medium | "Via TIE 1" is a pale rimmed pill, shorter than the source and destination chips beside it. | `sode-via` pill (CS-08, C5) |
| VS-016 | Main, History Protect badge | 200, 201, 210 | S1 | high | The Protect badge has a yellow dot and, in dark, yellow text. Yellow is caution and Take. color-roles says a Protect shows its shield and words in the text color. | `bl-badge` with warn tone and a dot (CS-10) |
| VS-017 | Main, History Protect badge | 200, 202 | K6, G4 | low | The Protect badge carries a dot and a shield icon. The dot adds nothing and is a painted dot, not `bl-dot`. | badge markup with dot plus icon |
| VS-018 | Main, History row | 200, 202 | G1 | low | "(device 99)" wraps under the Protect badge and does not line up with the destination chip to its right. | free text after a badge in a wrapping cell |
| VS-019 | Main, History row | 200, 202 | K15 | medium | "A.8 Zoom Re..." is cut although the row has about 90 px of free space before "External". | fixed chip max-width in History (CS-54 pattern) |
| VS-020 | Main, Undo / Redo | 200, 210, 226 | K9, G6 | medium | Disabled Undo and Redo are faint with no rim and no reason. On the External row and during Lost link the user cannot tell why. | bare `.disabled` (CS-32) |
| VS-021 | Main, Clear | 200, 210, 222, 226 | K9, G6 | medium | Disabled Clear has no rim and is barely readable. It gives no reason. | CM-021 |
| VS-022 | Main, History filter clear | 200, 202 | G4 | low | The square clear button next to the filters shows (disabled) when both filters are empty. It tells nothing. | always-shown clear control |
| VS-023 | Main, Bookmarks | 200, 202, 210 | K17 | low | With no bookmarks the strip shows only Edit and All presets. No `bl-empty` line says the strip is empty and how to fill it. | no empty state |
| VS-024 | Main, Last / Next chips | 210, 211, 222, 223, 226, 227 | G1 | high | "Last B.4 Stage Mon" runs into the "DESTINATION" label and covers its last letter. | Last chip width grows from the label's right edge (CM-056) |
| VS-025 | Main, Last / Next chips | 210, 211, 222 | O3, O1 | high | Last/Next chips use sage and khaki fills and are shorter and flatter than every other chip. "Last 1" for levels is a third look (grey, rimmed). | `bl-btn--sm` with role fills (CM-056) |
| VS-026 | Main, Last chip | 222, 223 | G6 | low | With Router B down the composer still offers "Last B.4 Stage Mon", a destination that cannot be patched now. | Last chip not tied to router state |
| VS-027 | Main, success banner | 210, 211 | S4 | medium | The banner title is "Success". color-roles gives the words "Take resolved". | banner kind text (CM-040) |
| VS-028 | Main, success banner | 210 | S4 | low | "Via" is capitalised mid-sentence ("B.4 Stage Mon Via TIE 1"). | string |
| VS-029 | Main, success banner | 210, 211 | O3 | medium | The success banner is a full green fill. O3 (strict) says a normal state has no color; at most the "just routed" cue should be a mark, not a filled panel. | `sode-alert--routed` green mix (CM-040) |
| VS-030 | Main, History ids | 210, 222 | G6 | low | History shows #2 then #0. The missing #1 makes the user wonder what was hidden. | tie take uses two ids |
| VS-031 | Header, status | 200, 202 | K14 | low | The Server and Routers icons carry a tiny check-circle overlay, smaller than the main icon and hard to read. | custom `.sode__state` with a second glyph (CM-030) |
| VS-032 | Tie picker, frame | 204-209 | K3, K5 | medium | The picker and the tie confirm have a thick accent-blue frame round the whole dialog. K3 wants a 1px rim; accent is focus and selection only. Change PIN, Save review and Approval have a thin rim, so dialogs have two looks. | dialog focus outline on the modal itself (CS-33, CM-036) |
| VS-033 | Tie picker, chips | 204, 206, 208 | O1 | high | Source, destination, current-source and path chips are grey pills with no rim and no role bar. | kit pill (CS-01, CM-004) |
| VS-034 | Tie picker, chosen card | 204, 205, 206, 207 | S1, K5 | high | The highlighted tie card is filled lavender (light) and violet (dark). Purple is No data only. A chosen row should be neutral (`--bl-latch`) or accent if it is "selected to act on". | `.sode-tiepick__choice--on` fill (CS-11 inventory, CS-17) |
| VS-035 | Tie picker, chosen card | 204, 206 | K4, G3 | medium | The chosen card has a 3 px black (light) / white (dark) ring. That is a second focus-ring look next to the kit's accent ring. | cursor ring `3 x border-w` text-strong (CS-19) |
| VS-036 | Tie picker, state | 204 vs 206 | G5 | high | Before and after the user picks a tie line, the cards look the same (fill, ring and filled square). Only the Review button changes. A user under pressure cannot tell whether a choice was made. | highlight cursor and chosen state share one style |
| VS-037 | Tie picker, marks | 204, 205 | G5, O4 | medium | Each card has a square box (filled black when on) like a check box, but the choice is one of many. It is not the kit radio or check. | hand-made mark in the card |
| VS-038 | Tie picker, badges | 204, 205 | K6, G4 | low | "Best" has a grey dot and a star; "1 change" has a yellow dot and a warning triangle. The dots add nothing. | `bl-badge` with dot and icon (CS-10) |
| VS-039 | Tie picker, card layout | 204, 205 | G3, G1 | medium | In TIE 1 "Currently" sits above the chip; in TIE 2 it sits on the same line as the chip. Two layouts for the same card. | card grid reflows by badge count |
| VS-040 | Tie picker, words | 204 | G5, S4 | low | "No change known" under each card is unclear: change to what, known by whom. | string |
| VS-041 | Tie picker, layout | 204, 205 | G2 | medium | The map uses the left half of a very wide dialog; the right 40 percent is empty while the cards are cramped. | fixed picker size `min(94vw, 92rem)` (CS-33) |
| VS-042 | Tie picker, scroll bar | 204, 205 | S2, G1 | medium | A big scroll bar stands in the middle of the map, between the cards and the destination, and the wire crosses it. It looks like part of the drawing. | bigscroll bar on the cards column (CM-046) |
| VS-043 | Tie picker, wires | 204, 205 | S1, K14 | medium | The chosen wire is a black (light) / white (dark) dashed cable and the other is a thin grey line. color-roles says the tie line cable is slate. | stroke colors and dash literals (CS-16, CS-18) |
| VS-044 | Tie picker, head | 204 | G5 | low | The title bar's right side says "A -> B, for B.4". It is cryptic and repeats the first line of the body. | head summary string |
| VS-045 | Tie picker, step heading | 204 | G7 | low | "STEP 1:" with a colon, then "ROUTER A TO ROUTER B" on the next line, both small caps. A third heading style in the dialog. | heading variants (CS-47) |
| VS-046 | Tie picker, Other route | 204 | G5 | low | "Other route" is a lone small button under the path box. It does not say what it does or how it differs from j/k. | free button outside the toolbar (CS-28) |
| VS-047 | Tie picker, Review | 204, 205 | K9, G6 | medium | Review (Enter) is disabled with no reason while a card already looks chosen. In dark the disabled button keeps an amber rim. | bare `.disabled` (CS-32) |
| VS-048 | Tie picker, path box | 204 | G7 | low | The affected-destination line ("B.12 Rec A: currently ...") is small muted text with no chip, so the one thing that changes elsewhere is the weakest line. | plain hint text |
| VS-049 | Tie confirm, wire | 208, 209 | K14, G3 | medium | The wire between chips is a film-strip ladder pattern, unlike the picker's dashed cable. Two drawings of one tie line. | `.sode-tieconfirm__wire` fill (CS-15) |
| VS-050 | Tie confirm, wire | 208, 209 | O3 | medium | The wire is a filled tie-line color bar outside a panel page. | CS-15 |
| VS-051 | Tie confirm, chips | 208 | O1, G3 | medium | The TIE 1 chip is shorter than the end chips in the same row. | Via chip not control-high (CM-007) |
| VS-052 | Tie confirm, warning | 208, 209 | K13, K2 | medium | "Affected destinations: 1" is a badge stretched to the full dialog width as a pill. A warning bar is `bl-alert--warn` with its kit corners. | `bl-badge` used as an alert (CS-48) |
| VS-053 | Tie confirm, affected list | 208 | G3 | low | "B.12 Rec A" in the affected list is plain small text, while every other end in the dialog is a chip. | hint text, not chip |
| VS-054 | Tie confirm, key cap | 208, 209 | G3, G7 | medium | The "V" key is a huge black (light) / white (dark) block, far larger than the kbd keys in the picker footer. In dark it is the brightest thing on screen. | `.sode__key` hand-styled kbd (CM-039) |
| VS-055 | Tie confirm, text | 208 | G7 | low | "Esc goes back to the tie lines and keeps your choices." is smaller and muted on the same line as "Press V to take." | mixed sizes in one line |
| VS-056 | Tie confirm, size | 208, 209 | G2 | low | Two thirds of the dialog is empty below the content; the footer sits at the bottom of a fixed-height box. | fixed picker height reused (CS-33) |
| VS-057 | Degraded, banner | 222, 223 | S1 | high | "Router B is down" shows as a yellow caution box. A router down is a failure (red), as the "1 of 2 down" chip next to it already says. | Degraded `bl-alert` variant (CM-043) |
| VS-058 | Degraded, banner | 222, 223, 226 | K13, G3 | medium | The router-down message is a centred floating box under the header, and Lost link is a full-width band above the header. Two banner placements and shapes. | four banner/alert shapes (CM-043, CS-48) |
| VS-059 | Degraded, banner | 222 | G2 | low | The router-down box pushes the whole page down by about 60 px. | in-flow alert |
| VS-060 | Header, router status | 222, 223 | G5 | low | When one router is down the word "Routers" is replaced by "1 of 2 down". The status loses its label. | status text swap (CM-030) |
| VS-061 | Lost link, banner | 226, 227 | G1 | medium | In the Lost link diagram the icons and labels do not share a centre line: "This browser" is inline, "Sode server" has its icon above the label, Router A/B have the label above the address. | CM-001 |
| VS-062 | Lost link, banner | 226, 227 | G6 | high | Both routers are lost but only one "lost" mark shows (between the server and Router A). Router B has no state glyph. | link nodes and wires have no style (CM-001) |
| VS-063 | Lost link, header | 226, 227 | G6 | high | During Lost link the header loses the Server and Routers status items; only Inbox remains. The status the user most needs disappears. | status hidden in offline state |
| VS-064 | Lost link, banner | 226 | G7 | medium | The heading "Lost link: every Router link is down" is small body text on a pale pink band. A full-window failure reads quieter than the success banner. | banner heading size (CM-001) |
| VS-065 | Lost link, words | 226 | S4 | low | "Router" is capitalised mid-sentence ("every Router link is down"). | string |
| VS-066 | Lost link, Take | 226, 227 | K9, G6 | medium | Take is disabled with a faint amber rim and no reason under it. | CM-021 pattern |
| VS-067 | Log, uptime | 224, 225 | S1, G6 | high | Router B "94.0% up, 1 drop" and Router A "99.9% up" both show bars that are almost all purple (No data) with one yellow cell; Router B's drop has no red cell. The bar contradicts the numbers. | uptime bar fill per bucket (CM-060) |
| VS-068 | Log, legend | 224 | K6 | low | The legend keys are painted squares, not `bl-dot`. | `.sode-up__key` (CS-53) |
| VS-069 | Log, filters | 224, 225 | G5 | medium | "All" is off while Connects, Commands, API, Router link and Settings saves are on. It is not clear whether All means "every kind" or is just one more toggle. | `sode-log__chip` buttons (CS-07) |
| VS-070 | Log, filters | 224 | O1, G3 | medium | Log filter "chips" are 8px small buttons; Settings filter toggles (Tie lines, Protects) look different again. | CS-07 |
| VS-071 | Log, dates | 224, 225 | O4 | medium | From and To are native datetime inputs ("yyyy-mm-dd, --:--:--" with the browser's calendar icon), not kit inputs. | native `datetime-local` |
| VS-072 | Log, levels | 224 | O2 | medium | Log level cells are wide rectangles, not squares. | `.sode-log` level cell `space-7` height with padding (CS-13, L7) |
| VS-073 | Log, header | 224 | G3 | low | The Log page header starts at the window edge with a title, and its content is wider (171-1727 px) than the main page column (371-1527 px). | own page layout |
| VS-074 | Log, row | 224 | G5 | low | In "Sign in Ana" the name is muted grey and looks like a link. | muted span for the actor |
| VS-075 | Settings, layout | 300, 304, 306, 302 | G3 | high | The same preferences appear in three layouts: This browser as label-left rows with "Save for me", Everyone's defaults as a 3-column label-above grid, Profile as a 2-column grid (342). Routers and Locks use yet another 2-column grid. | per-section markup (CS-47, "Markup variety") |
| VS-076 | Settings, header | 300 vs 200 | G3 | medium | The Settings header has a "Sode" wordmark at the window's left edge; the main page header has none and starts at the page column. | `.sode-bar` placement per page (CM-057) |
| VS-077 | Settings, nav | 212, 300, 316 | G1 | low | The nav column starts about 110 px below the top of the first section on screen, its white panel ends abruptly, and the search field sits above it outside the panel. | sticky TOC with its own top offset (CM-049) |
| VS-078 | Settings, nav | 212, 316 | G4, S4 | medium | The nav shows Routers > Routers > Router A. The same word is the band and the section. | section named like its band |
| VS-079 | Settings, nav | 214 | G6 | low | Picking Router B does not mark "Router B" in the nav; the current item stays "Routers". | scroll-spy on sections only |
| VS-080 | Settings, nav | 334 | G5 | low | Scrolled to the page end, the nav marks "Run setup again" even when Proxy is the section asked for. | scroll-spy at page end |
| VS-081 | Settings, headings | 212, 300, 312 | G4 | medium | A band ("ROUTERS") is followed straight away by a section of the same name ("Routers"), each with its own rule line. Two headings and two lines say one thing. | H1 band + H2 legend (CS-47) |
| VS-082 | Settings, role badges | 212, 304, 312, 324 | K6, G4 | medium | Every section title has an "Administrator" or "Trusted" pill with a grey dot. The dot is painted and means nothing; the pill repeats on every section. | `bl-badge` with dot (CS-10) |
| VS-083 | Settings, sub-headings | 212, 316 | G3 | low | Sub-headings differ: "CONNECTION A change here reconnects only this router." puts help beside the caps heading; "ROUTER" and "LEVELS" have none; elsewhere help sits under the field. | per-block markup |
| VS-084 | Settings, Locks | 220, 322 | G3 | low | One row has "PAGE LOCKS" (small caps) beside "Auto-lock after (min)" (bold label). Two label styles side by side. | legend vs label |
| VS-085 | Settings, spacing | 216, 220, 312, 330 | G2 | medium | Gaps between sections vary: about 90 px after the Tie lines table, 130 px after "Enter confirms takes", 40 px between Export & Import and Run setup again. | per-section margins (CS-35, CS-36) |
| VS-086 | Settings, save bar | 212, 220, 316, 326 | G1 | medium | The sticky save bar cuts fields in half (Default levels, Apply an Access preset, the Proxy help) with no edge or shadow above it. | save bar over content with no top edge |
| VS-087 | Settings, save bar | 212, 300 | G4, K15 | low | "Saved to ...js0134jgcrrl1mrbhhj40000gn/T/sode-test-.../config.yaml" is a long left-cut path in a code box on every screen. It tells an operator little. | path shown in full in the bar |
| VS-088 | Settings, save bar | 356, 357, 906, 907 | G4, G1 | medium | With an error, the save bar stacks three messages ("1 change not saved.", "Confirm and results has unsaved changes. Save, or press Discard and exit.", "Unsaved changes"), grows to three lines and covers the section above. | bar messages added, not replaced (CS-48) |
| VS-089 | Settings, numbers in prose | 216, 220, 300, 312, 222 | K8 | medium | Zeros in sentences are slashed: "Sode set 0", "device number is 0", "0 is off.", "level 0", "(100%)", "(30 seconds)", "120 destinations". K8 says prose uses the text font. | `bl-num` on prose (CS-30) and the num token (CM-026) |
| VS-090 | Settings, words | 300 | G5 | low | "Everyone's default (2 (medium))" has nested brackets. | option label template |
| VS-091 | Settings, This browser | 302, 304 | G4 | medium | Thirteen "Save for me" buttons, one per row. | per-row button |
| VS-092 | Settings, This browser | 304 | G1 | low | The "Save for me" column ends at 1272 px; every other section's right edge is 1306 px. | fixed select width |
| VS-093 | Settings, My user | 300 | G5, S4 | low | Signed out, the section offers "Step in" and says "Guest Rights" with a capital R. | string, state check |
| VS-094 | Settings, My user | 304, 306 | G7, K10 | medium | Eight buttons of one weight in two rows, plus Lock alone at the far right. No grouping by what they do (PIN, keys, profile, session). | own flex row (CS-28) |
| VS-095 | Settings, My user | 304 | S4 | low | "Copy this browser to My user" capitalises "My". | string |
| VS-096 | Settings, History | 306, 357 | G6 | medium | "Hidden destinations in History" holds "65, MV, !MV 1" with no help for the syntax. | missing hint |
| VS-097 | Settings, History | 306, 357 | K9 | medium | "Clear History" clears History for everyone but is a default button with no guard look and no warning text. | button role (CS-46) |
| VS-098 | Settings, Level colors | 312, 313 | G1 | low | The swatch (24 px) is shorter than the hex field (36 px) beside it, and the palette icon floats 25 px to the right of the field. | CS-13 L6, icon button helper (CS-45) |
| VS-099 | Settings, Level colors | 312 | K18, K14 | medium | The palette (color picker) icons have no button frame and look smaller than 24 px. | `bl-btn--icon` variants (CS-45) |
| VS-100 | Settings, Level colors | 312 | G6 | low | The help says "Grey text is the default color" but no hex value is grey, so the user cannot tell which are default. | default marker not drawn |
| VS-101 | Settings, Level colors | 312 | K8 | low | The hex fields read as body text. Hex is code. | missing `bl-text-mono` (CS-31) |
| VS-102 | Settings, Routers list | 212, 213, 214, 215 | O1, K2 | medium | The router picker is a row of pills. | `bl-chip sode__rrow` (CS-03) |
| VS-103 | Settings, Routers list | 212, 213, 214, 215 | K5 | high | The router on show is an accent-filled pill (dark teal in light, cyan in dark). Accent is focus and act-on; current is neutral. | `bl-chip--selected` (CS-04) |
| VS-104 | Settings, Routers list | 214 | G5 | high | In light, the chosen "B Router B" is black text on dark teal and is nearly unreadable. | accent fill with default ink (CS-04) |
| VS-105 | Settings, Routers list | 212 | G5 | high | Inside the chosen "A Router A" pill the "Default" badge is grey on blue and cannot be read. | badge inside an accent chip |
| VS-106 | Settings, Routers list | 212 | G4 | low | Pills read "A Router A" and "B Router B": the prefix repeats the name. | label = prefix + title |
| VS-107 | Settings, Routers | 212, 316 | G5, S4 | low | "No item is Broken or Name moved." capitalises two terms mid-sentence and does not say what they mean. | string |
| VS-108 | Settings, Routers | 212, 214 | K9, G6 | low | Move up / Move down disabled at the list ends are faint, rimless and give no reason. | CS-32 |
| VS-109 | Settings, Routers | 312, 316 | G4 | low | With one router the action row still offers "Swap...". | control not hidden when it cannot act |
| VS-110 | Settings, Routers | 212 | G7 | low | The row mixes "Communication Log" (go to another page) with edit actions (Move, Swap, Remove), all the same look. | one button row (CS-28) |
| VS-111 | Settings, Routers | 212 | G4 | low | Router title shows the placeholder "Router title", the same as its label. | placeholder = label |
| VS-112 | Settings, Routers | 212 | G2 | low | The Prefix help wraps to two lines under a narrow field while space is free to its right. | field width on a 3-column grid |
| VS-113 | Settings, Routers | 212, 316 | G2 | low | "Name character limit" sits alone on a new row under a three-field row, leaving two empty cells. | grid fill |
| VS-114 | Settings, number fields | 212, 216, 312, 326, 340 | O4 | medium | Matrix, Levels, Level offset, Hop weight, Confirm lockout, Auto-lock, Rate limit and Longest PIN show the browser's spinner arrows, not a kit control. Many are full-width for 1 to 3 digits. | native `type=number` |
| VS-115 | Settings, Routers preview | 316 | O2, G3 | low | The level strip under Default levels is a row of wide touching cells, another swatch look. | routers.css width from label (CS-13 L6) |
| VS-116 | Settings, Tie lines table | 216, 217, 218 | G1 | high | The header reads "FROM (DESTIN TO (SOURCE)": two column titles run into each other and are cut. | `th` widths by `nth-child` (CS-51) |
| VS-117 | Settings, tables | 216, 220, 318 | K12 | medium | In light the Tie lines and Protects tables have a heavy 1px dark outer frame; in dark the frame is faint. History and Log tables have none. | `bl-grid` frame vs bare table (CS-22) |
| VS-118 | Settings, Tie lines table | 216 | G4 | low | Each From/To cell repeats "Router A" / "Router B" on a second line, and the group row repeats "A to B, 2 Router A to Router B". | cell builder |
| VS-119 | Settings, filter toggles | 216, 220 | G5 | medium | "All routers 2", "A 2", "Sode's 0", "Mine 0": the count is glued to the label with no separation, so "A 2" reads as a name. | toggle label + count in one string |
| VS-120 | Settings, Protects | 216, 220 | G5 | low | Two filter groups (kind, router) sit in one row with no label telling them apart. | no group label |
| VS-121 | Settings, counts | 216, 220 | G3 | low | Tie lines puts its count line at the right; Protects puts it at the left. | per-section markup |
| VS-122 | Settings, Tie lines | 216 | G6 | low | "Hop weight" has no help text. | missing hint |
| VS-123 | Settings, Protects | 216, 220, 318 | K15, K9, G6 | medium | Three "Free Sode's Protects..." buttons are disabled with no reason, and two are cut ("Free Sode's Protects on A..."). In dark they nearly vanish (221). | CS-32, fixed width |
| VS-124 | Settings, Protects | 216, 220 | G3 | low | Group rows are named "A" for router A and "B Router B" for router B. | title fallback differs |
| VS-125 | Settings, Protects | 216, 220 | G4 | low | "Protect is off for this router, because Sode's device number is 0." and "Open router settings" repeat in every router group. | notes inside the table (CS-50) |
| VS-126 | Settings, Protects | 320 | G4 | low | With one router the table still has a collapsible group row "Router". | group always drawn |
| VS-127 | Settings, Protects | 220, 320 | G3 | low | The Protects explanation sits under the table, about 50 px down; other sections put help under the heading. | CS-50 |
| VS-128 | Settings, Tie line editor | 218 | K9, G7 | medium | The editor's "Add tie line" is amber (commit). Commit is for applying unsaved edits; adding a row to the form is not. Other dialogs use green or default for the same kind of step. | `bl-btn--commit` on an add button (CS-46) |
| VS-129 | Settings, Tie line editor | 218 | G4 | medium | Two "Add tie line" buttons on screen (the disabled one above and the amber one in the editor). | GUIDE 1: one button per action |
| VS-130 | Settings, Tie line editor | 218 | G5 | low | From (destination) and To (source) both show "such as A.5", though they are on different routers. Tie line name has no placeholder. | placeholder strings |
| VS-131 | Settings, Tie lines empty | 318 | K17 | low | With one router, Tie lines shows plain text, not a `bl-empty`. | no empty pattern |
| VS-132 | Settings, Users | 324, 322 | G7 | medium | The user list (Ana, Bo, Cy) sits under the "NEW USER DEFAULTS" heading, so it looks like part of the defaults. | heading placed before list |
| VS-133 | Settings, Users | 324 | G6, K12 | low | Users are a name and a button per line, with no table, no role and no PIN state. | list markup |
| VS-134 | Settings, API | 326 | G6 | medium | Keyless scopes stay ticked and live-looking while Keyless API is off. Nothing says they do nothing until it is on. | no dependent-disabled state |
| VS-135 | Settings, API | 326 | G1 | low | The scope check boxes wrap into ragged rows of 7, 4 and 1. | free flow row |
| VS-136 | Settings, Proxy | 326, 330 | G6 | low | "Trusted proxies" is an empty field with no placeholder or format help. | missing hint |
| VS-137 | Settings, Proxy | 330 | G2 | low | Inline code boxes in the help are taller than the text line and push the lines apart. | code box padding in prose |
| VS-138 | Settings, Export / Run setup | 330, 334 | G4 | low | "Export & Import" and "Run setup again" sections repeat their title as the only button. | one-button sections |
| VS-139 | Settings, Run setup again | 334 | G6 | medium | Nothing says what "Run setup again..." does or whether it keeps the current settings. | missing hint |
| VS-140 | Settings, search | 336, 337 | K3 | medium | The search result list has no rim or shadow, is narrower than the field, and is cut at the bottom ("Levels" then half a line). | own result list (CM-019) |
| VS-141 | Settings, search | 336, 337 | K4, G3 | low | The first result has a black left bracket mark, a cursor look not used elsewhere. | `is-hi` hook with no style (CS-42) |
| VS-142 | Settings, search | 336 | S4, G3 | low | Result paths read "Section in Look and feel" and "in Routers > Routers": two phrasings, and a repeated word. | result line builder |
| VS-143 | Settings, search | 338, 339 | K17, G6 | low | "No match" covers the first nav item and gives no next step. | popup over nav |
| VS-144 | Dialogs, Manage users | 340, 341 | K12, O4 | medium | Manage users is a grid of inputs and buttons, not a table; only three columns have headers. | `.sode__users-table` pseudo-table (CM-035) |
| VS-145 | Dialogs, Manage users | 340 | G1 | low | Row buttons (Edit profile, Edit rights, Sign out all) are shorter than the inputs in the same row. | small buttons in a control-height row |
| VS-146 | Dialogs, Manage users | 340 | K15 | low | The PIN placeholder is cut to "unchang...". | narrow field |
| VS-147 | Dialogs, Manage users | 340 | K9 | medium | "Remove" is bare ghost text, unlike every other row action, and has no danger look. | `--ghost --sm` (CS-46) |
| VS-148 | Dialogs, Manage users | 340 | G6 | low | Ana's "No PIN" is disabled with no reason. | CS-32 |
| VS-149 | Dialogs, Manage users | 340 | G6 | low | The only footer action is "Close"; nothing says whether the edits are kept and need the page Save. | footer text |
| VS-150 | Dialogs, tabs | 341, 349 | G3 | low | In dark the tab strip of Manage users and Export & Import sits on a filled band; in light it does not. | theme-only tab background |
| VS-151 | Dialogs, Profile | 342 | S4 | medium | Profile says "Not set"; This browser says "Everyone's default (...)" for the same state. | two option labels |
| VS-152 | Dialogs, Profile | 342 | G3 | low | The User defaults order differs from This browser (Search in History and Next match swap places). | separate field lists |
| VS-153 | Dialogs, Profile | 342 | G4 | low | "Swap..." shows under "No item is Broken or Name moved." | control not hidden |
| VS-154 | Dialogs, Change PIN | 344 | G3 | low | Cancel sits at the left of the footer here; other dialogs put Cancel/Close next to the main action on the right. | per-dialog footer |
| VS-155 | Dialogs, main action color | 344, 346, 348, 218, 354 | K9, G3 | high | The main action of a form has three colors: amber (Change PIN, Add tie line, Save 1 change), green (Make API client, Export, Approve), default (Choose a file...). One role, three looks. | callers pick roles freely (CS-46) |
| VS-156 | Dialogs, API clients | 346, 347 | K7 | medium | "Make API client" is green (`--ok`, positive finish) in the middle of a form; in dark it is a bright mint block. | `bl-btn--ok` |
| VS-157 | Dialogs, API clients | 346 | G5 | low | The Name field shows "Desk app" as placeholder text that reads like a value. | placeholder |
| VS-158 | Dialogs, API clients | 346 | K17 | low | "No API clients" is plain text at the top of the dialog. | no empty pattern |
| VS-159 | Dialogs, Export | 348, 349 | O4 | medium | "Include PINs" is a switch. GUIDE 1 keeps switches for changes that go to the device at once; this is a form option (check box). | `bl-switch` |
| VS-160 | Dialogs, Export | 348 | G6 | medium | "Include PINs" is on by default with no warning that the file then holds PINs. | missing hint |
| VS-161 | Dialogs, Export | 348 | G4 | low | Empty rows say "None 0 B": two words for nothing. | row label |
| VS-162 | Dialogs, Export | 348 | G7 | low | Three footer buttons, two of them main actions (Back up everything, Export). | two primaries |
| VS-163 | Dialogs, Export / Import | 348 vs 350 | G2 | low | The dialog shrinks from full height to a short strip when the Import tab is picked. | dialog height follows tab content (CS-33, CS-34) |
| VS-164 | Settings, unsaved | 352 | G6 | medium | The changed field (Confirm lockout 900) has no mark. Only the window frame and Save say something changed. | no field-level commit state |
| VS-165 | Save review | 354, 355 | G7 | low | The topic "Look and feel" is bold mixed case and the sub-topic "CONFIRM AND RESULTS" is louder small caps. | review table rows |
| VS-166 | 4K | 356 | K16 | high | At 3840x2160 the Settings page stays at 100 percent: small text in a narrow centre column. AGENTS.md wants 150 percent there. | root scale rule for Settings not applied |
| VS-167 | 4K | 356 | G3 | low | At 4K, Confirm and results falls to one column, while at 1920 it has two. | grid breakpoint |
| VS-168 | Settings, error | 356 | G1, S1 | high | "Not saved. User "Cy" has no valid PIN." shows under Confirm lockout, a field it has nothing to do with, in olive/amber text. A failure is red and belongs with the user. | error placed in the last-edited section (CS-48) |
| VS-169 | Approval dialog | 900, 901 | G1 | high | The approver name list drops over the PIN field and hides it; only the eye button shows. | list not inside the field's flow (CM-019 pattern) |
| VS-170 | Approval dialog | 900 | K3 | medium | The list has no rim or shadow and is narrower than the field. | same as VS-140 |
| VS-171 | Approval dialog | 900 | S4 | low | "needs Approval from an Administrator" capitalises Approval. | string |
| VS-172 | Approval cards | 902, 904 | G6 | medium | While the save waits for approval the save bar still says "Unsaved changes" with an amber Save; it does not say "waiting". | save bar state not tied to the card |
| VS-173 | Approval cards | 904, 905 | G3 | low | The waiting card and the approver card stack with different widths and right edges. | own card rows (CM-044) |
| VS-174 | Approval cards | 904 | G6 | low | The approver card shows the new value ("to Studio B") but not the old one. Save review shows Was and Now. | card body |
| VS-175 | Approval cards | 904 | K9, K10 | low | Deny and Approve are small buttons in a nowrap row; Approve is green. | `sode-approvals__actions` (CS-27) |
| VS-176 | Settings, save bar | 906, 907 | G1 | medium | The three-line save bar covers the second row of My user buttons. | VS-088 |

## Patterns

1. **Chips and swatches were never built to O1/O2.** Every builder takes the kit pill or the kit small button, so chips differ in radius, rim, height and fill, and swatches come in five sizes. Explains VS-001 to VS-004, VS-013, VS-015, VS-025, VS-033, VS-051, VS-070, VS-072, VS-102, VS-115 (CS-01 to CS-14, CM-004 to CM-013).
2. **Identity and state colors in the wrong place.** Role fills on chips, purple on a chosen card, accent on the current router, yellow for a Protect and for a down router, green as a filled success panel. Explains VS-012, VS-016, VS-025, VS-029, VS-034, VS-043, VS-050, VS-057, VS-067, VS-103 to VS-105, VS-168 (CS-04, CS-15 to CS-17, CM-040, CM-043).
3. **One thing, several layouts in Settings.** Preferences in three layouts, sub-headings in four styles, counts left or right, help above, beside or below, band and section with the same name. Explains VS-075, VS-078, VS-081, VS-083, VS-084, VS-085, VS-121, VS-127, VS-151, VS-152 (CS-47, markup variety).
4. **Button roles chosen per caller.** The main action is amber, green or default; Remove is ghost or default; Clear History has no guard look. Explains VS-097, VS-110, VS-128, VS-147, VS-155, VS-156, VS-162 (CS-46).
5. **Disabled, empty and waiting states with no reason.** Faint rimless buttons and plain "None" text, no `bl-empty`, no hint. Explains VS-020 to VS-023, VS-047, VS-066, VS-108, VS-123, VS-131, VS-134, VS-148, VS-158, VS-164, VS-172 (CS-32, CM-021).
6. **Overlays and sticky parts that cover content.** Result lists with no rim and no clip, the save bar over fields, Last chips over labels. Explains VS-024, VS-086, VS-088, VS-140, VS-143, VS-169, VS-170, VS-176 (CM-019, CM-056).
7. **Dialog chrome varies.** Accent frame or thin rim, seven widths, footers left or right, heights that jump between tabs. Explains VS-032, VS-041, VS-056, VS-150, VS-154, VS-163 (CS-33, CS-34, CM-036).
8. **Numbers and words.** Slashed zeros in prose, capitalised terms mid-sentence, two words for one state. Explains VS-027, VS-028, VS-065, VS-089, VS-093, VS-095, VS-107, VS-142, VS-151, VS-171 (CS-30, CM-026).
9. **Outage views lose information.** The header status vanishes, one "lost" mark for two routers, an uptime bar that contradicts its numbers. Explains VS-060 to VS-064, VS-067 (CM-001, CM-030, CM-060).
10. **Native controls inside a kit app.** Spinner number fields, datetime inputs, a switch used as a check box. Explains VS-071, VS-114, VS-159.

## Counts

High: 22. Medium: 68. Low: 86. Total: 176.
