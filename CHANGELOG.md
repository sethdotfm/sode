# Changelog

Newest first. Each release also has notes on [GitHub](https://github.com/sethdotfm/sode/releases). Give it a section for each release when you bump `Version` (see README, Releasing); `TestVersionNoted` checks the heading. Pending entries sit in `changelog.d/` until a release folds them in.

## Beta 2.0.0

Sode 2 controls several routers from one page and takes routes across them through tie lines. It adds Roles, Rights for each router, Grid panels, the Palette, a fuller Communication Log, AI assistants and an offline manual. It starts with a fresh setup and reads no 1.x files.

Nobody has tested Sode 2 with the openGear bridge yet.

**Upgrading from 1.x**

- Setup starts over. Sode 2 does not read or convert the settings, users, presets, panels or History of 1.x.
- Before you start, write down your router address, levels, users and presets. Make a copy of `/data`.
- Rename the changed environment variables in compose files and scripts, since Sode 2 does not read the old names. The list is under Breaking changes.
- Optional: set `SODE_SETUP_CODE` (or `-setup-code`) before the first start. The setup wizard then asks for that code. Without it, the first browser that opens Sode can run setup.
- On the first start, Sode moves every 1.x file into `/data/v1/` and deletes none of them. If `v1/` is there, Sode uses `v1-2` and up.
- The move takes the config, sign-ins, API keys, panels, artwork, icons, History, the Communication Log and the uptime record. The server log names the directory.
- Sode then opens the setup wizard. An empty `config.yaml`, or one with only comments, opens it too.
- Export files and `config.yaml` files of 1.x do not import into Sode 2.
- Make the users, presets and panels again, and sign in again on every browser. Pair each panel device again, and make new API keys.
- The first time that a browser opens Sode 2, it forgets its 1.x settings, filter sets and presets.
- Give each user a PIN before you turn on a page lock. While a page lock is on, a user without a PIN cannot set their first one. An Administrator sets it in Manage users.
- `config.yaml` starts with `format: 2`. Do not remove that line. Without it, Sode stops and tells you to add it, or takes a file with 1.x settings for a 1.x install.
- To go back to 1.8, stop Sode, put your copy of `/data` back and start the 1.8 image. 1.8 does not start with a `config.yaml` of Sode 2.
- An older Sode does not know the new event file of the Communication Log. If it starts on the log files of Sode 2, it sets `sent.jsonl` aside as `.bad-<time>` and starts a new log.

**Breaking changes**

- Environment: `SODE_SENTLOG` is now `SODE_COMMLOG`, `SODE_SENTLOG_MB` is now `SODE_COMMLOG_MB` and `SODE_NAME_REFRESH_S` is now `SODE_NAME_REREAD_S`. `SODE_PIN_MAX_TRIES` is gone.
- Simulator: `SIM_PANEL_SECONDS`, `SIM_PANEL_DST` and `SIM_PANEL_SILENT` are now `SIM_EXTERNAL_SECONDS`, `SIM_EXTERNAL_DST` and `SIM_EXTERNAL_SILENT`. `SIM_FOLLOWS` is now `SIM_EXTERNAL_FOLLOW`.
- Command line: `-reset-pin` is gone. `-make-administrator "NAME"` makes a named user an Administrator and asks for a new PIN on the terminal.
- Advanced Settings PIN: it is gone, with its lock after wrong PINs. Roles decide who can change what.
- Sign-in: PIN only sign-in and the separate username are gone. Every sign-in asks for a name, then the PIN.
- Branding: the header text and the border color are gone. The header, the page title and the app name are Sode.
- Share links (`#share=` and `?f=`) are gone. Item links and Send a copy take their place.
- Preset pins are gone. The Presets strip shows your first nine presets, in your order.
- Config: router settings are in a `routers` list, where `router` is `address`, `routerName` is `title` and `levelWireOffset` is `levelOffset`. `tallyResyncSeconds` is `routeRereadSeconds`.
- Config: `deviceDefaults` is now `browserDefaults`, `routerShow` is `statusLabel` and `nameRefreshSeconds` is `nameRereadSeconds`. A user has a `role` in place of `trusted`.
- Config: `pinMaxTries`, `signInMode`, `settingsPin`, `username`, `brandText` and `brandBorder` are gone.
- Config: `maxUserKeys` and `maxClientKeys` are gone. The limits are 50 keys for a user and 200 for an API client.
- Config: Sode refuses a stored PIN hash with fewer than 100,000 or more than 5,000,000 rounds, and the config does not load.
- Config: each stored source or destination names its router. Sode refuses a `config.yaml` that holds one with no router, and skips a panel or template that does.
- Panels: `public` is now a reserved short name, since `/panels/public` is the public directory.
- Panels: a new panel is Public at first, so it opens with no sign-in. 1.8 started with Session mode. Settings > Access > Panels changes this. Secured access uses Session mode and turns Public panels off.
- Panels: the key of a panel reads only its own panel, and only the icons and Default artwork that this panel shows.
- Panels: Escape does not end Kiosk mode. Remove `kiosk=1` from the address, or turn off Kiosk mode in the panel editor.
- Health: `/api/health` has a `state` and a `routers` list in place of `router`, `targetAddress` and `err`. It answers 200 only when every router is up. A monitor that reads `router` must now read `state`.
- Health: `/healthz` only says that Sode answers, with `{"server":"up"}`.
- Health: `GET /api/v1/status` and its stream frames have the same `state` and `routers` list. The top-level `router`, `routerUp`, `error`, `address` and `err` are gone.
- API: the API is always on, and the *API enabled* switch is gone.
- API: a user's key acts with the Role of the user as it is now, but never above Trusted user. A change that needs an Administrator gets 403 `administrator_only`.
- API: Sode refuses a panel whose `settings.mode` is not `take`, `takeOnly` or `instant`.
- API: with two or more routers, a request must name its router. Without one it gets 400 `router_needed`, and a router that Sode does not know gets 404 `unknown_router`.
- API: Rights, `clientRights`, `fixedDests` and the lists of a Grid panel take a source or destination only as a reference, such as `{"n": 4}`. A bare number gets 400 `bad_request`.
- API: Rights `levels` and the levels of a panel are a map by router UID, such as `{"<router uid>": [1, 2]}`. A request can still send a plain list for one router.
- API: a take with two sources for one destination level gets 409 `conflict`, and Sode sends nothing. This includes the Redo of a Group that holds two such sources.
- API: a take of 6 or more routes now reads its routes first. `checkSkipped` is true only when the router did not answer that read in time.
- API: `PUT /api/v1/panels/{id}` with an old `rev` answers 409 `conflict`. A body with no `rev` replaces the panel as before.
- API: a keyless POST must send `Content-Type: application/json`.
- API: a session key needs a fresh PIN for a new panel key, a setup link or an export with PIN hashes. Else it gets 403 `recheck`.
- API: History, the Communication Log and the API give "a browser" in place of a browser address. Only an Administrator sees the address, in Sode.
- API: an External that disconnects a destination is now in History, with `src` -1.
- Import and export: `POST /api/yaml` is gone. `POST /api/import` answers an import plan, and `POST /api/import/apply` applies it. The backup of `config.yaml` alone is gone.
- WebSocket: `batch` is now `take`, `recent` is `entry`, `refreshNames` is `rereadNames` and `protect` is `protected`. The hello gives names, tally, status and levels in a `routers` list.
- WebSocket: `sent`, `sentAdd` and `sentPage` are now `log`, `logAdd` and `logPage`. `userUnlock` and `userUnlockResult` are `userSignIn` and `userSignInResult`. The messages `unlock` and `lock` are gone.
- WebSocket: the hello field `recent` is now `history`, and `pinSet` is gone. `protectClearAll` takes `routers`.
- Communication Log: the `why` values `refreshNames` and `userUnlock` are now `rereadNames` and `userSignIn`. The `rightsEdit`, `clientEdit` and `noAutoLockEdit` rows are now in the Settings saves row.
- Communication Log: the CSV column `for` is now `reason`. Download full log and Download filtered rows replace Download CSV.

**New: setup**

- A setup wizard makes the first Administrator, connects the router and sets who can use Sode. Nothing is saved until Finish.
- `SODE_*` variables fill the fields of the wizard. The router step tries the address and shows how many sources and destinations it found.
- An Access preset (Open, Standard or Secured access) sets the locks, the Guest role and the keyless API in one step. `SODE_ACCESS_PRESET` picks one, and Settings can apply it later.
- The wizard can restore a Back up everything file. Settings > Server > Run setup again opens the Router and Access steps with your values.
- `SODE_ALLOWED_HOSTS` (or `-allowed-hosts`) makes Sode answer only to the host names that you list. The health checks stay open.

**New: routers**

- Sode connects to one router or more. Each has its own link, names, levels, level numbering, Default levels, fire mode, Protects and uptime.
- Each router has a prefix of one or two letters. Type `B12` or `B.12` for number 12 on router B, or `B cam` to search its names. Sode hides the prefix with one router.
- A number with no prefix goes to the router that the box shows. A button under the box changes that router.
- One router that is down does not stop takes on the others. The page names the destinations that you cannot patch now.
- Settings > Routers adds, removes and orders the routers. Before you remove one, Sode lists what the removal breaks.
- Sode tries a new router address before you save it. A change to one router stops takes in progress only on that router.
- Presets, filter sets, panels and Rights keep the name of each source and destination beside its number. Sode updates the name when the router renames it.
- An item is Broken when its number, level or router is gone, and Name moved when its name is now at a different number. A Broken preset still sends the parts that exist.
- Swap changes an old number to a new one in every preset, filter set and panel that uses it. Each user can swap in their own items.
- Sode keeps the names of each router on disk, so they show directly after a restart, also with the router offline.
- A source or destination that the router no longer has leaves the lists after two full name reads that agree.
- API: `GET /api/v1/routers` lists the routers. History entries and tally rows name their router.

**New: tie lines**

- A tie line is a cable from a destination on one router to a source on another. An Administrator adds them in Settings > Routers > Tie lines.
- Add next saves a tie line and fills the next number at each end and the next name. If a next number does not exist or has a tie line, its box stays blank and the form says why.
- Sode suggests a tie line when both ends have the same name, and uses none until an Administrator accepts it. Accept or dismiss one, the ones you select, or all of a group.
- A take across routers opens the Tie line picker. For each path, it shows what the tie line carries now and which other destinations will change.
- The take then asks for a Confirm of its own. If a tie line changes while the picker is open, the picker updates and the lockout starts again.
- That Confirm shows first what the take changes besides its routes. It says when a router has no connection, and Take is then off.
- A preset that stores its tie lines opens the Confirm at once when each one can be used. Sode asks only about a tie line that is Protected, Reserved or gone.
- Before it sends anything, Sode checks the Protects on each step. If a tie line changed before the take reached the router, Sode sends nothing.
- Other route uses a cable that is not in Sode, for one take. An Administrator can save it as a tie line.
- A source that comes through a tie line shows as "A.1 CAM 1 Via TIE 3" in the boxes, History and the Grid.
- Such a take is one Group in History. If a later step fails, Put back gives the tie line its earlier source.
- Undo puts back the destination. The Confirm also offers to put the tie line back, if it still carries what the take set.
- A preset can hold a route across routers. Its take always opens the picker.
- The Use tie lines right is on by default, but Standard and Secured access turn it off for Guests. A panel uses tie lines only when tie lines are Reserved for it.
- API: `POST /api/v1/takes` takes `ties`, and `POST /api/v1/takes/plan` lists the paths and sends nothing. `GET /api/v1/tielines` lists the tie lines, and `/history/{id}/putback` puts one back.

**New: main page and Confirm**

- One Take sends the patch boxes and the staged routes, with one Confirm.
- Every Confirm shows one table: each destination, its levels, the source it has now and the source it will get. What Sode leaves out comes first, with the reason.
- An open Confirm follows the router. If a name, a source, a Protect or your Rights change, the table changes. The letter changes too, and the lockout starts again.
- When each destination becomes protected while a Confirm is open, Take goes off and the Confirm says why.
- Sode refuses a route when one of its levels is protected. The Confirm now shows that route as left out on all its levels, with who protects it.
- Ctrl+e, or the Grid button beside the boxes, opens a Grid popup of every source and destination in your Rights. Stage routes there one at a time, as a Diagonal or as a Drawn line.
- Staged routes stay in a list under the boxes after the popup closes. A reload or the Lock drops them.
- The Destination box takes a list or a range, such as `11-13`, `Rec 1-4` or `MV 1-4 PIP 1-2`.
- After `+`, the Destination box empties and the match list stays open for the next destination.
- Ctrl+Z goes one take further back with each press. Ctrl+Shift+Z redoes them.
- Last and Next stay after a reload and are the same in every tab of the browser.
- Ctrl-click a destination in History or in a match list to add it.
- When the router renames a picked source or destination, the boxes and the Confirm show the new name. A pick that the router no longer has leaves the boxes, with a note.
- When no router has more than one level, the Levels box does not show.
- The Palette (Ctrl+Shift+P, or `>` in an empty box) finds actions, presets, panels, settings and manual pages. Alt+P pins a row.
- Alt+Shift+H goes Home from every page, and Alt+Shift+K starts Keyboard mode.
- Hide History, in Settings > This browser, shows only the boxes and the presets.
- A press never moves a button or a field on the page. A second press in the same place does nothing for 0.4 seconds after a button asks you to confirm.

**New: phone**

- The matches, the field and Next stay in view while you type, also at Scale 150 on a small phone. Presets, History and the buttons at the top hide while a field has the focus.
- What a destination has now shows directly over the boxes, with Protect beside it. The source and the destination stay over the level picks, and the picks are wider.
- Go is off, with the reason in words and its help beside it, when the destination is protected or its router is down.
- Undo is in the History head and undoes your newest take from this browser. A row that comes in does not change what it undoes.
- A tap on a History row opens its actions. Rows are shorter, and the filters are behind the Filters button.
- More presets show, with larger buttons. Your name at the top has Lock and Sign out, and a guest gets Sign in there.
- The result of a take moves no button. A failed take, a lost link and a History that is not saved each show in one line while you type.
- Each Take needs a slide, also a take through tie lines and one from the Grid popup.
- The Grid popup has Clear and Take in a bar under the grid. The Tie line picker shows its steps one under the other, with long names whole.
- The dialogs and the sign-in pad fit the screen over the keyboard, also on a small phone with a large Scale.

**New: History**

- History keeps at most 128 MB, which is more than 400,000 entries. Over the limit, the oldest half goes, and the Communication Log says how many entries. `SODE_HISTORY_MB` changes the limit.
- If Sode cannot write the History file, takes still work. The page says "History is not saved" and Sode tries again every 10 seconds.
- A route that Sode did not send says "not sent" and why. Before, it said "no answer".
- Quick changes to one destination show as one row, from any browser, panel or API client. The time between them is 30 seconds, and each person can change it.
- A take that a later undo put back shows Undone. A Failed take shows Resolved after its Retry works.
- New rows wait while you point at a button of a row, or while you have a row open on a phone, for up to five seconds. When rows move, the buttons in those rows do nothing for a moment. Thus a press cannot undo the wrong row.
- The Confirm of an Undo says whose change it is when it is not yours.
- A Failed row is red. A click on its badge takes the red off the row.
- The menu of a row has Redo and Save as preset.
- A click on the level grid of a row, or on one under Before, puts its levels in the Levels box. The grids under Before have the size of the row's grid.
- With two or more routers, you pick the router for the numbers in a filter set. Name terms match on every router.

**New: presets**

- The Presets dialog (Ctrl+G) replaces the popup and the editor. It shows the list, the selected preset, and what each destination has now and will get.
- The strip above History shows your first nine presets, and Alt+1 to Alt+9 open their Confirm. Drag a preset in the dialog to change the order.
- Save as preset saves the routes that a Take would send. It is in the Grid popup, in the menu of a History row and beside Go on the phone.
- A new preset starts on Me when you are signed in, and Duplicate makes your own copy.
- Blank levels in a preset use the Default levels of the router, on panels and over the API too.
- A preset can hold two or more rows for one destination, and levels up to 256.
- One preset can hold at most 10,000 level numbers over all its routes. Leave the levels blank to take more.
- Fewer destinations fit in all presets together, since each one now keeps its names. The limit is still 48 KiB.

**New: Protects**

- Sode can set and free a Protect on a destination, with a Confirm and a History entry. First give Sode a device number in Settings > Routers.
- Each Protect shows who holds it: you, another Sode user, or another system with its device number. Sode also shows Router locks, which it cannot free.
- Trusted users and Administrators can protect. To free the Protect of a different user, you need an Administrator or an Approval.
- Settings > Routers > Protects lists all of them, and can free the ones that Sode set. The Palette and the Grid popup can protect many destinations in one step.
- API: `POST` and `DELETE /api/v1/protected/{dst}`, with the new `protect` scope.

**New: panels**

- A Grid panel shows sources across the top and destinations down the side. Press a crosspoint to stage a route, or stage many as a Diagonal or a Drawn line.
- The source names of the Grid start at the top, so the numbers are in one row.
- A Grid panel has Find and Filter, pinned items, a Kiosk mode and touch control on a phone. It is made for large routers, and was tested with 2500 sources and 750 destinations.
- A Grid panel shows only the items inside the Rights of the viewer. Its Mode is Instant, Stage + Take, or Stage + Take + Confirm.
- The panel editor makes both types. Its Live Editor (it was Test it live) runs the panel in the editor, and takes there change the router.
- `/panels/public` lists every Public panel as a tile and needs no sign-in. Hide from public directory leaves one out.
- A panel can have an Undo cell. It stages the undo of the last take from that panel page, and needs an Instance name.
- Current Source, Panel Name, Instance Name, Page Name and Info cells can have a color of their own.
- Panels show a route change at once, on every router. A take that failed stays marked with the reason until the next press.
- A panel page that loses Sode says so and connects again by itself. It also notices a server that stops with no answer.
- In Instant mode, a press waits for the take before it, for 5 seconds at most.
- Two people can edit one panel. The editor joins their changes, and asks when both changed the same part.
- If a panel does not save, Sode tries one more time. If that also fails, the button says Retry save.
- A Trusted user can reload an open panel page from the Panels page.
- An Assign gives a new key only to the first page with that instance name, at an address that the panel allows.
- A Public panel has 50 places of its own in the list of open pages, and one Public key names at most 4 instances.
- Chips on the Panels page show Kiosk mode, Full screen, Instant and more. Press a chip to filter the list.
- The result of a take on a Buttons panel shows for 5 seconds.
- On a phone, a wide Buttons panel scrolls sideways, and Clear and Take stay on the screen.
- Any user who can edit a panel can make it act as its own API client, within their own Rights.
- A change of a panel's allowed networks ends the open streams from an address outside the new list.
- One user can save 50 of the 200 panel templates.

**New: users and Rights**

- Each user has a Role. A Standard user patches, a Trusted user also changes what Everyone shares, and an Administrator changes routers, users, locks and the server.
- Guest role sets what a person who is not signed in can do.
- Rights limit sources, destinations and levels for each router. A user with limited sources gets no sources on a router that you add later, until you allow them. The same is true for destinations.
- With hidden Rights, the API also leaves names outside those Rights out of panels and templates.
- Critical changes ask an Administrator for their PIN again. That holds for one minute on that page.
- If your Role is too low, ask for an Approval. A person with the Role types their PIN beside you, or answers a card in their own browser within 2 minutes.
- Step in lets a user work as themselves in one tab of a different person's browser. It ends with Step out, a Lock, a reload or 5 idle minutes.
- Ctrl+Shift+L signs out after a Confirm, in every tab that shares the sign-in.
- An API session key does not answer while its user is under the Lock.
- The page locks also apply to user keys, downloads and exports.
- A key, setup link or sign-in that ended stays ended after a restart.
- Waits after wrong PINs are for each name, so one person does not slow down the others.
- A user who gets a new PIN or is removed is signed out on every open page at once.
- A user can have no PIN and sign in with only their name. Such a user cannot open a locked page or make API keys.
- Sode always keeps one Administrator with a PIN. If nobody knows it, use `-make-administrator`.
- A rename of a user keeps their sign-ins, keys and panels. A removed user's panels need a new owner.
- Send a copy sends a preset, filter set or panel to other users. It waits in their Inbox for 30 days.
- An Item link opens one preset or panel on the same Sode, with a QR code.

**New: settings**

- Settings has five topics: Preferences, Look and feel, Routers, Access and Server. One Save covers all of them, Manage users too.
- Search settings finds a name of two or more words also when you type it as one word or with a typing error, such as "tieline" or "tiel". Each result shows its full place.
- On the phone, Settings shows only This browser and My user, and most panel actions need a computer.
- Re-read router names waits for each router, then says how many names changed.
- The review before a save shows each change, its old value, and whom the save interrupts. It also offers a backup.
- Sode saves the parts that your Role allows and keeps the others on the page. If a different person changed the same setting, you see their value.
- The page uses the Belay Lab UI kit, with new fonts, colors and controls. Red is a failure or an action that you cannot undo, amber is Take or an unsaved change, and a healthy state has no color.
- Scale (100 to 150%) and Density (1 to 3) set the size of the page and of its controls, on panels too.
- Pages keep their controls on the screen in a window 320 px wide at Scale 150.
- Pages open faster, since the browser keeps the files of Sode until Sode changes. Their parts do not move while a page loads.
- A button that is off says why in its tip.
- Role colors set one color each for sources, destinations, presets and Take, on every page. Level colors now apply everywhere that a level shows.
- Scroll bars are large and always show.
- Export & Import makes one zip of what you pick, and Back up everything puts it all in one file. History, the logs and API keys are not in it.
- An import shows a review first. Add changes and adds items, Replace empties each picked category first, and both match names to the routers here.
- An export says which images it leaves out, and an import names each item that it could not write.
- Include PINs is on by default and puts the PIN hashes in the export. Keep such a file private.
- Each signed-in user can export and import their own profile, presets and filter sets. That file can be 8 MiB.
- Copy this browser to My user moves or copies the choices, presets and filter sets of a browser into your profile.
- Without `SODE_CONFIG`, the main page shows a Not saved banner, since a restart then loses every change.

**New: logs, status and files**

- The Communication Log keeps event rows, such as sign-ins, keys, saves and exports, for 365 days and up to 64 MB. Router messages have their own file and no longer push them out.
- Only an Administrator sees browser addresses in the Communication Log, History and Protects. All others see "a browser" or "a guest in Sode".
- Only an Administrator sees the addresses of open panel pages. To other users, a page with no name shows as "browser" and ten characters.
- Each settings save has a row with the old and the new values. A PIN shows only as "changed".
- New rows cover exports, refused takes with their destinations, failed sign-ins with the user, auto-locks, panel changes and artwork.
- After 20 refused sign-ins from one address in a minute, one row counts the rest.
- Each router has its own uptime graph, which says how much of its time has a record.
- The log address keeps your filters and range, so a saved link opens the same view.
- Download full log gives a zip with every row and the uptime record.
- The Router status opens a list with the state, the error and the uptime of each router. The Lost link banner says which link is down.
- Sode does not start when it cannot read one of its data files, for example because of wrong permissions. The log names the file, and Sode changes nothing.
- Sode keeps a damaged data file with `.damaged-` and the time in its name, and starts with an empty one. A damaged `keys-ended.json` stops the start.
- Sode keeps the settings before the last save (`config.yaml.prev`) and before each new release (`config.yaml.before-<version>`).
- Sode keeps settings that it does not know, so you can go back between releases of Sode 2.
- Only the user that runs Sode can read the History and log files (mode 0600).
- When you stop Sode, it waits up to 6 seconds for takes and saves in progress.
- If a save that removes a user or a router stops in the middle, the next start completes it.

**New: API and assistants**

- An AI assistant, such as Claude, can work with Sode through MCP at `/api/v1/mcp`. Make an assistant key in My API keys.
- An assistant acts as you, within your Rights. At the start it can find names, read routes and History, and make or change panels.
- An assistant can take only if you ticked Takes on its key and an Administrator turned on Assistant takes. It is off by default.
- An assistant can never set or free a Protect, delete a panel, or open an existing panel to more people.
- An AI badge in History and the Communication Log marks what an assistant did.
- Each signed-in user can make their own API clients, within their own Rights. A user can have 50 keys and an API client 200.
- An Administrator picks the scopes of the keyless API. A call with no key gets the Guest Rights, never the Guest role.
- API reads send an `ETag`, and a repeat with `If-None-Match` gets 304.
- The API contract now has every field of Rights. The API guide names every error code and answer field.

**New: manual and help**

- Sode has a manual at `/manual/`, with pictures and a search. It needs no internet connection and no sign-in. An LLM wrote this first draft.
- F1 opens the manual at the topic of the open dialog or the part with the focus, on every page but a panel.
- The manual has the compose file, the filter terms, the proxy settings and the main server variables, for a room with no internet.
- Settings sections, dialogs, the setup wizard, the Lock and `/log` have links to their part of the manual.
- The reference in `docs/reference.md` has a table of every variable, config key and data file.
- Messages such as Lost link and Not saved have a How to fix this link.
- Sode loads no fonts from the internet. A page that a device opened before also opens while Sode is down, on HTTPS or localhost.

**Fixed**

- One bad line in the History file no longer hides all older History.
- Numbers of History entries no longer start again at 0 after Clear History, so an old number never means a new entry.
- A take that ends while settings are saved or a page opens no longer goes missing from the History list.
- When two people take the same source to one destination at the same moment, History no longer shows an extra External.
- Sode refuses a take with two sources for one destination level. Before, it reported both as connected.
- A `/data` disk that does not answer for a time no longer stops takes.
- Sode limits open WebSocket connections to 256 for each address and 4096 in all.
- Sode reads the router's Protect messages in the byte order of the Ultrix, so a change shows at once on every level.
- Sode refuses a router message that is cut off or has a number past 65535.
- The letter of a Confirm works on a keyboard layout with no Latin letters.
- Tab moves through the table and the buttons of a Confirm, and a screen reader reads the question and the letter.
- Enter directly after the last digit of a PIN no longer sends the PIN two times.
- A save for This browser says "Not saved" when the storage of the browser is full or blocked.
- On a panel, a slow read of the names no longer shows the page as Offline.
- On a panel page, Save of the Instance name no longer moves the cells, so a double press on Save cannot take.
- An artwork upload, a new owner or a user rename no longer makes open panel pages load again.
- A panel page that was under the Lock for hours no longer sends all its waiting keepalives at the sign-in.
- A Push that stops part way says where it stopped and which panels it changed.
- Delete in the Templates dialog asks for a second press, and a double press on Restore restores one time.
- If a panel file does not load, the panel keeps its API client and keys.
- In the panel editor, the pointer can move diagonally from a menu item to its flyout.
- The uptime record loses no rows after a failed write.
- A take with an undo tag that does not restore its entry is no longer recorded as an Undo.
- The Next chip no longer opens and closes again and again under a still pointer.
- A held Esc closes only the Confirm and keeps the patch boxes.
- Save in the Filters dialog stays off while a term has an error, so you do not lose the term.
- A mistyped page address shows a Sode page with a link to Sode.
- On the phone, the Confirm sheet closes when the Lock goes up, and Esc closes it too.
- Sode builds with Go 1.27.5, which has security fixes for its HTTP and JSON code.

## Beta 1.8.3

- **Sode Panels.** A panel is a grid of large touch cells that patches the router through `/api/v1`. A cell views a destination, stages a source, takes a preset, clears the plan, shows the Current Destination, or is the Take cell. Panels run in Take mode or Instant mode, can drop multi-destination, can require a hold or a double press on Take, and refuse a route outside their Rights, a Protected destination or a pair with no common level before Take arms. Each destination shows its Result as an icon, with optional text. The viewed destination and the staged routes stay until a press, a take or Clear ends them. A panel can set a title bar, font size, light or dark theme, per-cell captions, levels and artwork, keep the screen awake. A panel opens at `/panels/<id>`.
- **Acts as.** A Session mode panel acts as the signed-in user through a session key that ends with the session. A Trusted user can instead make a panel act as its own API client, capped at the creator's Rights (only the Advanced Settings PIN widens it). The client and its keys go with the panel. The panel's link carries the key in the URL fragment, so no request line or proxy log sees it. Secure mode swaps a one-hour, single-use setup link for a key stored in the browser. Rotate and Revoke each ask for a confirm, and an optional list of allowed networks (up to 16 CIDR entries) limits where the key works.
- **Panels page and sharing.** `/panels` lists your panels and those shared with you, with a mini grid, owner, how it acts and an online dot. Launch, Edit, Save a copy (for a use-only panel) and a two-press Delete are one click away. Share sets Only me, Named users or Everyone, and for a panel that acts as an API client adds a Link with key tab with Copy link, a QR code and a Regular or Kiosk choice for the link. A Trusted user sees and edits every panel.
- **Panel editor** at `/panels/editor`. Select squares, then use the menu beside them to set a type, merge or unmerge, and fill from one Find across Sources, Destinations and Presets that respects Rights and Visibility. Six fill orders, a corner grip that extends numbering, Test it live, and a sidebar with Panel, Cell and Access tabs. A click in the sidebar puts the menu away without losing the selection, and Find's flyout stays inside the window. Cells carry two icon slots: Icon A is a vendored icon (the cell kind icons first) or an upload, Icon B is a digit 0 to 16 or a letter, drawn beside it. Hide text shows in the editor square.
- **Fixed destination.** A panel can hold a list of up to 16 destinations it always patches to, with no Destination cell to press first. A Source press stages a route to each of them, a Preset press stages only its routes to them (and is refused, naming the Preset, when it has none), and a refusal on any one refuses the whole press. In the editor's Panel tab a picker with Find's search, Rights and Visibility adds and removes them; while the list is not empty, Destination cells are set aside (stored, not drawn, back when the list empties), Destination is greyed in Type and Find, and Stage several Destinations is disabled with a note. `settings.fixedDests` over the API; a Push keeps each panel's own list and a template keeps it only with Store with Destinations.
- **Both.** A panel's Acts as has a third choice: with a key in its link or stored on the device it acts as its own API client; opened without one it runs as the signed-in user. `acts: both` over the API.
- **Public panels.** A Trusted user can make a panel Public: its plain URL opens it with no sign-in, PIN or key in the link, and it acts as its own API client within the creator's Rights. The page gets a 15-minute key from `POST /api/v1/panels/{id}/public`, held in memory on both ends, and asks again when it ends. Each address may ask 128 times a minute. Any other panel, an unknown id, and a Public panel asked from outside its allowed networks all answer `{"public": false}`. The panel page lock shows no PIN pad on a Public panel, and the idle letter Lock still works. Leaving Public or deleting the panel ends every key it handed out. `acts: public` over the API.
- **Ask for an instance name.** A panel setting, on by default. Turned off, a page never asks for a device name, and an unnamed instance goes by its address in monitoring and the Communication Log. While it is on, a keepalive or instance stream with no device name is still refused. `settings.askInstanceName` over the API.
- **Templates, Push and checkpoints.** A Template saves a layout (optionally its settings and contents) for Me or Everyone. Everyone needs a Trusted user or the Advanced Settings PIN. Push copies a panel's saved layout to your other panels, keeping each one's name, id and sharing, after saving a Checkpoint of each. A Checkpoint set holds one layout per panel in a group, so one Push gives each panel its own. Open panels pick up a saved edit or a Push with a countdown banner: Snooze 60 s keeps it up and applies when its bar runs out, Apply now applies at once, and in a kiosk the banner and the status line sit at the bottom of the viewport so the grid never moves.
- **Monitoring.** Each open panel page is an instance with a device name and sends a keepalive every 15 seconds. A panel is online while any instance is. Watchers get a toast, a badge and a browser notification when the last instance goes quiet for more than 45 seconds, and again when it returns. History shows panel takes as "Seth (Panel p-1a2b3c4d)".
- **API.** New `panels` and `panelsmanage` scopes and routes under `/api/v1/panels`, `/api/v1/panel-templates` and `/api/v1/panel-sets`, all in `openapi.yaml`. Panel client keys allow 64 streams and a rate limit that scales with the live instances. Renaming or removing a user updates panel owners and sharing.
- **Ended keys.** A key that worked and was then ended (revoked, rotated, its session ended, its owner removed or their PIN changed) now answers 401 `key_revoked` instead of `invalid_key`, and an expired one stays `key_expired`. Both are final, and neither counts toward the ten failed keys per address, so a forgotten tab or tablet still sending an old key no longer makes every page at its address wait. Sode's pages stop calling when their key ends and wait out `Retry-After` after a 429. A signed-in browser holds one session key per tab, up to 16, so tabs no longer end each other's.
- **Auto-lock on the server.** Sode now keeps an idle clock for each signed-in session and raises the held Lock when it passes the auto-lock minutes, even with every tab closed, so a browser that comes back meets the PIN pad. It covers every page. One gap: a Session mode panel's session key still answers the API under the Lock, though the panel page drops it. Open pages send an `activity` message about every 30 seconds while someone is using them, any tab on the session keeps it awake, and a change to the minutes applies at once (0 turns it off). Nobody is signed out, users marked No auto-lock are skipped, and a restart starts every clock over.
- **Assign and Rename.** On `/panels` a Trusted user sends a running panel page to another panel with Assign to. The page switches at once with no prompt: to a panel that acts as an API client it gets a new key over its stream, never in a REST answer, and to one that acts as a user it shows its own sign-in. Rename gives a running page a new device name, and its header and address follow. A name another instance holds is refused with a free one suggested.
- **Keyless instances.** A panel page with no working key, or whose key ended, announces itself by its device name or its address, so a Trusted user can see it on `/panels` and Assign it. The announcement grants nothing and answers the same for a panel that does not exist.
- **Panel key in browser storage.** A keyed link drops `#key=` from the address once the page stores the key in the browser under the address's panel id or short name, so a reload runs on the stored key. Where storage does not work the key stays in the address.
- **Icon library.** One install-wide set of PNG and SVG icons, kept in `icons.yaml` and `icons/` beside the config. Choose icon's Uploaded section lists it, and a cell stores `lib:<id>`. Adding, renaming and deleting need a Trusted user or the Advanced Settings PIN. Files put in `icons/drop-in/` are added at start and on Rescan, and a skipped file is reported in the status line and the Communication Log. An SVG icon draws in the cell's text colour.
- **Default artwork.** A Source, Destination or Everyone preset can carry Icon A, Icon B and Hide text that every cell showing it uses when the cell sets none of its own. One shared set in `artdefaults.yaml`, changed from the Cell tab by a Trusted user or with the Advanced Settings PIN. Open panels pick up a change through the update banner. `/api/v1/default-artwork` over the API.
- **Artwork tool.** The editor's smart menu has an Artwork item below Find: one Icon A for every selected cell, Icon B counting on in Find's fill order, or Clear artwork, with a preview first.
- **Artwork limits.** An uploaded image is at most 2 MB and 1024 by 1024 pixels; the editor shrinks a larger PNG or JPEG before sending it. The 40-file cap per panel is gone and a panel holds 64 MB of artwork in all. Push and Copy bring across what fits and the status line counts the images left out. Artwork stored before the limits still loads and serves.
- **Panel Pages, stored.** A panel file now holds `pages`, an ordered list of up to 16 Pages that share its size, each with an id that never changes, an optional name of up to 40 characters and an enabled switch. A panel saved before this loads as one Page and its next save writes only `pages`; Sode does not write `cells` as well, so an older Sode opens such a panel as an empty grid instead of half of it. Push, Copy, templates, Checkpoint sets and restores carry every Page with its id, and a resize drops cells that no longer fit on every Page. Over the API a panel and a template carry `pages`, and a body with only `cells` changes Page 1; a panel or template body may be up to 4 MB.
- **Pages on the panel page.** Go to Page cells open a chosen Page, kept by its id so a move or rename never changes the target, and draw greyed when that Page is disabled or deleted. Next Page and Previous Page skip disabled Pages and go round at the ends unless Wrap between Pages (Panel tab, `settings.wrapPages`) is off. Page Name and Info cells show the Page's number and name, and Info also the panel and instance names. The last enabled Page cannot be turned off, in the editor or over the API.
- **Pages in the editor.** A Pages bar left of the grid adds, renames, turns on and off, reorders, deletes (with a Confirm that counts the Go to Page cells leading there) and copies a Page onto another with Copy to. Up to four Pages open side by side. Test it live runs the Page being edited.
- **Grid commands.** Select all, Copy, Cut and Paste of cells (within a panel, across Pages and between panels, where uploaded images and Go to Page targets are dropped with a note), and Undo and Redo of grid edits. A paste that runs past the edge asks Clip or Wrap; Wrap goes on to the later empty enabled Pages. A pasted block is checked field by field and refused whole if any cell is malformed.
- **Editor and page polish.** Changing Authentication mode shows what the switch does to the client and its keys, and one that makes or ends the client, or makes the panel Public, waits for a Confirm. The toolbar's name has a Rename button. Turning off Automatically enter fullscreen now keeps the page out of fullscreen unless Enforce landscape orientation needs it. An Open now instance's checkbox reads Notify on disconnect. The Lock bar floats over the panel page's header row.
- **Stream frames name their topic.** `/api/v1/stream` change frames now carry `topic`, so a client reading 1.8.0 frames sees a new field.
- **Review fixes before the candidate.** A setup link for a Both panel now trades for a key. A refused panel save (a taken short name) no longer ends the panel's API client and keys first, and a save no longer loses artwork, an owner rename or Rev written meanwhile. A held instance stream ends when its key ends, so an Assign never sends a key down a stream whose key is gone, and leaving Public ends its keys after the save. A Public key's panel reads name no user. In Instant mode a refused press sends nothing. A Session mode take with no session key is refused at once instead of waiting for the next sign-in. A refused network no longer makes the panel page forget its stored key. Share saves from the stored panel, so it cannot undo an edit saved meanwhile. The editor asks before Back or Forward leaves unsaved changes. Checkpoint sets follow a user rename.
- **Patchbay 2.2.0** adds the `--pb-view`, `--pb-view-idle` and `--pb-current-idle` tokens for panel state colours. `docs/agents/panels.md` and `docs/panels-design.md` cover how panels are built.

## Beta 1.8.0

- **An authenticated API** under `/api/v1`, off until an administrator turns on *API enabled* (Settings, advanced). Other apps can read names, tally, Protected destinations, presets, History, status and, with the log scope, the Communication Log. They can fire a take by routes or by a preset, and Undo, Redo or Retry a History entry. A take request waits and returns a Result per route with the History entry ids, and has a worst case of about 35 seconds, so a proxy that cuts at 60 seconds needs a longer read timeout for `/api/v1`. An optional `Idempotency-Key` header makes a retry return the first answer. A take of 6 or more routes skips the Before check and says so with `checkSkipped`. `GET /api/v1/history/groups/last` returns the latest Group so a caller can undo each entry. Undo, Redo and Retry work on one entry at a time in v1. Sode serves the contract at `/api/v1/openapi.yaml`, and [docs/api.md](docs/api.md) is the guide.
- **API keys and API clients.** A key is shown once and only its hash is kept (`keys.json` beside the config). It has a key name such as "Panel 21", an optional expiry and a last used time, and History and the Communication Log show the actor as "PanelsBot (Panel 43)". A user's key acts as that user and ends when their PIN changes or they are renamed or removed. A key of an API client carries the client's own rights and scopes and ignores user PINs. Revoking a key, its expiry or removing its owner now also closes any `/api/v1/stream` open on it, with the reason in the Communication Log. Users make their own keys under Settings > My user > *My API keys* with their own PIN, with a copy button and a QR code. Administrators add API clients and their keys, see every key and revoke any with the Advanced Settings PIN. New messages `keyCreate`, `keyRevoke`, `keyListOwn`, `keyListAll`, `keyCreateFor`, `keyRevokeAny`, `keyRevokeAll` and `apiSettings`.
- **Rights and visibility.** Each user, each API client and Guest has allowlists of sources, destinations, levels and presets (an unset list means everything, so an old file changes nothing) and a visibility, read-only or hidden. A take with any route outside the rights is refused whole before anything is sent, with no History entry: a browser gets a failed Result per route, the API a 403 `outside_rights`. Undo checks the destination and level but not the Before source. Hidden removes out-of-rights routes from what an API caller sees, and applies to API callers only (ADR 0004). A signed-in browser gets its own rights in a new `myRights` message, never in the hello, and greys out what it cannot take.
- **Manage users is one dialog** with Users, API clients and Rights tabs and one Save. Each user row has *Edit user rights*. Guest has its own rights and API scopes, which start at names, tally, protected destinations and status. *Guest API*, the rate limit, the take cap and *Log API reads* are API settings.
- **No auto-lock**: an administrator can mark a user on the Rights tab, such as a wall browser's, to be skipped by the idle auto-lock. The Lock button still works. It is a flag per user and is not the old exempt flag.
- **Require HTTPS** under Settings > Proxy refuses every request but `/healthz` and `/api/health` unless a trusted proxy says it arrived over HTTPS, and sends a short HSTS. It will not save with no trusted proxies, or from a request that did not arrive securely. `sode -reset-https` turns it off from the console (ADR 0005).
- **Communication Log** gets an `api` kind, on by default in the filter. It has every API command and refusal, key created, revoked or expired, rights and client edits, stream connects and disconnects, the API and Require HTTPS switches, and failed keys (one row per address per minute with a count). No key, key hash or PIN is written.
- **Review fixes.** *Import* of a server configuration refuses turning on Require HTTPS from a request that did not arrive securely, and writes the same `api` rows as the saves it replaces. At startup, a user's keys end when their PIN changed in the config file while Sode was down (`keys.json` records a one-way fingerprint of the PIN hash; keys from an older file are kept and stamped at the first start). `GET /api/v1/status` and the stream's `status` topic give the router address and error text only to a caller with the `log` scope; everyone else gets an `error` flag.
- **Docs**: [docs/api.md](docs/api.md) is new, and the reference, the notes for agents and the glossary cover keys, rights and the API. ADRs 0002 to 0005 record why a take request is its own Confirm, user keys die with the PIN, hidden is API-only and Require HTTPS trusts the proxy header.

## Beta 1.7.0

- **Sign-in mode switches both ways**: in Manage users, *Fill empty usernames* sets each empty username to the Name without spaces (numbered on a clash, case ignored, never over a typed one), so an existing install switches to Username and PIN in one save. Switching back to PIN only is allowed. It needs a new PIN for every user in the same save, because Sode can't tell whether saved PINs match. The server refuses the save, naming the users, when a user has no new PIN or two users typed the same one, and Manage users marks each row and blocks the save until every user has a different new PIN. Nothing new is stored and PIN hashing is unchanged.
- **Settings search takes Ctrl+J/K**: with the search box focused and results showing, Ctrl+J/K (⌘J/K on a Mac) move the highlighted result like in the other search lists. With no results, or focus elsewhere, they still step between sections. The shortcuts list has a Settings entry.
- **External, not External change**: the History badge and filter read *External*, and GLOSSARY.md retires "external change". Nothing persisted or sent changed.
- **Settings reordered, search hit more obvious**: the order is This browser, My user, Global defaults, Router & matrix (Router and Matrix merged), Takes, Router names, Level colors, Branding, Access, Users, History, Proxy, Export & import, Server backup. *Me* is *My user*, *Sode Networking* is *Proxy*, and the contents tab for the names section reads *Router names*. A found setting now pulses blue (three times, once the scroll ends) instead of sitting in the accent outline.
- **Settings opens with the cursor in the search box**, not in *Re-read every (s)*.
- **Ctrl+J/K in Settings no longer waits on the scroll animation**: each press jumps straight to the next section, so repeated presses walk one section each.
- **Settings search finds Fire mode**: typing "fire", "sequential" or "native" now lists the Fire mode setting.
- **Tabs of one sign-in no longer share a Lock after a resume**: when a PIN resume ends a tab token that only carried the Lock, each tab keeps its own session, so locking or signing out in one tab no longer locks or signs out the others. Sign-in mode saves treat an empty `signInMode` as "keep the current mode", as before.
- **Cleanup, no behavior change**: Settings saves decode over a copy of the live config, connections on one token share one session struct, `lock.js` is renamed and its idle sharing moved to `idleshare.js`, the This browser section moved out of `settings.js`, the filter and preset editors take a target object (`editortargets.js`), and the Go tests can shorten take timers.

## Beta 1.6.0

- **One vocabulary across the UI, docs and code** (GLOSSARY.md). No behavior changed in this part, only words. The renames you will notice:
  - *Recent* is *History* everywhere (the bar, the keyboard mode, *Clear History*, *Hidden destinations in History*). A folder of takes is a *Group*.
  - Changes from a panel or Companion are *External changes* (the filter reads *External changes*, not *Other panels*), and a change that seems to follow another is an *External follow*, no longer "automation".
  - *This device* is *This browser*, and the personal section is *Me*, no longer *Your account*.
  - *Settings PIN* is *Advanced Settings PIN* in the UI, the lock help, the log lines and `-reset-pin`. Settings the PIN guards are marked *(advanced)*, and shared settings say a Trusted user may change them.
  - *Log in* and *Log out* are *Sign in* and *Sign out*. The PIN button on a locked page reads *Enter*, not *Unlock*, and *Lock after idle* reads *Auto-lock after idle*.
  - The sent log is the *Communication Log*.
  - A batch of takes is one *take* (or a *Group* in History), and a pending take is a *plan*.
  - A saved *salvo* is a *Preset*. *Router salvo* names only the router's own group send (*Router salvo group*, and the Communication Log's *Router salvo stage* and *Router salvo go*).
  - The connection banners read *Lost link: Server link down* and *Lost link: Router link down*.
  - *Refresh names* is *Re-read names* (*Re-read now*, *Re-read every (s)*), and *Wire level offset* is *Level offset*.
  - Config keys, `localStorage` keys, wire message types and `SODE_*` and `SIM_*` env keep their names, so existing files, compose files and browsers carry on. `docs/persisted-names.md` lists each kept name.
