# Changelog

Newest first. Each release also has notes on [GitHub](https://github.com/sethdotfm/sode/releases). Give it a section for each release when you bump `Version` (see README, Releasing); `TestVersionNoted` checks the heading. Pending entries sit in `changelog.d/` until a release folds them in.

## Beta 2.0.0

Sode v2 connects to several routers, joins them with tie lines and adds Roles, Grid panels, the Palette and one Settings Save. It reads no v1 files.

The openGear bridge (issue #788) is not tested yet.

**Upgrading from 1.x**

- Sode v2 starts clean. It does not read or convert any v1 file.
- `config.yaml` now starts with `format: 2`. Sode v2 does not read a `config.yaml` without it, and Settings refuses to import a v1 configuration.
- On the first start, Sode moves every v1 file into `v1/` beside the config, which is `/data/v1/` in the image. If `v1/` exists, Sode uses `v1-2` and up.
- The move takes `config.yaml`, `tokens.json`, `keys.json`, the panels and their artwork, History and the Communication Log. The server log has one line that names the directory.
- After the move, Sode starts as a fresh install with the setup wizard. An empty `config.yaml`, or one with only comments, also starts a fresh install.
- Set up Sode again and sign in again on every browser. Make and pair each panel, panel API client and API key again. Browser defaults go back to their defaults.
- The first time a browser opens a v2 page, Sode deletes the v1 `sode-*` keys that the browser kept. An open page reloads itself when the server changes to a different build.
- Rename the changed environment variables in compose files and scripts before you start v2, since v2 does not read the old names. The list is under Breaking changes.
- Optional: `SODE_SETUP_CODE` (or `sode -setup-code`) makes the setup wizard ask for a code before it starts. Without it, setup stays open to the first browser.
- Optional: `SODE_ALLOWED_HOSTS` (or `sode -allowed-hosts`) makes Sode answer only these host names, which stops DNS rebinding. The health checks stay open.

**Breaking changes**

- Environment: `SODE_SENTLOG` is now `SODE_COMMLOG`, `SODE_SENTLOG_MB` is now `SODE_COMMLOG_MB` and `SODE_NAME_REFRESH_S` is now `SODE_NAME_REREAD_S`. `SODE_PIN_MAX_TRIES` is gone.
- Simulator: `SIM_PANEL_SECONDS`, `SIM_PANEL_DST` and `SIM_PANEL_SILENT` are now `SIM_EXTERNAL_SECONDS`, `SIM_EXTERNAL_DST` and `SIM_EXTERNAL_SILENT`. `SIM_FOLLOWS` is now `SIM_EXTERNAL_FOLLOW`.
- Command line: `-reset-pin` is gone. `-make-administrator "NAME"` makes a named user an Administrator with a new PIN, which it asks for on the terminal without an echo.
- Config: the router settings are in a `routers` list. `deviceDefaults` is now `browserDefaults`, and `statusLabel` is at the top level. `pinMaxTries`, `signInMode` and `settingsPin` are gone, and Sode drops a `settingsPin` line at start.
- Config: a stored source or destination must name its router. Sode refuses a `config.yaml` that holds one with no router, and skips such a panel, template, checkpoint, Checkpoint set or Default artwork entry.
- WebSocket: `batch` is now `take`, `recent` is now `entry`, `refreshNames` is now `rereadNames`, and `protect` is now `protected`. The hello field `recent` is now `history`.
- WebSocket: `sent`, `sentAdd` and `sentPage` are now `log`, `logAdd` and `logPage`. `userUnlock` and `userUnlockResult` are now `userSignIn` and `userSignInResult`.
- WebSocket: the Settings key `nameRefreshSeconds` is now `nameRereadSeconds`. The messages `unlock` and `lock` and the hello field `pinSet` are gone. `protectClearAll` takes `routers`.
- Communication Log: the `why` values `refreshNames` and `userUnlock` are now `rereadNames` and `userSignIn`. The `rightsEdit`, `clientEdit` and `noAutoLockEdit` API rows are gone, and the Settings saves row holds those changes.
- Communication Log download: the CSV column `for` is now `reason`. Download full log and Download filtered rows replace Download CSV.
- Health: `/api/health` no longer has the top-level `router`, `targetAddress` and `err`. It answers 200 only when every router is up.
- Health: `GET /api/v1/status` and its stream frames no longer have the top-level `router`, `routerUp`, `error`, `address` and `err`. A monitor reads `state` and the `routers` list.
- Health: `/healthz` only says that Sode answers, with `{"server":"up"}`.
- API: Rights, `clientRights`, `fixedDests` and Grid panel edges take a source or destination only as a router reference, such as `{"n": 4}`. A bare number gets 400 `bad_request`.
- API: with two or more routers, a bare number in a take gets 400 `router_needed`. A read of names, tally, status or Protects without `router` gets it too.
- API: Rights `levels` and the level list of a panel are a map by Router UID, such as `{"<router uid>": [1, 2]}`. A request can still send a plain list for one router.
- API: the API is always on, and the *API enabled* switch is gone. A user's API key acts with the user's Role as it is now, never above Trusted user.
- API: a change that needs an Administrator gets `administrator_only` over the API. Sode refuses a panel whose `settings.mode` is not `take`, `takeOnly` or `instant`.
- API: `checkSkipped` on a take is now true only when the router did not answer the Before read in time. A take of 6 or more routes now reads its routes too.
- Import and export: `POST /api/yaml` is gone. `POST /api/import` now answers an import plan, and `POST /api/import/apply` applies it. The Server backup of `config.yaml` alone is gone.
- Share links are gone: `#share=`, the old `?f=` and the Share button in Filters. Item links replace them.
- Preset pins are gone: the Pinned checkbox and Pin or Unpin in the Presets popup. Sode does not move old pins to Bookmarks.
- The Advanced Settings PIN is gone, with its PIN screen. Roles decide every change.
- Lock after wrong PINs is gone. Wrong PINs never lock Sode until a restart.
- API: a keyless POST must send `Content-Type: application/json`. Sode refuses a keyless call that another site could send.
- API: some requests with a session key (`sode_ses.`) now get 403 `recheck`. They are a new panel key, a setup link and an Export with PIN hashes. The user must type their PIN again on the page first. A key for another user asks the PIN too. API client keys are not affected.
- API: a take whose routes put two sources on the upstream destination of one tie line gets 409 `conflict`, and Sode sends nothing.
- Config: Sode refuses a stored PIN hash with fewer than 100,000 or more than 5,000,000 rounds, and the config does not load.
- History ids no longer start again at 0 after Clear History, so an old id cannot act on a new entry.

**Several routers**

- Sode connects to every router in the settings, each with its own Router link, names, tally, Protects and uptime. Settings > Routers adds, removes and orders them.
- Each router has a hidden Router UID, a Router title and a Router prefix of one or two letters. The UID stays when the address changes, and the prefix is hidden with one router.
- Each router has its own Matrix, level count, level offset, Level numbering, Default levels, name length, name requests, fire mode, salvo group and number offset.
- Type the Router prefix before a number, with or without the dot (`B.12` or `B12`). That router's number comes before name matches. Every match, History row and preset shows the prefix.
- Each patch box shows its default router for a number with no prefix. This browser keeps it, and a new browser gets the Default router, the first router of the list.
- One router that is down makes Sode Degraded. A note names the destinations that you cannot patch now, and Take stays on for the other routers.
- The typed levels of a route belong to the router of its destination. On a router with one level, any typed level means the whole signal, and History says "All levels".
- Rights compare the router and the number of each source and destination. A right for source 5 on one router does not allow source 5 on another router.
- Undo, Redo, Last, History rows, banners and the Communication Log use the levels, Level numbering and names of the router of each entry.
- History entries and router Log rows carry `router` and `routerTitle`. `GET /api/v1/routers` lists each router's UID, prefix and title.
- Any `/api/v1` call can carry a `router` query parameter with the Router UID. Sode answers 404 `unknown_router` for a value that is not a Router UID.
- A change to the settings of one router cuts takes in flight only on that router. A new order reconnects no router.
- A change of a Router prefix, or of the Default router, reloads every open page.
- Server log lines about one router name it, for example `names: B Studio B: 200 sources, 120 destinations`.
- A patch box reads a router before a name: "B.cam", "B cam" and "Truck cam" search that router first. The match list and the router button name that router.
- Letters that start a Router prefix or Router title show that router as a hint row. Tab or a press puts its prefix in the box.
- With three or more routers, the router button opens a list of the routers. Slide to a router and release, or press the button and then a router.
- A removed router never passes its routes to the first router. Sode refuses a Redo, a preset, a take and a Protect of a removed router.
- Last remembers its router, so a change of the router order does not move it.
- History filters, quick search and the preset editor use the number offset and Level numbering of each router. The Grid popup shows the Protects of each router.
- An API stream about one router closes when that router is removed. With two or more routers, a history or status stream has no `numberOffset` in its hello.

**Tie lines**

- A tie line is a one-way cable from a destination on one router to a source on another router. An Administrator adds, edits and removes them in Settings > Routers > Tie lines.
- The Tie lines section is a table grouped by router pair, with a find box and a router filter. Each end has a find box that accepts a name or a number.
- Sode fills the Tie line name from the source name. Sode suggests a tie line where a destination has the same name as a source on another router.
- An Administrator accepts or dismisses each suggestion, and Sode shows at most 20. Sode does not use a suggestion that nobody accepted.
- A tie line whose end gets a new name shows Name moved and works on. Remove asks a Confirm under the row that names Everyone's presets that store it.
- A take across routers opens the Tie line picker. It is a wire map: a cable runs from the source through the chosen tie line of each step to the destination.
- The picker asks one question for each Hop that the routes of a take share. "Choose per destination" (D) gives each destination its own question.
- Each tie line shows Currently, what it will carry, the time since its last change and its Affected destinations. Has it, Free, a change count and a filled Best badge mark its state.
- J and K or the arrows choose a tie line, H and L or Tab move between steps, and Esc cancels. A tap on a wire chooses it.
- A take of tie routes ends on a tie confirm page with the churning letter. Back (Esc) opens the picker again and keeps your choices.
- The picker updates while it is open. If the chosen path changes, the lockout starts again and the changed row shows "Changed".
- A take can mix routes on one router and routes across routers. Each route across routers gets Clear this route, and the confirm says "via TIE 1" for it.
- A user with the Protect right can press P or the shield of a step. Sode then protects the upstream destination of that tie line after the take.
- The picker offers an Other route for this take only. If your Rights list destinations, the destination that you state must be in the list.
- Sode keeps an Other route in memory while its source is routed, and an Administrator can press Save as tie line. The API names `oneOff` and `oneOffs` stay.
- Sode sends the hops upstream first and sends a shared Hop one time. If a Hop fails, the hops after it do not go.
- Sode checks Protects on every Hop before it sends anything. A Protect or a Router lock on a Hop refuses that route.
- Sode locks the tie lines of a take until it ends. If a tie line moved before the take reached the router, Sode sends nothing and says which tie line changed.
- A take is one History Group with an Entry for each Hop. History shows one row for each destination, for example "CAM 1 Via TIE 3 → B MON 42".
- A tie take that fails after a Hop changed a tie line says so in History. Put back sends what the tie line carried before, while it still carries what the take set.
- Undo of a tie take puts back only the destination asked for. If a tie line still carries what the take set, the Undo confirm offers to put it back.
- Redo of a tie take opens the picker on the tie lines of the take, marked "Used last time". Retry sends only the hops that did not hold.
- The Destination box, History, the Grid popup and Grid panels show a source that tie lines feed as "A.1 CAM 1 Via TIE 3". A mixed chain shows its level pie.
- Sode records when each tie line last changed, on any level, and keeps the time on disk. "before" marks a change that Sode did not see when it occurred.
- A new right, Use tie lines, is on by default. Without it, a route across routers gets 403 `tie_lines_off`.
- A panel has a tie line setting, Off or Reserved. A Reserved panel always sends a route across routers on its own tie line, and one tie line has one panel only.
- A preset can hold a route across routers with its stored tie lines. A fire always opens the Tie line picker, and a deleted tie line makes the preset Broken.
- API: `POST /api/v1/takes` takes `ties` for a route across routers, with `expect` and `affected` for the stale check. Without `ties`, it answers 409 `tie_line_needed` or `no_path` with the ranked paths.
- API: `oneOffs`, `through` and `protect` on a tie line are new take fields. `POST /api/v1/takes/plan` gives the paths and takes nothing.
- API: `GET /api/v1/tielines` lists tie lines with `changed` and `before`. A tally row carries its `via` chain and `origin`, and an External notes the destinations it also changes in `also`.
- API: `POST /api/v1/history/{id}/putback` is new. A preset with tie lines answers 409 `tie_confirm_needed` until the caller sends `ties` with `expect`.
- Settings > Routers > Tie lines has a Hop weight (`tieHopWeight`, default 1), the cost of each Hop in the ranking.
- Put back now needs the Use tie lines right and Rights on the source and destination of the route.
- A panel with tie lines Off cannot send a route across routers with Retry or Redo.
- The Tie line picker counts more Affected destinations. It adds destinations fed by a second tie line from the same upstream destination, and other levels of the destination.
- Import moves tie line ends by name, as for presets, and marks an end Broken when its name is not at its number.

**Setup wizard**

- A fresh install opens a setup wizard: Style & User, Router, Access and Done. Nothing is saved until Finish, which signs you in as the first Administrator.
- Until Finish, Sode refuses takes, saves and API calls. `SODE_*` variables fill the wizard fields and do not write the config file.
- A field that a `SODE_*` variable filled says so. `SODE_FIRE_MODE`, `SODE_SALVO_GROUP` and the new `SODE_ACCESS_PRESET` fill their fields too.
- The Router step tries the address and shows the sources and destinations it found. Its Level numbering buttons show the real range, for example "0–16".
- The Access step puts Open access, Standard access and Secured access side by side. Each row says what a person who is not signed in can do.
- Restore from a backup brings back a Back up everything file on a fresh install in one step. Every router keeps its UID and its names.
- Only one browser runs setup. A second browser sees a wait page with Take control, and the first browser keeps its answers except the PIN.
- Settings > Server > Run setup again opens the steps with the current values. Finish puts only the changed fields in the form as unsaved changes.

**Settings**

- Settings is one page in five topics: Preferences, Look and feel, Routers, Access and Server. The sidebar is a tree, and search names the topic of each result.
- Global defaults is now Everyone's defaults, and Access is now Locks. Each section shows the Role that changes it as a badge.
- Settings has one Save with a Review. The Review shows each change with its old and new value, and a Critical change asks one PIN recheck.
- A save is partial. Sode saves the changes your Role allows, and the others stay on the page with the reason.
- If someone else saved a field after you opened Settings, the note shows their value. Exit with unsaved changes names each section that has them.
- Manage users and Settings > API save through the one Save. Each attribute of a user saves alone, so two people do not overwrite each other.
- The Review lists the Interruptions: the Public panels, keyless streams, sessions, keys and step-ins that the save ends. The Save button names them.
- Before a Critical save, the Review offers Download a backup. A change to the router connection asks Save and reconnect, and names each router that reconnects.
- Settings > Routers has a row of router chips and the settings of the selected router below. Each router has Router, Connection, Levels, Router names, Takes, Protects and Tie lines.
- Add router gives a new router the first free prefix. Remove router lists what it makes Broken, and Sode refuses to remove the last router.
- Drag a router chip, use Move up and Move down, or press Alt+Up and Alt+Down to change the order. The first router is the Default router.
- While you type a router address, Sode tries it before the save. Sode checks each router setting when you leave the field.
- Each router shows its link state in words: Connected, Connecting, Down or Never connected. Level numbering buttons show the real range, and the level chips name their color.
- Settings search finds a router setting one time for each router and names the router.
- Settings > Access > Locks holds Guest role, the page locks, Auto-lock and Wait after wrong PINs. Apply an access preset puts a preset's values in the form as unsaved changes.
- Settings > Access > Users has New user defaults. Settings > Access > Panels has Public panels allowed and the new-panel Authentication mode.
- Settings > Access > API sets the keyless scopes. The keyless API stays a switch, and keyless calls get Guest Rights, never Guest role.
- The page border color is now the Theme color, with a Custom choice and a color picker (`brandBorder` also takes `#rrggbb`). Lilac is new.
- Green, amber, pink, Sky and Slate are no longer offered, since they look like state or other colors. A saved one still works.
- A custom color near a state color shows a caution note. Each level color has a color picker button.
- Settings > This browser has a Palette character setting. "Stack quick changes to one destination" is now "Stack quick changes in History".
- On the phone, Settings shows only This browser and My user, with "Other settings need a computer".
- Without `SODE_CONFIG`, Settings shows a Not saved banner with a "How to fix this" button. The first user added must be an Administrator with a PIN.
- Re-read router names gives the result: how many names changed and how many the router has. A warning shows when the router does not answer.
- Settings keeps the scroll position when a dialog opens and closes. Settings labels are shorter, and key facts show as hints under their control.

**Users, Roles and locks**

- Every user has one Role: Administrator, Trusted user or Standard user. A Standard user patches within their Rights and keeps their own Profile and panels.
- A Trusted user also changes shared Settings, filter sets, presets, every Profile and panel, the Icon library and Default artwork. Administrator actions need an Administrator signed in on that browser.
- Guest role (Standard user or Trusted user) is the Role of a browser with nobody signed in. Guest Rights still limit what it routes.
- On a page whose page lock is off, a signed-in user gets the higher of their Role and the Guest role. Approvals and PIN rechecks use the user's own Role.
- Every sign-in asks for your name, then your PIN. The Name box finds a user as you type, and two users can have the same PIN.
- Each user has a hidden id. A rename keeps their sign-ins, API keys, panels, templates, Checkpoint sets and panel watches.
- Username is gone. A name has at most 24 characters and is unique ignoring case.
- An Administrator can make a User without a PIN, who signs in by picking their name. Such a user has no page lock, personal API keys or own API clients.
- PIN needed: a user with a Role but no PIN acts as a User without a PIN until they set one. Sode refuses a save that leaves a Trusted user or an Administrator without a PIN.
- To change or remove your own PIN, give your current PIN in Settings > My user > Change my PIN. An Administrator sets another user's PIN in Manage users.
- Critical actions ask a signed-in Administrator to type their PIN again. A PIN recheck holds for one minute on that page.
- Waits after wrong PINs are per user name, so they slow down nobody else. Administrator names always wait.
- Sode refuses any save or import that leaves no Administrator with a PIN. A config with users but no Administrator starts, and a banner names `-make-administrator`.
- Removing a user who owns panels needs a new owner in the same save. Manage users asks for one, and the default is you.
- Sode keeps an idle clock for each session on the server. The held Lock comes up after the Auto-lock minutes, also with every tab closed.
- The lock screen is one column: the Name box, the PIN dots, then the keys. The name list drops over the keys, and the last key says "Sign in".
- A wait after wrong PINs is in words, such as "Try again in 30 seconds". Every PIN box has a Show PIN button.
- The Lock bar's icon opens a drop-down with Lock (Ctrl+L), then Sign out. Ctrl+Shift+L signs out after a Confirm.
- Home shows a Sign in button when users exist and nobody is signed in. Sign out signs out every tab that shares the sign-in.

**Approvals and Step in**

- Approval in person: a lower Role can change a Shown Settings section or clear History with an Approval. A person with the needed Role types their name and PIN.
- Request approval sends the exact action to signed-in users who can approve it. They get a card with Approve and Deny, and you wait with a 2-minute countdown.
- The Settings saves record and the Communication Log name the approver. An Approval of a Critical action by an Administrator also counts as their PIN recheck.
- Step in: a user with a PIN can step in at another person's browser. That tab acts as them until Step out, 5 idle minutes, a Lock or a reload.
- Step in opens the lock screen's name list and PIN pad. The whole page border has one fixed color while a user is stepped in.
- History shows a take made while stepped in as "by Bo (browser of Ana)". The Communication Log has a row for each Step in and Step out.

**Export, import and sharing**

- Settings > Server > Export & Import opens one dialog. Export picks categories and items, shows their sizes and has Include PINs. Back up everything exports all of it in one click.
- The export file is one zip with a manifest, a YAML file per category, each router's names table and plain image files. Sode refuses a file from a newer Sode.
- Add import adds and updates and deletes nothing. Each clash takes Use new, Use current, Skip or Rename, and Review shows what the import does before it runs.
- Replace import empties each ticked category, then imports the file. It is for Administrators, always asks for your PIN and keeps current Administrators by default.
- Import brings templates, Checkpoint sets, Push checkpoints, the Icon library, Default artwork, Bookmarks, tie lines and This browser.
- Import onto another router maps each router of the file to a router here. A name found one time at another number moves automatically, and other names start at Skip.
- A filter number term with different names gets Keep numbers, Convert to names or Skip term. Bulk choices and a keyboard list change many rows at once.
- An import keeps a live setting that an older file does not have. Imported users without a PIN are PIN needed, and Include PINs brings the PINs back.
- Each import writes one Settings saves row with counts and no values. Sode refuses a file that unpacks to over 1 GiB.
- Any signed-in user can export and import their own profile, presets and filter sets from My user. That import never changes anything global.
- Copy this browser to My user copies This browser's preferences, filter sets and presets to Me. Turn off Keep in This browser to move them.
- Item links replace share links. An Item link opens one preset or panel on the install that made it, with a QR code. It holds no copy of the item.
- Each install has a hidden install UID (`installUid` in the config file), made on the first start.
- Send a copy sends a preset, filter set or panel to other users. Each user gets one card in their Inbox, and Accept shows the Review.
- The Inbox button shows the count of waiting cards. Cards expire after 30 days, and the Sent tab lists each card you sent with its state.

**Broken items and Swap**

- Presets, filter sets, panels, Rights and Default artwork keep the router and the router's name for each source and destination. Presets and filter sets keep a hidden id through a rename.
- When the router renames a source or destination, Sode updates the stored name and writes a Router names row in the Communication Log.
- An item is Broken only when its number, level or router is gone. It is Name moved when its stored name is now at another number.
- Both states need two name reads in a row that agree. Sode ignores a read where more than half the names go blank.
- A Name moved item still fires on its stored number. A Broken preset fires the parts that exist, and the API names each missing part in `leftOut`.
- Firing a Broken preset or turning on a Broken filter set shows a banner that names each part left out. An Administrator gets Swap, and the owner gets Edit.
- Lists of presets, filter sets and panels show Broken or Name moved with an icon. Settings shows the counts and lists the items.
- Swap source and Swap destination change an old number to a new one in every preset, filter set and panel that uses it. Swap saves with the one Save.
- Swap lists the tie lines that use the old number unticked. Tick one only if the cable moved.
- Any signed-in user can swap their own presets, filter sets and panels from My user.

**Home**

- The patch row is three groups of one width: Source, Destination with +, and Levels with Take and Clear. The level picks go under Levels, Take and Clear.
- Seventeen levels fit with no scroll from 850 px. More levels scroll sideways in the Levels box with a big scroll bar.
- When no router has more than one level, the Levels box does not show and a take uses level 1.
- One Take sends the patch boxes and the routes staged in the Grid popup, with one Confirm. One Clear beside Take clears both.
- Esc in a patch box clears the boxes and the Staged list after it closes an open match list.
- After `+` or Ctrl+Enter adds a destination, the Destination box empties. Directly after an add, `+` on the empty box adds the next destination by the Next match behavior.
- A list or a range in the Destination box, such as `11-13`, `Rec 1-4`, `MV 1-4 PIP 1` or `MV 1-4 PIP 1-2`, selects every destination it names.
- The Confirm of a take to many destinations names each destination. Past eight, it names the first seven and says how many more.
- The Take Confirm has a fixed place and width, and a long plan scrolls in it. Take counts its routes, for example "Take 3".
- Every Confirm button with the churning letter is 3rem high on every page.
- Ctrl+Z (Cmd+Z on a Mac) goes one take further back with each press, for takes from this tab. Ctrl+Shift+Z redoes them one at a time.
- Ctrl-click (Cmd-click on a Mac) a destination in History or a match list to add it. Click the "N destinations" chip of a History folder to add them all.
- The Last and Next chips and Ctrl+S, Ctrl+D and Ctrl+F survive a reload and show in every tab of the browser.
- Show all sources and Show all destinations show at all times. Ctrl+J and Ctrl+K open Show all in an empty box.
- Keyboard mode has its own key, Alt+Shift+k. Alt+Shift+h is the Home key on every page, and Alt+Shift+t changes the theme.
- Compact view hides History and centres the patch boxes. Alt+Shift+C turns it on or off, and Settings sets it for This browser, Me or Everyone.
- The main page is wider on a window wider than 1920 px. On a big screen with no OS scale, text grows to 150% at 3840x2160.
- With two or more routers, the Router button of each box is under its left side.
- Key labels have one spelling everywhere. On Windows and Linux, the Windows key no longer acts as Ctrl.

**Grid popup**

- Ctrl+e or the Grid button opens a grid of every source and destination in your Rights, on every router. Ctrl+e first finds the item in a patch box.
- Draw a Diagonal or stage routes. Home's Take sends them as one take, which History shows as one Group.
- Staged routes stay in a Staged list under the patch boxes after the popup closes. A reload or the Lock drops the list.
- The popup fills the window but for a small margin. It has its own Clear and Take beside the "N staged" badge, and it opens and closes with no motion.
- A click outside the popup closes it. When it closes, the cursor goes to the first empty patch box.
- A shield on a destination name sets or frees Sode's Protect on it, or on every picked name, through one Confirm.

**Palette**

- The Palette is one search list of the actions, presets, pages, panels, filter sets and settings you can use. Press Ctrl+Shift+P, or type `>` in an empty patch box.
- Type a category name first to search in it, such as "panel studio". One typo in a word of 4 letters or more still finds the row.
- The Palette does the action of a Settings button where you are. Sign in, Sign out, Step out and Lock work on every page.
- Rows that you cannot use do not show. One line gives their count, and Enter on it starts Sign in or Step in.
- Palette pins are a list of their own, apart from Bookmarks. Alt+P pins or unpins a row, and a list holds 24.
- With nothing typed, the Palette shows Home, Pinned, Last picks and Categories. Each row has a ⋯ menu with Pin and Bookmark.
- Tab, PageUp, PageDown, Ctrl+Home and Ctrl+End move the cursor. Backspace in an empty box goes back one level, and only Esc closes the Palette.
- Protect in the Palette opens one list of destinations to protect and to free. Pick one or more, then confirm them all in one Confirm.

**Bookmarks**

- Bookmarks take the place of preset pins. A bookmark opens a preset, a page, a panel, a filter set, a setting, a Settings button or an outside web address.
- Keep them for Me, This browser or Everyone. The strip above History shows This browser's list, else Me, else Everyone.
- Alt+1 to 9 open the first nine. Alt+Shift+1 to 9 fill the patch boxes from a preset bookmark.
- A list holds 24. A bookmark you cannot use shows No access, and one whose target is gone shows Missing.
- Sode refuses a `javascript:` address, a panel key, a setup link or a `#share=` link. Changing Everyone's bookmarks needs a Trusted user or an Administrator.
- Bookmarks go in the export file. The Bookmarks strip button that opens the Presets popup is now All presets.

**Presets**

- Add from Patch Boxes in the preset editor adds the patch boxes' route to the preset and sends nothing to the router.
- In that mode, the Grid popup adds to the preset. It marks each route already in the preset and counts the rows.
- Fewer destinations fit in your presets, since each source and destination keeps its name. All presets together still have a 48 KiB limit.
- The Preset cell and the preset category in Find show the layers icon.

**Protects**

- Set and free a Protect on every level of a destination from Sode. Use the shield in the route view, or `x` and Shift+x in Keyboard mode.
- Each Protect goes through the Confirm and is a History Entry. Undo works on Sode's own Protects and on a Free Protect.
- Set Sode's device number in the Protects settings of each router first. "Clear" is now "Free" everywhere.
- Each badge says who holds it: you, another Sode user or API client, or another system with its device number. A Router lock shows a crossed shield.
- A new Protect right is on by default for Trusted users and Administrators. Freeing another user's Protect needs an Administrator or an Approval.
- Settings > Routers > Protects is one list with a group for each router, a find box, filters with counts and a count line.
- Free on a row asks in that row. Free Sode's Protects asks which routers and gives the result for each one.
- History shows a Protect or Router lock that another system set or freed. A Protect on many destinations is one Group row.
- Sode now reads the router's protect change messages (0x8B, 0x8D, 0x8F) in the Ultrix's byte order, so it shows them at once on every level.
- API: `POST` and `DELETE /api/v1/protected/{dst}` with the new `protect` scope. Rows of `/api/v1/protected` add `kind`, `device` and `sodeUser`.

**History**

- History stacks quick changes to one destination from any browser, panel or API client into one row. Settings sets the time, default 30 seconds.
- Protect actions by the same person in the same direction fold into one row within the same time.
- History marks a take as Undone when a later undo put it back. A Group header says Undone, or "3 of 5 undone".
- Redo and Undo each make one column down the list. Status texts read as words, such as "OK" and "Failed".
- One bad line in the History file no longer hides all older History.

**Communication Log**

- The Communication Log has a Settings saves kind. Each save of shared settings writes one row with each field's old and new value, kept for 365 days and at most 5 MB.
- A PIN shows only "changed", and only an Administrator sees the values of Access and Server fields.
- Download full log gives a zip with every Log row and the uptime record. Download filtered rows applies the page's filters to the whole log.
- The page keeps at most 500 live rows. Load older gets 100 older rows.
- Every reason is in words. Only the Reason column wraps, and the page has a phone layout.
- Each router has an uptime line and a Routers chip. Link rows name their router, and the uptime graph keeps 365 days.
- Each uptime strip is one Tab stop, and the arrow keys move along its bars.
- In native fire mode, the Log shows when a fire gets and lets go of the fire lock.

**Grid panels**

- A panel has a `type`, `buttons` or `grid`, fixed when it is made. Every existing panel is a Buttons panel.
- A Grid panel puts the sources across the top and the destinations down the side, with a level pie on each crosspoint. It can hold items of two or more routers.
- A Grid panel shows only the items inside the viewer's Rights. A protected row is a grey field, and its crosspoints stage nothing.
- On a large router (tested at 2500 sources by 750 destinations), a Grid panel opens fast and draws only the crosspoints that show.
- A click stages a route on the Levels box levels. Pick names on the Source bar and Destination bar, then a crosspoint press stages a Diagonal.
- A Drawn line stages a block of routes: drag across the crosspoints, or press `v` and move the cursor. At most 128 routes can be staged.
- Mode has three choices: Instant, Stage + Take and Stage + Take + Confirm. Instant mode sends a press, a Diagonal or a Drawn line at once.
- The take confirm asks "Take 2 routes?", shows Currently, and names each destination in number order.
- One cursor serves the mouse and the keys. Arrows and h/j/k/l move it, Space stages, and `?` opens the key list.
- `g` or a right-click goes to the current source of a destination. `G` goes to the next destination with that source. `u` stages the panel Undo.
- A search box for each bar has Find and Filter modes. Find steps from the best match to the worst, and Filter shows only matches and pinned items.
- A Grid panel lists items in order, or follows the router with `all` and `hide`. Pinned items show first, and the pinned band takes at most half the grid.
- Names show the router number, their artwork and Hide text. A staged crosspoint is a full ring, and its row and column have a band.
- One banner shows take results, refusals and the "This panel was changed" note in a fixed place, so the grid never moves.
- The header has the title, Settings, Panels, Edit or Save a copy, Full screen, and the Server and Router status. Kiosk mode is a panel setting.
- On a phone, a Grid panel works by touch. Tap names to pick them, long-press for a range, double-tap to jump and tap a crosspoint to stage.
- The Grid panel page and its Live Editor use 90% of the normal text size, and Sode's own big scroll bars on both axes.
- Push, Copy, checkpoints and Checkpoint sets carry a Grid panel's lists, pins and artwork. A Push of the other panel type gets 409.
- Grid panels and the Grid popup button have their own icon.

**Panel editor**

- The panel editor makes Buttons panels and Grid panels. A Grid panel shows its Sources and Destinations lists side by side, each with Add from the router.
- In a Grid list, click, Shift-click and Ctrl-click select rows. Drag rows or press Alt+Up and Alt+Down to move them, and a drag near an edge scrolls the list.
- Ctrl+Z and Ctrl+Shift+Z undo and redo list edits. Ctrl+X, C and V cut, copy and paste rows between Grid panels.
- Follow the router (all) is a switch. While a list follows the router, its rows show only Pin.
- The Cell tab edits every selected cell or row at once. Icon B runs one glyph per cell in Find's fill order.
- "Test it live" is now the Live Editor. Its bar says "Live: takes change the router", and Back to the editor returns.
- In the Live Editor of a Grid panel, Edit lists opens a drawer. A Smart menu opens beside the names that you pick on the live grid.
- The editor fits the window, and only the sidebar and the lists scroll. The toolbar has the panel picker, Rename, Templates, Share, Copy link, Open panel and Live Editor.
- If a save fails, Sode tries one more time. If that also fails, Save says Retry save until a save works.
- A sign-out, or a change of user or Role, ends the editor at once and discards unsaved edits.
- A router rename reaches an open editor at once.

**Panels and the panels page**

- The panels page, the panel editor and the Live Editor have one top bar with Settings, Panels, Home and the status.
- A Buttons panel page is full width by default and never higher than the window. Cell text grows with the cell.
- A failed take on a Buttons panel stays marked "Failed" with the reason until the next press. Clear also removes the mark.
- With two or more routers, a panel marks its cells on a down router, and a press on them does nothing.
- Panels have an Undo cell. Each press stages the undo of one take further back by this panel instance.
- The panels list shows a Grid panel's picture in Small, Medium or Large, and each status in words: "Not open", "All online", "Some online" or "All offline".
- The Open now list lists keyless pages. A Trusted user can reload one page or all pages of a panel and rename a keyless page.
- A Public panel page comes back by itself when it is Public again. Settings > Access > Panels can turn off Public panels allowed.
- Panel pages show a route change from the WebSocket at once. Reads of `/api/v1` send an `ETag`, and a repeat with `If-None-Match` gets 304.
- A panel page that the browser leaves no longer shows as online.
- On the phone, `/panels` keeps the list, Launch and Open now. Other actions say "Open Sode on a computer".

**Look and color roles**

- Colors have one job each. Take is amber on every page, red means a failure only, and healthy states show no color.
- The main action of a form or dialog is in the accent color, which is the Theme color. Delete and discard buttons have an outline.
- Edges are twice as thick. A field has a bright edge on a sunken well, a button has a fill, and text has neither.
- Badges and status words have no colored square. The Levels box has a lilac edge.
- On the desktop, Sode draws at 100% text size in place of 125%. Controls you use while you patch are at least 2.5rem high.
- Big scroll bars always show where you scroll, in every browser. A little bar serves small lists, and the phone keeps native bars.
- Every page header has Home, Panels, Palette and Settings in that order. The title on /panels, the editor and /log is in the middle of the bar.
- Dialogs: a lone Close is on the right, and Cancel is on the left of the confirm button.
- A tooltip shows over the page, stays inside the window and does not cover its control.
- Sode uses patchbay 2.4.0. Placeholder text meets 4.5:1 contrast, and Windows High Contrast shows selected tabs and states.
- UI text follows Sode's writing standard (docs/ste.md).

**Status and links**

- The status bar shows one Routers icon. It has no color while every router is up, is amber while some are down and red while all are down.
- A hover on the status shows the details: the Server link, the Server run time and each router with its last 24 hours. A click opens the router list.
- A router that never connected shows "Never connected" and "Check the address." in place of "Down".
- The Lost link banner shows This browser, the Sode server and each router with icons and the reason. It shows on /log, /panels and the panel editor too.
- When Sode is offline and the Lock is up, the Lock says "Offline, locked".
- A page that a device opened one time also opens while Sode is down, and connects when Sode answers. This needs localhost or HTTPS.
- Sode serves the IBM Plex fonts itself, so pages draw with no internet connection. Web files have an `ETag` and gzip.
- `/api/health`, `GET /api/v1/status` and the status topic give `state`: `healthy`, `degraded` or `down`, and one element for each router.

**API**

- Any signed-in user makes My API clients within their own Rights. Any user who can edit a panel can make it act as its own API client.
- A user can have 50 keys and an API client 200.
- `GET /api/v1/tally` reports `router`, each level's `swatch` and `color`, `levelNumbering` and `defaultLevels`. Blank Default levels mean every level.
- `GET /api/v1/panels/{id}/undo` gives the `router` of each route.
- The OpenAPI spec no longer cuts field descriptions short. It gives the right start scopes for a panel's API client.

**Server and files**

- Sode keeps the previous settings file as `config.yaml.prev` on every save, and one time per release as `config.yaml.before-<version>`.
- Settings keep keys that this release does not know, so a rollback no longer stops startup. After a rollback, Sode keeps `config.yaml.unknown-<UTC time>`.
- Sode saves the router names to `names/<router uid>.yaml`. After a restart, the names show at once, also with the router offline.
- On shutdown, Sode waits up to 6 seconds for takes and saves that are running. Sode refuses takes and saves sent meanwhile.
- Sode sets a damaged `keys.json`, `keys-ended.json` or `tokens.json` aside as `<name>.damaged-<UTC time>` and does not overwrite it.
- A mistyped page path gets a Sode page with an Open Sode link. `/api/` paths keep the plain reply.
- On a large router, panel pages and the main page use less CPU and memory.

**Security**

- `SODE_SETUP_CODE` and `SODE_ALLOWED_HOSTS` are new opt-in settings. See Upgrading from 1.x.
- A key for another user, a panel key and a setup link ask for your PIN again. An Assign from a panel page and an Export with PIN hashes ask too.
- A panel key needs the Rights of the panel client within your own. A user without a PIN makes no panel key.
- An Administrator or Trusted user with no PIN waits for an Administrator to set it in Manage users.
- Wrong PINs from one address no longer keep the user out at other addresses or in their own browser.
- The log lock and the page lock also hold for downloads and exports over HTTP.
- Keys that act as a user follow the main page lock, or the Panel pages lock on the panel pages. A user without a PIN cannot get a key past the main page lock.
- A sign-in on a connection that says it is the Communication Log page gets no tab token past the main page lock.
- A user without a PIN cannot set a first PIN from the Communication Log page under the main page lock. Their Inbox and profile follow the same lock.
- An Assign sends the new panel key only to the first stream under that instance name. The address of that stream must be in the allowed networks of the target.
- Sode caps open WebSocket connections at 256 for each address and 4096 in all. Sode paces History pages for each connection.
- History, the Communication Log and the Settings saves log are readable by Sode's user only (0600).
- Sode refuses a names message that is cut off, and router messages with numbers past 65535. A names message for another matrix does not change the names.

**Fixes**

- A session key does not answer while its session is under the Lock. A Guest with no key no longer sees user names in panel reads.
- A Public panel key names at most 4 instances, and the keyless instance stream has caps per address and per instance.
- A panel Undo pressed right after a Take no longer stages the undo of the take before it.
- The Grid popup closes on an Esc that came before its first paint.
- Show all buttons no longer show through the Palette and dialogs.
- The Next chip no longer opens and closes over and over under a still pointer.
- If a panel file fails to load, the panel keeps its API client and keys at startup.
- Restore from a backup keeps presets, users and panels on a router whose names table is empty. The restore page lists each item that it did not restore.
- Restore removes the Protect records of a router that it takes out.
- An import gives a note for Rights levels that the target router does not have, and imports the other levels.
- The Broken check reads a filter set number on a second router with the offset of that router. Default artwork on a second router stores the name of that router.
- A removed router no longer adds to the uptime graph of the first router.
- The v1 move copies a log that is on another volume. A move that stops goes on into the same `v1` directory at the next start.
- Re-read router names waits for the answer of each router before it shows the result.
- A take with an undo tag that does not restore its entry is no longer recorded as an Undo.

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
