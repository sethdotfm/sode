# Sode

Sode is a keyboard-first web page for patching an SW-P-08 router, built and tested on a Ross Ultrix. It exists to make patching about 1000 times faster and simpler for the people who do it. Today it drives one router. Several routers joined by tie lines are planned.

## Language

### Routing

**Source**:
A router connection that signal comes from, shown by its number and the name the router gives it.
_Avoid_: input

**Destination**:
A router connection that signal goes to, shown by its number and the name the router gives it.
_Avoid_: output

**Level**:
One of the parallel signal types (such as video or audio) that a source can be connected to a destination on. Levels are numbered 1..N in Sode whatever the router uses on the wire.
_Avoid_: wire level, layer

**Router**:
One SW-P-08 matrix that Sode drives, at one address. Two matrices at one address are two routers. A backup address for the same matrix does not make a second router.

**Tie line**:
A one-way cable from a destination on one router to a source on another. It carries all levels. Sode knows a tie line only because a person entered it, and it trusts that entry. Its color is `--bl-tieline`.

**Tie line name**:
The name a person gives a tie line in Sode, such as "TIE 3". Keep it apart from the router names of the two ends.

**Other route**:
A tie line that a person states in the Tie line picker for one take only. Sode does not keep it unless the person saves it as a tie line.
_Avoid_: one-off

**Hop**:
One router's part of a route that goes through tie lines. A route from A.1 to B.42 through one tie line has two hops.

**Affected destination**:
A destination whose signal changes on any level because a take switches a tie line. The destination asked for counts only for levels that the take does not switch. Sode counts affected destinations on every router that the change reaches.

**Via**:
The word for a source that reaches a destination through tie lines. B.42 shows "A.1 CAM 1 via TIE 3". Sode uses "via" for nothing else.

**Reserved tie line**:
A tie line that a panel always uses to cross between two routers, even when another path affects fewer destinations. It is not Protected. Anyone else who takes it confirms once more.

**Tie line picker**:
The view that opens before a take with a route that crosses routers. It shows each hop and lets a person choose the tie line for it, with the Affected destinations of each choice.

**Router name**:
The name the router gives a source or destination. Sode cannot change it, and re-reads names from the router on a timer. Keep it apart from a user's name, a preset's name, a filter set's name and the router title.
_Avoid_: label, refresh (for the re-read)

**Router title**:
The name a person gives a router in Sode, such as "Studio Ultrix". It is the router's own name, not the name of one of its sources or destinations.

**Router prefix**:
The one or two letters that name a router when you type or read a source or destination. B.69 is number 69 on router B, and BA.69 is number 69 on router BA. Each router on a server has its own. Sode hides it while there is only one router.

**Default router**:
The first router of the list in Settings > Routers. A new browser's patch boxes start on it, and a number with no router means it. To change it, change the order of the list. When the default router goes, the next router of the list is the default router.

**Router UID**:
The hidden identity Sode gives a router when it is added. It never changes, never shows in the UI, and is what stored items and export files use to say which router they mean.

**Route**:
One source connected to one destination on a set of levels. A take sends one or more routes.

**Protected**:
Describes a destination with a Protect or a Router lock on one or more levels, so the router will not change those levels. Sode refuses a plan that includes a protected destination before it sends anything.
_Avoid_: locked

**Protect**:
A mark on one level of a destination that stops other clients from changing it. Only the device number that set it can free it, and the router does not check who sends that number. Sode, DashBoard and panels can set one. Sode sets and frees a Protect on every level of a destination, with its one device number for the router. It keeps its own record of which user or API client set each one. A Trusted user, an Administrator and a guest under Guest role Trusted user have the Protect right unless their Rights take it away. On a page open to guests, a signed-in user whose Rights leave it unset has it when a guest has it. A user or API client frees the Protects they set, and all guests count as one. An Administrator frees any of Sode's Protects, and an Approval from one lets another user do it. Sode refuses its own takes to a destination it Protected too. "Protect" is also the verb. Free Protect takes Sode's Protect off, and "free" is its verb.

**Router lock**:
The router's second kind of mark on a level of a destination, set only from DashBoard or a panel. Sode shows it with the device that set it and never sets or frees it. Keep it apart from Sode's own Lock, the cover over the page.