- **Behind it**: `TestRetiredWordsCoverGlossary` and the vocabulary scans now enforce every retired word in docs, UI text and web identifiers, with no pending list left. Go and web identifiers say Route and take as the glossary defines them.
- **Sign-in mode screens**: Manage users has a *Sign-in mode* box (*PIN only* or *Username and PIN*) and, in Username and PIN mode, a *Username* column beside each Name. In that mode the sign-in screen asks for a username above the PIN pad and sends nothing until both are given. The Lock of a signed-in user still asks for the PIN only. PIN only mode looks exactly as before.
- **Auto-lock covers every signed-in user**: after the set idle minutes, persistent users and tab sign-ins get the Lock like everyone else, and stay signed in. Their PIN resumes the session with nothing lost, also after a reload or reconnect. With nobody signed in it is still the letter Lock.
- **The Lock keeps a signed-in user signed in and the server holds it**: Ctrl+L, the chip's lock button and Lock in Settings raise the Lock without ending the session. A reload or reconnect shows the PIN pad again, the server refuses takes, name re-reads, history clearing and log reads from that session until the same user's PIN resumes it, and another user's PIN does not (it counts as a wrong try). Other tabs of the session lock and resume together. **Sign out** on the Lock ends the session and revokes its tokens (new message `userSignOut`; `userLock` now only locks). The locked flag is saved with the session token in `tokens.json`. With nobody signed in, the Lock is still the page-only letter. This reverses #198, where locking signed the user out.
- **A Lock held for a user who is not persistent survives a reload too**: the Lock hands that tab a token (new `tab` flag on the `session` message) that only carries the held Lock, never a sign-in under a PIN lock, and it dies when the PIN resumes the session.
- **Idle is per browser**: activity in any tab of a browser resets the auto-lock timer of all its tabs, so a background tab no longer locks the session while you work in another.
- **Manage users says what a rename does**: renaming a saved user shows that they are signed out everywhere. Their Profile and PIN stay.
- **The Profile dialog says a Profile is not private**: trusted users and the Advanced Settings PIN can see and edit every Profile.
- **Last chip is per browser**: a browser that has made no take has no Last chip, and Ctrl+S/D/F and the Next chip and keys do nothing until it makes one. The fallback to the newest Sode take in History is gone, so a fresh browser never fills a box with someone else's take.
- **Fixes after rc.3**: auto-lock no longer swaps a held Lock for the letter Lock; a held Lock that ends without its PIN (sign out here or elsewhere, user removed, PIN changed) drops to the letter Lock; the held pad and chip name whose Lock it is; Username and PIN fills in the last username after a sign-in that remembers; the username box matches the pad's width and the idle prompt line is gone; the Lost link banner sits above the Lock, menus and dialogs; the Profile dialog lists Presets before Filter sets and the page no longer scrolls behind an open dialog; removing a saved user warns, then asks for the Advanced Settings PIN; Ctrl+L help reads *Lock the screen*.
- **Cleanup before rc.3**, no new features: middle dots are gone from the UI. The log's Why cell, the log's one-slot note, *not pinned* in Presets and the Filters button count are spaced apart instead, and page titles, option labels and summaries use plain wording (*Text (my default)*, *100% up, 0 drops*, *ACK in 12 ms*). Behind that, code comments are cut to context only, `web/` is formatted with Prettier, `filters.js` and `desktop.js` are split into smaller modules (`filtereditor.js`, `searchbox.js`, `desktoprecent.js`, `desktopkeys.js`), presets and filter sets share one scoped save and delete, both layouts share the Recent row wording (`recentrows.js`), and the server has one config commit and one WebSocket dispatch table (the policy table). A format and lint hook (`.claude/hooks/lint.sh`) runs on edits.
- **Review fixes before rc.2**: one prompt for a settings PIN needed mid-session (the popup asks and then retries Manage users, the config file, clearing history and refused saves; a trusted user's Settings no longer collapses to the PIN prompt after a refusal, and clearing history reports only when the server did it); result banners no longer pile up, close in both layouts together, and a failure that resolves now times out; the lock screen keeps the foot in the page flow (no overlap on a short screen), one Log out button for both locks and a long site name refits when the layout changes; the pick bar is placed by the phone layout (and follows a layout switch); Settings search finds View Logs again; browse lists scroll to the chosen row; the composer's bottom padding follows the real keyboard; code moved out of `plans.js`, `settings.js`, `desktop.js` and `index.html` into `banner.js`, `settingstoc.js`, `settingspin.js`, `about.js`, `shortcuts.js`.
- **Phone fixes**: *Your account* is its own section after This device (which has tighter fields on a phone); the lock screen scales a long site name to fit, sits in the visible height (dvh, plus the safe area) so its foot buttons aren't behind the address bar, and keeps *Log out* (now also for a logged-in user's lock) at the bottom beside *Log in as…*; no double-tap zoom on the PIN pad or anywhere else on the phone; no empty band above the keyboard in the composer; the "Logged in as" chip no longer sits over the page on a phone (it shows under a lock screen only; the name is in Settings); Redo (and Retry for failed takes) is a swipe: drag a Recent row or folder right to show it, left still shows Undo; the buttons in the rows are gone; Settings on a phone is a list of sections, each a page of its own (Back returns to the list, then leaves; search and failing fields open their section); every text field, select and text area is at least 16px on the phone, so iOS no longer zooms in on focus and stays zoomed; opening or leaving Settings (or entering its PIN) no longer puts the cursor in a box on a phone, which raised the keyboard; choosing takes for a preset: the bar is a row of the phone view instead of covering the patch summary, a picked row keeps a solid background (the swipe-undo button showed through it), and the composer waits while choosing from Recent.
- *Manage users* without the settings PIN asks for it in a popup (pinprompt.js) instead of opening an empty editor, and a refusal inside the dialog asks again the same way; Settings no longer flips to its locked layout for it. The fire mode reads *Sequential*.
- **Locking while logged in needs the PIN** (#198): with a user logged in and no PIN lock on, the lock button, Ctrl+L, *Lock the screen* and the idle lock end the session and show the PIN pad (no Cancel, but a *Log out* button); the letter hand lock is only for pages nobody is logged in on. Also: the *Report a bug* tooltip opens upward, *My profile* has no ellipsis, the example hex has its swatch inside the code block and the name-refresh *s* suffix is gone.
- **Settings polish, round 4**: the Profile dialog is wider with tiles (*User defaults* beside Filter sets and Presets), bordered rows, no intro line and *Add preset* / *Add filter set*; long section names wrap in the section list; subtitles sit under their headings; *Refreshed …* is its own box beside *Refresh now*; a tooltip on *Report a bug*; space under the account name; the *my default* buttons lost their tooltips.
- **Settings polish, round 3**: sections renamed (*Global defaults*, *Router Source & Destination Names*, *Sode Networking*) and *Branding* moved below Matrix; the server backup is its own *Server Backup* section (*Include Secrets*, Export / Import without ellipses); the Advanced PIN fields sit behind a *Change Advanced PIN* button; Page locks and the idle time share a row; View Logs moved to the bottom row beside the centred version; the global filter-sets list is gone from History (Recent → Filters edits them); most hints removed or reworded, a Seconds suffix on the name refresh, a swatch beside the example hex, side-by-side *Save as my default* / *Clear my default*, one-line config path, *Edit Profile* and *Manage users* buttons.
- **Settings polish, round 2**: This device options read the same logged in or out (*Everyone's default (…)*, *My default (…)*, tagged *· everyone's default*), *Browser language* shows what it gives (12- or 24-hour), the account name is large with the user's name in the accent, *Lock the screen* sits at the row's right end, *Import & Export*, no rule over This device, and the locked prompt is a PIN box with the hint as its placeholder, an *Open* button and a same-width *Forgot PIN?*; View Logs moved to the Exit row and the version is centred there.
- **Settings polish** (annotations on #197): Ctrl+J/K (⌘J/K on a Mac) step through the sections; On/Off preferences read Yes/No; *Searching history respects filters*, *Stacked filters behavior*, *Next match behavior*; the theme, account and lock-screen hints are gone; Lock sits beside Log in under a rule, with a lock icon; the locked prompt is *Advanced Settings* with Unlock on the PIN's row and a small *Forgot PIN?* under it; *View Logs* and the GitHub link carry icons.
- **Result banners dismiss themselves** (annotations on #197): a success closes after *Success banner closes after (s)* (Settings → Takes, `resultDismissSeconds`, default 8, 0 keeps it) with a bar running down; every banner has a close button, and failures stay until closed. Focusing an empty (or confirmed) Source or Destination box no longer opens the whole list: a small *Show all sources* / *Show all destinations* button sits under it instead (also when a search finds nothing), and ↓ or ↑ opens the list too. That list shows no cursor until ↓ is pressed, since Enter does not take its first row.
- **User profiles** (#161): a third scope, *Me*, beside Everyone and This browser, for This device settings, filter sets and presets, kept on the server so they follow a user to any browser. Order: this browser, then Me, then Everyone. *Set as my default* per setting. The user edits their own (*My profile…*); trusted users and the settings PIN can see and edit any (a *Profile…* button per user). A profile is capped at 48 KiB. New messages `profile`, `profileSave`, `profileGet`.
- **Locks and auto-lock** moved from the Users dialog into **Settings → Access**, saved by the main Save and changed only with the settings PIN. A Settings save that leaves them out keeps them.
- **Log in without a lock** (#187): with users but no locks, Settings → This device has *Log in*, kept for the tab. A guest gets this browser's and everyone's settings; a previous user's cached settings are no longer applied to a guest.
- **Share links, export and import** (#169): *Share* on a preset or filter set makes a `#share=` link (a URL fragment, so it never reaches the proxy; old `?f=` links still open); *Settings → Export & import* writes and reads a YAML file. Everything opens a review sheet (Importing → Current, Replace / Keep both / Skip). Exports carry names beside numbers so they can move between studios. New stateless `POST /api/yaml` converter.
- **Server configuration export / import** (Settings → Access, settings PIN only): download `config.yaml` (PINs left out unless *Include PINs (private backup)* is ticked) and restore it from a file. Without PINs, users keep their current PIN by name; a new user in the file needs a PIN and is refused otherwise. New messages `configExport`, `configImportBegin`, `configImport`.
- **My profile is a full editor**: all eight preferences, plus Add / Edit / Remove for filter sets and presets, using the normal editors aimed at that profile.
- Dialogs close when you click outside them and a dialog opened from another opens in front. Manage users has Name and PIN headers; Settings search is focused after the PIN unlocks; the hand lock screen has *Log in as…* and *Log out* at the bottom; fixed a wrong "must be a whole number" error on save and old errors now clear.
- Review fixes: one backdrop close in Filters (a profile draft no longer leaks into your own filter), the config import waits for an acknowledgement before sending the file, config export re-checks the settings PIN, quick preference changes in My profile accumulate, Manage users rows align.
- Design tweaks: the lock chip (even padding, square lock button, open/closed lock icon, slides in at the border's rate), Settings fixed bottom-left on desktop, the Presets bar laid out like Recent with a *Show all* chip, Edit and Filters styled like Settings, a divider above Recent, and the Recent bar and search always shown (*No history yet* when empty).
- Choose-takes bar is an accent bar with a large title, clears the lock chip and lights up rows under the pointer; the Settings save bar sits in front of fields scrolling under it; the lock chip's button no longer takes hover while it slides in and out.
- Small labels above every text box and select in the Filters dialog and the preset editor (name, Save for, PIN, the share link, and each take's Source, Destinations and Levels).
- The Filters dialog is laid out like the preset editor (picker, then name, Save for, Save, Save as…, Share, Delete, with the share link under the note) and a saved filter set can move scope with Save for too.
- Filters rename like presets: the Filters dialog has an editable name box and Save writes a new name with the rest (the Rename button is gone). The choose-takes bar says "Include follows" and "select", and the lock chip no longer shows as a grey box over it.
- Lock chip: the lock button and the closed-lock icon cross-fade with the lock screen instead of snapping, and the chip has no background while a lock screen is up.
- Lock chip: on unlock its background no longer fades in as a grey box under the lock button; it returns when the lock screen is gone.
- Presets: a saved preset can change scope (*Save for* is no longer fixed; Save copies it to the new scope, then removes it from the old one, with the settings PIN for Everyone unless trusted). *Fill from Recent…* puts Recent into a pick mode: tick takes or folders (optionally with their follows, which are likely router automation), then Add. The Show all chip has a rule after it, the popup's Close sits on the right, and *Copy link* turns green and says *Copied* in place.

- **Preset keys and order**: Option/Alt+1–9 fire the first nine pinned presets (hold Option/Alt to see ⌥1–9 on the chips), Alt+Shift+1–9 fill the patch boxes from one without taking (like Shift+click), and in the Presets popup Alt+P pins or unpins and Alt+↑/↓ or drag reorder the pins. The order is kept in the user's profile (`pinOrder`), else per browser. The popup lists pinned first, has no Share or Pin-for-everyone (both are in the editor) and links to the editor ("Preset Editor"; the editor links back with "Preset Organizer").
- **Add from Patch Boxes…** in the preset editor: build each take in the normal boxes and press Add (Enter) until Done, beside *Add from Recent…*; the editor's rows show their labels once and blank rows are ignored.
- **Source and Destination lists** open on focus with every item, the chosen one highlighted (Enter/Tab take a row only once you've picked or moved); the count and keys line is under the list.
- **Keyboard mode**: Ctrl+J/K (⌘J/K on a Mac) move like j/k; the shortcuts dialog is in sections.
- **Recent and Presets bars**: the titles have their own row; the filter boxes and the filter sets share one row, always side by side; sets and presets stay on one row with the first chip (All, Show all) pinned and the rest scrolling; preset chips are taller than filter chips; Sode tooltips on the chips and on Undo, Redo and Retry; the Filters button is accent-washed when filters are on and Clear stays, greyed out; the bottom-left shortcut tip is gone.
- **Windows and Linux**: letting go of a bare Alt no longer focuses the browser's menu bar while presets show, and Alt+1–9 no longer reaches the browser (unverified on a real Windows browser).
- **Phone**: the lock chip has no lock button and is hidden when it has no name; the lock screen's site name wraps.
- **Next** keeps going (#195): press Ctrl+Shift+S/D again and the source moves on again (Cam 2, Cam 3, …) and the destinations add the following group, for as long as the boxes still hold the last Next. The Next chips show the step the key would take.
- Fuzzy **Next** falls back to the next number when no higher name matches (#196).
- Internal: `keys.js` (`chord`, held Shift/Alt flags) and `presetkeys.js` (page-level preset keys), pin order in one place, a descriptor per pick mode, the match list's footer as its own element. Two flaky tests fixed.
- Review fixes: Filters *Save* now closes once a set for Everyone or Me has really been saved, and Cancel no longer rolls back a write that landed; Alt+N in the Presets popup fires once; Alt+1–9 waits while a pick bar is open; moving through a source or destination list with the arrows and pressing Enter, Tab or + takes the row; the open list is kept when names update; the full list is drawn a window at a time; Shift-fill leaves out what no longer exists (and never falls back to default levels); a failed pin reorder is put back and reported; the server keeps pin-order keys as the browser wrote them.
- **Sign-in mode, server side**: new `signInMode` setting, `pin` (default, and what a file without it loads as) or `username`. In Username and PIN mode a user has a `username`, separate from the name History shows and unique ignoring case, two users may share a PIN, and `userUnlock` takes `user` next to `pin`. PIN only works as before. The mode is saved with the users, so it needs the Advanced Settings PIN, and switching to Username and PIN keeps users, PINs and Profiles. That switch is one-way for now: the server refuses to go back to PIN only. `lockState` carries `mode`, and `usersListResult` carries each `username` and `signInMode`; no username goes out before the PIN is entered. The sign-in screens and the Manage users fields come next.

## Beta 1.5.0

- **Presets** (#152, renamed from "salvos" in #162): saved multi-source/multi-destination takes as buttons above Recent, per browser or for everyone (Settings PIN). Ctrl+G / ⌘G opens a searchable popup; pinning, an editor, and one history folder per fire.
- **Native fire mode** (#154): *Settings → Takes → Fire confirms of several takes* can send a multi-take confirm as one SW-P-08 group salvo (commands 120/121), about 4 ms apart on the Ultrix instead of ~16 ms. Falls back to one after another if the router doesn't acknowledge. New `fireMode` and `salvoGroup` settings.
- **Users and the lock screen** (#151, #158, #159): trusted users and persistent sessions, per-user PINs, auto-lock, a lock chip, Ctrl+L, and a lock screen that works without a PIN (churning-letter unlock). Sessions can be revoked and signed out everywhere.
- **Redo** (#153): Redo (or Retry for a failed take) beside Undo on every row and folder; `r` in keyboard mode.
- **Settings search**, and the **Grid** feature removed (#150).
- Fuzzy **Next** steps through letters as well as digits ("Prmpt A" → "Prmpt B") (#149).
- Small UI tweaks (#157), lock chip as plain text (#164), number stepper down arrow visible (#166), Presets popup keeps focus (#155, #156).
- **Native fire** now stages level 17 and numbers past 1023 too, with the extended stage command (248/250), so every take of a confirm can ride one group salvo (#154). Not yet seen live through Sode.
- **Users** moved out of the Settings page into their own dialog (Settings keeps a summary and a *Manage users…* button) and the layout is simpler (#165, #168).
- The lock button's tooltip no longer runs off the screen (#167).
- Security and sessions (found in review): a right user PIN no longer resets the shared wrong-PIN count (it is forgotten after an hour without a wrong one); a persistent user's session is renewed each time it is used or its page is still open, instead of expiring 90 days after login; the lock pad follows a PIN-length change at once; another browser's settings save can no longer wipe a valid session token.
- The user directory (names, PIN lengths, trusted and never-log-out flags) is no longer sent to every browser in the hello. A locked page learns only the PIN lengths in use; an unlocked page gets the names (for "by Ana" in history); the Users editor asks for its list with the settings PIN.
- **Trusted users** now also need the settings PIN to change the matrix, levels, level offset, name settings, fire mode and salvo group (and still the router, trusted proxies and PIN attempt limit).
- Docs: this changelog (#147) and an AI disclosure in the README (#121).
- **Releases**: versions are now `MAJOR.MINOR.PATCH` (this one is 1.5.0). Pushing a `-rc.N` tag builds a signed release candidate (`rc` image tag); a manual *promote* run turns it into the release without rebuilding. `latest` and `X.Y` only ever move forward and only by a promotion; every push to `main` publishes an unsigned `edge` image. Settings shows the build's short commit. See RELEASING.md.

**Upgrading:** an existing `config.yaml` loads as is: a `salvos:` list is read as `presets:` and written under the new name on the next save, and Grid settings are still ignored. Old history lines, and presets a browser saved under the old `sode-salvos` keys, load as before. Pull and restart with the same `/data` volume.

## Beta 1.4.1

Upgrades the vendored Patchbay design system from v1 to v2.1.0 (#146).

- UI scaling uses the root font size (125%, phone 100%) instead of `zoom`; sizes are rem.
- Built-in Patchbay tooltips, green `ok` buttons, code/kbd styling and phone layout replace local copies.
- Theme switching crossfades with a View Transition.
- Numbers stay in Plex Sans; hex and code use Plex Mono.

## Beta 1.4

Next chips for patching a run in order.

- A **Next** chip beside **Last** in each patch box; Ctrl+Shift+S / Ctrl+Shift+D fill Source and Destination with the last take's numbers moved on by one, every destination shifted together. Levels aren't carried.
- Settings → This device → **Next means**: the next number (default) or the next match of the name's text in router order.

Existing `config.yaml` loads as is (`nextMode` defaults to `number`).

## Beta 1.3.1 (includes 1.3)

Monitoring, a fuller /log, and stackable filter sets. Beta 1.3 was never published as a release of its own: 1.3.1 is 1.3 with a fixed flaky test and a faster image build, no code changes in Sode.

- `GET /api/health` for uptime monitors: 200 only while the router is up, else 503 (#140).
- /log: event rows, ACK times and a Router uptime graph kept 400 days (#139); Load older keeps reading until it finds shown rows (#141).
- WebSocket heartbeat every 5 s; a silent connection is dropped and a patch into a stale one is refused with "Not sent" (#142). Proxies must keep `/ws` open while idle for 15 s+.
- Filter-set chips in Recent toggle and stack; Settings → This device sets all-must-match or any (#131).
- Sources in a row's Before panel are buttons that use the source (#138).

The image now sets `SODE_UPTIME=/data/uptime.jsonl`; without the image's env or a `/data` mount, set it yourself or the uptime graph stays in memory.

## Beta 1.2

- Esc enters keyboard mode even with no history (#120); Tab follows Destination-first mode (#125).
- Protected destinations read "Protected by N" (#130); the lost-link banner is fixed across the top (#119).
- Levels box keeps its width for any level count (#135); /log message kinds are chips (#132).
- Logo text and an optional colour border per instance (#126), favicon (#127), GitHub and bug-report links in Settings (#123).
- Installable as an app (web app manifest and icons).

## Beta 1.1

First release published from CI: the ghcr image is multi-arch (linux/amd64 and linux/arm64) (#122).