### Actions

**Command**:
Anything that a person or an API client fires and that Sode acts on. Examples are a take, an undo, a retry, a router name re-read, clearing History or saving settings. Sode logs every command.

**Confirm**:
The deliberate step that turns a plan into a take. In a browser it is the churning letter key and its short lockout. Over the API it is the take request itself, which the API client is responsible for guarding. No take happens without one.

**Take**:
A kind of command that executes a change on the router hardware by sending one or more routes. One confirm is one take. "Take" is a reserved word, so nothing that has not been sent to the router is a take.
_Avoid_: batch, using "take" for any other command, a plan or saved entry, or as an ordinary verb meaning "accept" or "interpret literally"

**Plan**:
What Sode intends to send but has not yet sent. A plan becomes a take when a person confirms it. Undo, Redo and Retry are plans: each one prepares a plan that does nothing until a person confirms it.
_Avoid_: pending take

**Preset**:
A saved plan that can be fired in one confirm, also from its Preset key. It is Sode's own feature.
_Avoid_: salvo

**Preset key**:
One of Alt+1 to Alt+9 (Option on a Mac). Each fires one of the nine presets on the Presets strip, by position: Alt+1 the first. A preset has no key of its own, so a change of the strip order changes the keys.
_Avoid_: bookmark, pinned preset, preset pin

**Presets strip order**:
Each person's order of the presets. The Presets strip shows the first nine. A person drags the presets in the Presets dialog, or moves one with Alt+Up and Alt+Down. A preset that the order does not name comes after the named ones. A new preset goes at the end. A signed-in user's order is in the profile, so the user has it in each browser. A Guest's order is kept in the browser.

**Salvo**:
The router's own stored group of routes, fired by number on the router. Sode does not use this word for anything of its own, so "fire salvo 12" always means the router's.

### Record

**History**:
The shared, chronological record of takes and External entries that every browser sees.
_Avoid_: Recent

**Group**:
The expandable row in History for a take that sent several routes. Undo all and Redo all act on a Group, undoing or repeating every route in that take.
_Avoid_: batch, folder

**Entry**:
One row in History: a route from a take, or an External.

**Stacked row**:
One row in History for several changes to one destination on the same levels, each within a set time of the one before. The time is 30 seconds unless This browser says otherwise. The changes can come from any browser, panel or router panel. The row shows the source before the first change and the source after the last. Open it to see each change.

**Before**:
What the router had on a destination immediately before a take. Undo restores it.

**Result**:
What the router did with one destination in a take. It connected the source, it already had it (Already), or it did not confirm (Failed). A Result can arrive Late.

**Already**:
A Result where the router already had that source on that destination, so nothing changed.

**Failed**:
A Result where the router did not confirm the change, or refused it. Retry prepares a plan for the Failed destinations.

**Resolved**:
A Failed take whose Retries the router confirmed on every level that failed. It needs no more attention.

**Late**:
A Result that the router confirmed after Sode had stopped waiting. Sode amends the Entry when the Result arrives.

**Undone**:
An Entry that a later undo put back. Undone means that the router confirmed the undo on every level. Partly undone means that it confirmed the undo on some levels only. It is a record of what happened. It does not show what the destination has now.

**Filter**:
One rule on Source or Destination that limits which entries History shows.

**Filter set**:
A named, savable group of filters, scoped to Me, This browser or Everyone. Several sets can be stacked, and Stacked filters behavior says whether an entry must match all of them or any one. Each set has a hidden id that stays through a rename, as a preset has. So a Palette pin on a set still works after a rename.

**Communication Log**:
The page that shows every command and the raw messages Sode sent to the router, plus a router uptime graph.
_Avoid_: sent log

**Log row**:
One line in the Communication Log: a message Sode sent to the router, or an event such as a connect or a Settings save. Not an Entry, which is a History row.

### Changes Sode did not make

**External**:
A change on the router that Sode did not make, such as one from a hardware panel, Companion or the router itself. Sode learns of it from the router and records it in History next to its own takes.
_Avoid_: external change, panel change, outside change

**Found**:
A kind of External that the router made without an announcement, and that Sode noticed only later.

**External follow**:
An External on a destination that probably followed another destination's change, such as a multiviewer PiP following a DSM. Sode cannot tell a follow from other automatic behavior, so this is always a suspicion.
_Avoid_: follows (as a certain fact), automation

### People and access

**User**:
A named person who can sign in to Sode. Their name is what History shows in place of an IP address. Changing a name is an advanced setting. History entries keep the name from when they were made, and the user's Profile is renamed with them.
_Avoid_: operator, account

**Sign in** / **Sign out**:
Sign in is how a user identifies themself: their name, then their PIN. PINs need not be unique. Sign out ends that session. Whether a page requires sign-in is set per page type.
_Avoid_: log in, log out, unlock (for a user's session)

**API client**:
A named, non-person actor that uses Sode's API with an API key, such as a button panel app. Its name is what History shows in place of a user's name. Managing API clients is an advanced setting.

**Assistant key**:
A user's API key for an AI assistant. It acts as its user, but has only the scopes that the user ticked. By default it can read and change panels, and cannot take. Take also needs Assistant takes in Settings. It can never set or free Protects, or delete a panel. History and the Communication Log mark what it does with an AI badge. Only an assistant key can use the MCP endpoint.

**API key**:
The secret an API client or a user sends over the API to prove who it is. Sode shows it one time, when it is created, and keeps only a hash. Each key has a key name, such as "Panel 21", and History shows the actor with it, like "Seth (Panel 21)". A user's key dies with their PIN. A session token is a different thing: it belongs to a user's sign-in.

**Rights**:
What a user, API client or Guest can command: allowed sources, destinations, levels and presets, where an unset list means all. If any route in a take is outside the rights, Sode refuses the whole take before it sends anything. Rights are an advanced setting.

**Visibility**:
Set on each rights entry. Read-only, the default, shows everything and refuses commands outside the rights. Hidden also removes what is outside the rights from what that actor sees over the API. Browsers always see everything.

**Shared settings**:
The settings and saved items that every browser sees, such as the layout and clock defaults for Everyone, Everyone filter sets and Everyone presets. Saving them needs a Trusted user or an Administrator. Personal settings, saved to This browser or Me, need neither.

**Advanced settings**:
The shared settings that change the router connection, weaken a guard, or manage users, API clients, the PIN and History. Changing them, including adding, removing and renaming users and API clients, needs an Administrator, even for a Trusted user.
_Avoid_: Settings PIN, admin PIN

**Trusted user**:
A user whose Role lets them change shared settings, every Profile and every panel, the Icon library and Default artwork. It never covers advanced settings.

**Lock**:
A cover over the page that stops every key from reaching it until it is dismissed. With nobody signed in, pressing the shown letter dismisses it, which guards against mashing the keyboard and nothing more. With a user signed in, the server holds the Lock for that session. A reload or reconnect still shows it, and only that user's PIN resumes it. They can also sign out from it.
_Avoid_: hand lock, soft lock, screen lock

**Auto-lock**:
Raises the Lock after a set number of idle minutes. It never signs anyone out. A user marked No auto-lock is skipped, and the Lock button still works for them.
_Avoid_: idle timeout

**Profile**:
A user's saved personal settings, filter sets and presets, kept on the server so they follow the user to any browser. A profile is not private: Trusted users and Administrators can see and edit every profile.

**Me** / **This browser** / **Everyone**:
The three scopes a setting, filter set or preset can be saved to. This browser wins over Me, and Me wins over Everyone. The Settings section for personal choices is My user.
_Avoid_: This device

**Guest**:
Someone who is not signed in. A guest sees This browser and Everyone values and has no Me scope. Guests have one rights entry, and the same entry covers an API call that sends no key.

### Access in v2

These terms come with the v2 auth model (ADR 0010). They replace the v1 shared PIN for advanced settings and the trusted flag.

**Role**:
The one level of control each user holds: Standard, Trusted or Administrator. Rights still limit what any role can route. API clients hold no role.

**Standard user**:
A user whose role is Standard: patching within their Rights, their own Profile and their own panels. Always say Standard user, never bare Standard.

**Administrator**:
A user whose role lets them change advanced settings. There is always at least one, and every Administrator has a PIN.

**User without a PIN**:
A user who signs in by picking their name. Such a user is never Administrator and opens no page lock. It gets Guest role when it is Trusted, and acts with Rights no wider than Guest Rights. Users without a PIN exist to keep people's preferences apart.
_Avoid_: PIN-less user

**Critical action**:
An advanced setting change that cannot be undone or that changes who can do what. Examples are a change to the router connection or to a role, and a Replace import. Each one asks a signed-in Administrator for their PIN again.

**PIN recheck**:
An Administrator typing their own PIN again before a critical action. It holds for one minute on that connection.

**Approval**:
A qualified user's name and PIN, typed in someone else's browser. It lets one browser do one action that needs a higher role than its own sign-in has. The browser then goes back to its own sign-in. History names both people.

**Request approval**:
Sending an Approval request to the browsers of signed-in users whose Role and Rights let them approve the action. One of them approves or denies it there.

**Guest role**:
The role a Guest acts with in a browser: Standard or Trusted, never Administrator. An API call with no key never gets it.

**Access preset**:
A named set of defaults for who can do what without sign-in, such as page locks and the keyless API. The setup wizard or Settings writes it one time. Nothing remembers which preset was applied, and every setting it writes can be changed afterwards.
_Avoid_: security preset, access position

**Open access** / **Standard access** / **Secured access**:
The three Access presets, from loosest to strictest. Under Open access a Guest is Trusted. Under Standard access a Guest patches as a Standard user. Under Secured access people sign in to patch, and no panel can be Public. Write the full name, since bare Standard is the role. The preset picker is allowed to show the short names.

**Public panels allowed**:
The install-wide switch that lets panel owners make a panel Public. On by default.

**PIN needed**:
A user that an import made from a file with no PIN hashes. The user keeps their Role. A Standard user sets a new PIN at the next sign-in. Until then the user acts as a User without a PIN. While the main page lock is on, an Administrator sets that PIN. A Trusted user or an Administrator in this state cannot sign in: an Administrator sets the first PIN in Manage users.

**Add import**:
An import that adds and updates the ticked items and deletes nothing. For each item that clashes with one already here, a person picks Use new, Use current, Skip or Rename.

**Scheduled backup**:
The file of Back up everything that Sode writes into its data directory each night. It has no This browser settings, no History and no logs.

**Replace import**:
An import that empties each ticked category and then imports it. Only an Administrator can do it, and it is a Critical action.
_Avoid_: reset import, merge import

**Broken**:
Describes a preset, filter set or panel that refers to something that is not there. Examples are a user, a preset, artwork, or a source, destination, level or router that is gone from the router. A router name change alone never makes an item Broken. Sode shows the word Broken beside it.

**Name moved**:
Describes a preset, filter set or panel whose stored source or destination name now sits at a different number on the router. The item still fires on its stored number. Sode shows the words Name moved beside it. A tie line is Name moved when the name of either end changes on the router. It still works on its stored numbers.

**Swap**:
To replace one source or one destination with another in every preset, filter set and panel that uses it, in one Settings save. Swap source and Swap destination are the two actions. The name keeps it apart from Replace import.

**Share**:
To let other users open or use a panel. It is about access and never makes a copy.

**Send a copy**:
To give a copy of a preset, filter set or panel to another user, who accepts or declines it in their Inbox.

**Inbox**:
The list of copies that other users sent to a user and that the user has not accepted or declined. One send is one card, however many items it holds.

**Item link**:
A link to one preset or one panel on this install, also shown as a QR code. It works only on the install that made it.
_Avoid_: share link

**Review**:
The step that Save in Settings opens before anything is written. It shows each change with its old and new value, the Interruptions, and which changes will stay unsaved and why. Write "the review". The Review button of the Tie line picker opens the tie confirm page, which shows a take of tie routes before the churning letter. Nothing goes to a router before that letter, so the button is not a Take.

**Step in** / **Step out**:
Step in is a user typing their name and PIN in a browser where another person works. They then act as themself in that one tab for a short time. Step out returns the tab to the person it belongs to. A step-in also ends by itself after 5 minutes with no activity, at any Lock, or when the page closes.

**Interruptions**:
The live panels, streams, sessions and browsers that a Settings save ends or narrows. The review lists them before Save, and the record of the save keeps them, since they do not come back. The exception is a Public panel page, which comes back by itself when its panel is Public again.
_Avoid_: What this stops

### Panels

**Panel**:
A saved page that patches the router, made for a wall tablet, a phone or a desktop. It is a Buttons panel or a Grid panel, chosen when it is made. It has an id, a display name and an owner. A panel acts in one of four ways. It acts as a user, with that user's Rights. It acts as an API client of its own, with Rights no wider than its creator's. It acts as both: as the client when the page has a key, and otherwise as the user who opens it. Or it acts as a Public panel.

**Buttons panel**:
A panel made of cells on one or more Pages. It is the panel type that existed first, and a panel with no type is a Buttons panel.

**Grid panel**:
A panel that shows its sources across the top and its destinations down the side, with one crosspoint for each pair. It holds an ordered list of sources and an ordered list of destinations, each from any part of the router. It has no cells and no Pages.

**Crosspoint**:
One square of a Grid panel, where one source and one destination meet. It shows which levels of that destination now have that source. A Grid panel has crosspoints, not cells.

**Pinned source** / **Pinned destination**:
A source or destination that a Grid panel keeps at the edge of the grid while the rest scrolls. Pins are part of the panel, set in the editor.

**Source bar** / **Destination bar**:
The edges of a Grid panel that show the names. The Source bar is across the top and the Destination bar is down the side. Each bar's search box is in the band over the grid, and the corner where the bars meet shows what is pinned on both.

**Picked**:
Describes a source or destination that a person chose on a Grid panel's Source bar or Destination bar. Picking stages nothing. It tells the next crosspoint press which routes to stage.

**Diagonal**:
The routes that a Grid panel stages when a person presses a crosspoint while names are picked. It pairs the picked sources with the picked destinations in order, from that crosspoint.

**Drawn line**:
A straight line that a person drags across a Grid panel's crosspoints to stage routes, one for each destination row that it crosses.

**Levels box**:
The Levels box (see Patch boxes) as a Grid panel shows it, in the band over the grid. A crosspoint press stages its routes on the levels in it.

**Find** / **Filter** (search boxes):
The two modes of the search boxes of a Grid panel and of History. Find marks the names or rows that match and moves to them; Filter shows only those that match. A switch beside the boxes changes the mode. Not the same as a History Filter in a filter set.

**Cell color**:
A display cell's own color on a Buttons panel, set in the editor's Cell tab. The display cells are Current Source, Panel Name, Instance Name, Page Name and Info, but not a Heading. Muted mixes it into the control fill and Saturated fills the cell with it. A Role color never replaces it.

**Role colors**:
The Settings section in Look and feel where an Administrator chooses one color each for Source, Destination, Preset and Take, for every page and panel. A blank color keeps the kit's color. The Take color is also the color of an unsaved Save. Not the same as a Level color or a Cell color.

**Currently**:
The source that a destination has now, as the take confirm and the Current Source cell show it.

**Follow the router**:
An editor setting for each edge of a Grid panel. While it is on, the edge holds every source or destination the router reports, in router order. The editor then changes only its pins and artwork. Turning it off makes the edge a list.

**Live Editor**:
The editor's button and view that runs the saved panel in the editor, as its page does. Takes made there change the router. Unsaved edits are saved first.
_Avoid_: Test it live

**Smart menu**:
The panel editor's menu that opens by itself beside what is selected, with the actions for it. In a Buttons panel it is beside the selected cells. In the Live Editor of a Grid panel it is beside the picked sources or destinations, and it edits them.

**Public panel**:
A panel that anyone with its URL can use, with no sign-in, PIN or key in the link. It acts as its own API client, with that client's Rights, which a Trusted user sets within their own. History names the client.
_Avoid_: anonymous panel, open panel (for a Public panel; an open panel page is any panel page that is open)

**Public directory**:
The page at `/panels/public`, shown as Public panels. It lists the Public panels that the viewer's address can open, as tiles, with no sign-in. It never edits a panel.

**Hide from public directory**:
A panel setting, off by default, that leaves a Public panel out of the public directory. The panel's plain link still opens it.

**Panel chip**:
A built-in property of a panel that Sode reads from its settings, such as Kiosk mode or Stays awake. The panels page and the public directory show it on a panel and use it to filter the list. Users cannot make their own.

**Authentication mode**:
Which of those a panel uses: User (Session mode), API, Both or Public. The editor's Access tab sets it, `acts` carries it over the API, and the panels list still calls it Acts as.

**Hardware panel**:
A physical router panel. Sode does not make these. Changes from one arrive as an External.

**Instance**:
One open page of a panel, named one time in its browser (its device name) or by the link's `?instance=`. An instance with no name, on a panel with Ask for an instance name off, goes by its address. A panel is online while at least one instance is. A key, a watch and a Lost notice can each be for one instance. Each instance also has a random ID that no page shows. Undo finds the takes of the instance by it, with no name too.
_Avoid_: screen (for an open panel page)

**Ask for an instance name**:
A panel setting, shown as "Ask users to set an instance name". It is off on a new panel. A stored panel with no value has it on. When it is off, the panel's page never asks for a device name and shows none in its header. A link's `?instance=` and a name the browser already stored still apply, and an instance with neither goes by its address.

**Cell**:
One square of a Buttons panel. It has a cell kind and can be a merged cell.

**Cell kind**:
What a cell does: Source, Destination, Preset, Take, Clear, Current Source, Panel Name, Instance Name, Page Name, Info, Go to Page, Next Page or Previous Page. A Source or Destination cell is bound to a router number and shows the Router name.

**Current Source** (cell kind):
A cell that shows, under the caption "Currently", the source now on the viewed destination. It cannot be pressed. It stays useful when that source has no cell in the grid.

**Panel Name** (cell kind):
A cell that shows the panel's name. It cannot be pressed. A caption is a line above the name.

**Assign**:
A trusted user sends one instance to a different panel from the panels page (Assign to). The instance's page switches immediately with no prompt on the device. A panel that acts as an API client gives the instance a new key for it. A panel that acts as a user makes the device show the sign-in. There, the person at the device types their own PIN. An instance that is online but has no valid key can be assigned too.

**Keyless instance**:
A panel page, open in a browser, with no valid key. It still reports its device name, or else its address, so a trusted user can see it and Assign it.

**Instance Name** (cell kind):
A cell that shows the name of the instance showing the page, its device name. It cannot be pressed. A caption is a line above the name.

**Viewed destination**:
The destination whose current and staged source a panel's Source cells show. Pressing a Destination cell views it.

**Staged**:
Describes a change a panel holds for one destination until Take. Each destination has its own, together they are the panel's plan, and Clear drops them all.

**Merged cell**:
A cell that spans several squares of the grid, such as a large Take cell.

**Cell shape**:
A setting of a Buttons panel: the width of one grid square to its height, as 16:9, 4:3 or Square. A merged cell of 2 by 2 squares has the same shape. The phone layout does not use it.

**Page**:
One of up to 16 grids a panel holds, in order, each with an optional name. All pages of a panel are the same size and share one plan. A page's number is its position and changes when pages are reordered. A Page can be disabled, which greys out every cell that leads to it.

**Browser page**:
The web page a person opens, such as a panel's own page or the editor. Not a Page of a panel.

**Go to Page** (cell kind):
A cell that shows another Page of the panel. It is bound to that Page itself, so reordering or renaming the Page does not change its target. It still works when the target Page has no cells.

**Next Page** / **Previous Page** (cell kinds):
Cells that show the Page one after or one before the current one, skipping disabled Pages. Past the last or first Page they go to the other end, unless the panel's wrap setting is off.

**Fill cascade**:
What a paste's Wrap choice does when it runs past the last square of a Page. The paste continues on the later enabled Pages that hold no cells, and skips Pages that have cells. It stops at the last Page and does not return to the first.

**Page Name** (cell kind):
A cell that shows the name, the number or both of the Page it sits on. It cannot be pressed.

**Info** (cell kind):
A cell that combines the panel's name, its Page's number, its Page's name and the instance's name, each switched on or off. It cannot be pressed. It can also be a Heading.

**Heading** (part of an Info cell):
The short text of an Info cell that names the cells beside it, such as Cameras, Replay or Graphics. The cell has no box and no color, and its text has the heading role.

**Multiview**:
A mode of a Buttons panel, set in the editor. The panel then routes sources to the pips of a multiviewer. It never changes the layout of the multiviewer itself.

**Multiview Page**:
A Page that shows pips in the shape of one multiviewer. A panel can have more than one Multiview Page.

**Pip**:
A Destination cell that opens a Source Page. It shows its current source large and its own name small. The word is for the panel editor, the docs, the code and stored names. A person at the panel reads **Window**.
_Avoid_: folder

**Window**:
The word that a producer reads and hears for a pip on a panel page. A name that comes from the router, such as MV 3 PIP 1, stays as it is.

**Source Page**:
A Page that a pip opens, with the sources to choose from. It acts on the pip that opened it, so many pips can share one.

**Back to Multiview** (cell kind):
A cell that shows the Multiview Page that the person came from, and ends the change of the pip. On the panel it reads "Back". Do not call it Home, which is the main page.

**Armed**:
Describes a Take cell after a Source and a Destination are selected. It lights or blinks until a person presses it, and pressing it is the Confirm.

**Take mode** / **Instant mode**:
The panel setting that decides when a panel's plan is confirmed. In Take mode the armed Take cell must be pressed. In Instant mode pressing the Source is the Confirm. A panel can add a hold or a double press to guard the confirm. The panel editor sets the mode and the guard with one control, Mode. For a Buttons panel its choices are Instant, Take, Hold to Take and Press Take twice. For a Grid panel they are Instant, Take and Take + Confirm. Take + Confirm is Take mode with the take confirm box; Take sends with no box. In Instant mode every press sends at once with no take confirm box, a Diagonal and a Drawn line too. Only Undo still asks.

**Clear** (cell kind):
Cancels the plan the panel has pending. It never changes the router.

**Undo** (cell kind):
Stages the routes that undo the newest take that this instance of the panel made and that nothing has undone yet. It stages them as a Preset press stages its routes. After a take sends them, the next press steps one take further back. Takes from other instances and from the Sode page are left alone. It is greyed when there is nothing left to undo or the route to restore is outside the panel's Rights.

**Fixed destination**:
A panel setting that holds a list of destinations the panel always patches to, at most 16. A panel with it set has no viewed destination to choose: a Source press stages a route to each one. An empty list turns it off.

**Kiosk**:
A panel setting that hides Sode's branding and settings so the page is only the grid.

**Template**:
A saved layout of a panel: its cell kinds, and optionally its settings and cell contents. By default cells come back unassigned. A template is saved to Me or Everyone.

**Artwork**:
The icon or image on a panel cell. A cell has Icon A (an icon or uploaded image) and Icon B (a number 0 to 16 or a letter A to Z). Artwork a cell sets itself wins over Default artwork.

**Text place**:
The setting of a cell with artwork that says where its text is: Hide, Top, Middle or Bottom. Top and Bottom put the text above or below the artwork, and Middle puts it over the dimmed artwork. New artwork starts with Bottom.

**Icon library**:
The install-wide set of SVG and PNG icons that trusted users add, which any cell's Icon A can use. An SVG draws in the cell's text colour and a PNG keeps its colours. It is separate from the vendored icons and from a panel's own pictures.

**Default icons**:
The icons that come with Sode, as the Choose icon picker names them: Icon A's vendored icons and Icon B's numbers and letters. Not the same as Default artwork.

**Uploaded icons**:
The Icon library's icons, as the Choose icon picker names them, under the Default icons.

**Rescan**:
Adds the SVG and PNG files in the Icon library's drop-in directory (`icons/drop-in/`), as Sode does at start. Needs a Trusted user or an Administrator. A file it skips stays and is reported.

**Default artwork**:
Artwork, with a Hide text choice, that a Source, Destination or Preset supplies to every cell that shows it and sets none of its own. One shared set for everyone; setting or clearing one needs a Trusted user or an Administrator.

**Push**:
Copies a panel's saved config to other panels. Each target keeps its own name, id, sharing and fixed destinations. Sode keeps a checkpoint of each target first, so the Push can be put back.

**Checkpoint set**:
One saved layout per panel in a group, so a single Push gives each panel in the group its own layout.

### Interface

**Patch boxes**:
The Source box, the Destination box and the Levels box, where a plan is typed. What they hold is a plan until Confirm.

**Grid popup**:
A grid that opens over the main page to stage several routes and send them in one take. It shows every source and destination in the person's Rights. It is part of the main page, not a panel. Keep it apart from a Grid panel, which is a saved panel.

**Capture status**:
A mode of the Grid popup on the desktop. The picked names decide what Save as preset saves: the routes that they have now. A picked destination gives its routes, and a picked source gives each destination that it feeds. Nothing goes to the router. In Capture status a press on a name picks it. While a preset adds routes, a press on a name adds its routes immediately.

**Last**:
The chip in a patch box that fills it with that box's value from this browser's most recent take. It is per browser and kept across reloads, and the chip is hidden until this browser has made a take.

**Next**:
The chip in a patch box that fills it with the value after Last. That value is the number plus one or the next router name match, as the browser's Next match behavior says. Pressing it again keeps stepping. It is per browser.

**Keyboard mode**:
The state where keys act on History entries instead of the patch boxes. Alt+Shift+k starts and ends it. Esc with empty boxes, or on a History button, also starts it. Any click ends it. While Hide History is on, there is no keyboard mode.

**Hide History**:
A pref for the desktop main page. When it is on, History is hidden. The patch boxes and Presets are then in the middle of the window, below the page header and any banner. Results show under Presets. History shows again while a preset adds takes from it. This browser, Me and Everyone's defaults can set it; the Palette turns it on or off for This browser. The phone layout ignores it.

**Home**:
The main page, with the patch boxes, History and Presets. The Palette shows Home first on every other page. Alt+Shift+h opens Home from every page, and on Home it closes what is open and puts the focus in the Source box.

**Palette**:
A search list of the actions, presets, pages, panels, filter sets and settings a person can use. The Palette character or Ctrl+Shift+P opens it. Picking a preset still needs a Confirm. To search in one category, type its name first, then a space and the search, for example "panel studio". A short form, a part of the name or one typo is also correct ("p", "pnl", "sett", "panle"). The rows of that category come first, and other matches follow under Other matches. A row outside a person's Rights or Role does not show. But a Palette pin stays as a grey row. When such rows match a search, one line gives their count, and Enter on it starts Sign in. Picking it tells why and offers Step in or Request approval. Picking an action or a Settings button does it. Sign in opens the sign-in, and Sign out signs out. A button that opens a dialog opens it where you are. Each action shows one time. Rows that the person uses most come first among equal matches.
_Avoid_: command palette

**Palette pin**:
A Palette row that a person pins to show first, in their own order, when the Palette opens with nothing typed. Pins are kept in Me for a signed-in user, else in This browser.

**Palette character**:
The character that opens the Palette when it is the first one typed in an empty Source or Destination box. It is a setting for Everyone, Me or This browser, and no character turns it off. Type it twice to search for the character itself.

**Topic**:
A top-level group of Settings sections, with a heading band on the page and a branch in the sidebar tree. With v2, Settings has five topics: Preferences, Look and feel, Routers, Access and Server.

**Preferences**:
The Settings topic for a person's own choices, saved to This browser or Me. It holds This browser and My user. Every role sees it.

**Look and feel**:
The Settings topic for how Sode looks and acts on every browser: Everyone's defaults, History, Level colors, Role colors and Confirm and results.

**Routers** / **Access** / **Server**:
The other three Settings topics. Routers holds the Routers list and one block of sections for each router. Access holds the locks, users, API and panel sign-in. Server holds the proxy, Export & Import and the setup wizard.

**Server link**:
The connection between a browser and the Sode server.

**Router link**:
The connection between the Sode server and one router. Each router has its own.

**Healthy** / **Degraded** / **Down**:
The state of Sode as a whole. Healthy means that every Router link is up. Degraded means that one or more Router links are down and one or more are up. Down means that every Router link is down. Keep Down apart from Offline, which is the page state when the Sode server cannot be reached.

**Server run time**:
How long the Sode server has run since it last started. It is not the time of the Server link: a browser can connect long after the start. The hover box and the router list of the status bar show it above the routers.
_Avoid_: server uptime

**Lost link**:
The banner a browser shows when the Server link is down or every Router link is down, naming which one.

**Docs**:
Sode's help pages, at `/docs/`. The word is plural: "the Docs have".
_Avoid_: manual, user manual

**Manual**:
Control by a person, in contrast to automatic control.
_Avoid_: hand mode
