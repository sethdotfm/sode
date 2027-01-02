# Sode reference

The tables and exact rules of Sode: settings, files, keys and variables. The [README](../README.md) has the quickstart. The Docs (`web/docs/`, also in Sode at `/docs/`) explain each job step by step. The [API guide](api.md) has the HTTP API and the [MCP guide](mcp.md) has AI assistants.

In this document: [Deployment](#deployment), [Using it](#using-it), [Keys](#keys), [Settings](#settings), [Data files](#data-files), [Start and stop](#start-and-stop), [Users and locks](#users-and-locks-optional), [Monitoring](#monitoring-uptime-kuma), [Communication log](#communication-log) and [Simulator](#simulator).

## Deployment

The page uses [Belay Lab UI](https://github.com/belaylab/ui) 0.2.5 (ADR 0014). Its files and fonts (`web/vendor/belay-ui`, fonts under the SIL Open Font License) are vendored and embedded. So the page fetches nothing from outside and draws with no internet connection.

A page's HTML has an `ETag` and `Cache-Control: no-cache`, so the browser asks for it on each load and a new build shows at once. The HTML names its scripts, styles, fonts and icons under `/_b/<build>/`. `<build>` is a hash of all the web files. Those answers are `immutable`: the browser keeps them and asks for them again only when the build changes. An address of another build gives the file of this build with `no-store`. Text files (HTML, JS, CSS, SVG) go gzip-compressed to a browser that accepts gzip. Sode compresses each file once, at its first request.

### Behind a proxy

Set `trustedProxies` (`SODE_TRUSTED_PROXIES`) to the proxy's address so history shows real client IPs. The server logs a warning when it sees `X-Forwarded-For` and the setting is empty. The proxy must pass WebSocket connections (`/ws`) and keep them open while idle for at least 15 seconds. The server sends a small heartbeat every 5 seconds. The page treats a connection that has been silent for 15 seconds as dead and reconnects. If the connection has been quiet for more than about 7 seconds, the page refuses a patch ("NOT sent") instead of losing it.

Require HTTPS (Settings > Server > Proxy, `requireHttps`) refuses every request except `/healthz` and `/api/health` unless it comes from an address in `trustedProxies` with `X-Forwarded-Proto: https`. Sode ignores the header from anyone else. Refusals are 403 with a body that says why. While it is on, responses carry `Strict-Transport-Security: max-age=3600`. It will not save with an empty `trustedProxies`. Sode refuses a save that turns it on unless that request itself arrived securely. Turning it on or off writes an `api` row to the Communication Log. If a bad proxy setup locks you out, run `docker compose exec sode /sode -reset-https && docker compose restart sode`.

### Install as an app

Sode is a web app. Use *Install* in Chrome or Edge, or *Add to Home Screen* in Safari on an iPhone or iPad, and it opens in its own window. Chrome and Edge only offer Install over HTTPS or on localhost, so put your TLS proxy in front first. The app name is Sode, with the Sode icon. The app still needs the server to work. On a secure origin, a page that the device opened once also opens while Sode is down (README). It shows its Offline state and connects when Sode comes back.

## Using it

Type a source, Tab, a destination, Tab, levels, Enter, then press the churning confirm key. All keys are in [Keys](#keys).

### Levels

Levels accept `1`, `1-3`, `1,3,5-8` (or `+`), `!1` (all but 1), `1-8!3`, and words: `thru`/`t` for `-`, `not`/`n` for `!`, `and` for `,`. On a phone's number pad `.` is `,` and `..` is `-`. Blank means the default levels. With V + A numbering, `v,a1-a8` also works.

### Several destinations

Press `+` or Ctrl+Enter after each destination instead of Tab. The Destination box then empties, so the next digits start a new search. The match list stays open with the destinations that are left, so you can add more of them. Each row has its own `+`. When no match is left, the whole list opens at the next destination. Enter with an empty box takes and picks no row, unless you moved to one with the arrow keys. Directly after an add, `+` or Ctrl+Enter on the empty box adds the next destination. The box shows which one: "Ctrl+Enter adds:" and a 12 Rec 2 chip. It uses the **Next match behavior** setting, as the Next chip does. That is the next router number, or the next destination with the same name before its number. The phone does the same: after `+` its Destination box empties, shows "+ adds 12 Rec 2" and keeps the matches that are left. With no match left, its list closes. So Cam 1, Tab, Rec 1 and Ctrl+Enter four times, then Enter, takes Cam 1 to Rec 1 to Rec 4. The routes land in History as one Group with **Undo all**.

A list or a range in the Destination box, such as `11-13`, `11,12,13`, `Rec 1-4` or `Rec 1-Rec 4`, shows all its destinations selected in the match list. A range of names can have more name after it. For example, `MV 1-4 PIP 1` gives MV 1 PIP 1 to MV 4 PIP 1. The name after the range can have a second range. `MV 1-4 PIP 1-2` gives MV 1 PIP 1, MV 1 PIP 2, MV 2 PIP 1 and so on to MV 4 PIP 2. A list can have two ranges in one name, not more. A range of numbers has no name after it, so `1-4 PIP 1` is a normal search. A space between a word and its number is optional, so `MV1 PIP1` and `MV 1 PIP 1` are the same. Enter, Tab, `+` or Ctrl+Enter adds them all. The list tells you which numbers or names the router does not have. A destination with a name that starts with the text makes it a normal search. The Source box takes one source: for many routes, use the Grid (Ctrl+e).

Ctrl-click a destination in History, in a Followed by list or in the Destination match list to add it the same way. On a Mac, Cmd-click also adds it. A click without Ctrl fills the box as before.

### Presets

A preset is a saved plan of sources to destinations, fired in one Confirm. **More** on the Presets strip (Ctrl+g) opens the Presets dialog, which lists all presets with a search box. Each route in a preset is a source, destinations and levels. Blank levels mean the default levels. The **Add routes** menu adds routes from the patch boxes, from History or as text. **Save for** is **Me**, **This browser** or **Everyone**. A new preset starts on **Me** when you are signed in, else on **This browser**. Everyone needs a Trusted user or an Administrator, as filter sets do.

**Save as preset** makes a preset from the routes that a Take would send, and sends nothing. It is in the Grid popup and in the three dots menu of a History row. It makes a new preset, or it adds the routes to a preset or replaces its routes. The phone has no button for it: there, use **More** beside Presets, then **New preset**. Its Save for starts as in the Presets dialog. In the Grid popup, **Capture status** makes it save the routes that the picked names have now.

Sode stores presets as numbers, so a rename on the router changes nothing. A number the router no longer has is left out and listed in the Confirm. A preset fires as one take, so it is one Group in History, marked "Preset: name", and Undo all undoes it. Quick search finds it by that name too.

The Presets strip above History shows your first nine presets, in your order, each with its digit. To change the order, drag a preset in the Presets dialog, or press Alt+Up or Alt+Down. A new preset goes at the end. A signed-in user has the same order in each browser; a Guest's order stays in the browser.

A preset is one Confirm of several routes. So Sode sends it the way the **Multi destination** setting of the router says (Settings > Routers, the Takes group). See `fireMode` in [Each entry of routers](#each-entry-of-routers).

### Last take and next

Ctrl+s, Ctrl+d and Ctrl+f fill Source, Destination or Levels from your last take, the last one this browser made. The browser keeps it across reloads and shares it with every tab, and anyone who signs in on that browser sees it. It never expires. A patch sets it, and so does a redo whose routes all share one source and one set of levels. A Group redo with several sources, a Retry and a Preset leave it alone. A browser that has made no take has no last take, so the keys do nothing and the boxes show no Last chip. A kept take whose source or a destination the router no longer has counts as none. A take in History from another browser never fills a box. Each box shows that value as a small chip you can click.

The Next chip and keys also need a take from this browser. Ctrl+Shift+s and Ctrl+Shift+d do the same with the next source and destinations, with every destination shifted, to patch a run in order. For example, Cam 1 to Rec 1 and Rec 5, then Cam 2 to Rec 2 and Rec 6. The Source and Destination boxes each have a small "Next" chip beside "Last" that shows the value. A chip that has nothing to fill is off, and it stays in its place. Press the keys again to keep going (Cam 3, then Cam 4, with more destinations each time) while the boxes still hold the last value. A reload ends the run, and the next press steps from the last take. Settings > This browser > "Next match behavior" picks the next number or the next match of the name's text. When no name matches any more, it falls back to the next number.

### History

History lists every take, shared by all browsers and kept in a log. Undo restores what the router actually had before. In a row's Before panel, and in the steps of a stacked row, each source is a button. The button fills Source with that source and moves on to Destination. On the desktop layout, each level grid in a row or in its Before panel is a button too. It puts its levels in the Levels box and changes nothing else. The grid of a router other than the one in the Levels box is off, and its tip says why. Externals, such as ones from router panels or Companion, appear too, and you can undo them the same way. The three dots menu of a row has **Redo** and **Save as preset**. A Failed row is red and has **Retry**. After a Retry goes through, the row says Resolved and is plain again. A click on the Failed badge takes the red off the row and keeps the badge. Redo takes that line's route again, and the confirm says when the destination already has it. In keyboard mode the key is `r`. Sode marks changes that the router made without an announcement as **found**. Destinations that follow another, such as a multiviewer PiP following a DSM, show as an External follow of the take. Undo leaves them out unless you tick the box in the confirm. Sode does not log routes changed while it was disconnected.

When one destination gets several changes on the same levels, each within 30 seconds of the one before, History shows them as one stacked row. The same time folds quick Protect or Free Protect actions by one person into one row. Settings > This browser > **Stack quick changes in History** sets that time. It is 30 seconds by default, or 10 seconds, 1 minute, 2 minutes or 5 minutes. Off shows every change as its own row. The changes can come from any browser, panel, API client or router panel. The row shows the source the destination had before the first change, then "to" and the source after the last change. Open the row to see each change with its time and a **Restore** button. **Undo** on the row goes back to before the first change. A failed take, an undo, a Group and an External follow always get their own row.

### Home key

Alt+Shift+h (⌥⇧h on a Mac) works on every page and from inside a box or a dialog. On another page it opens Home in the same tab. On Home it closes the Palette, the Grid popup, the open dialog and Settings, then puts the focus in the Source box. It does not clear the patch boxes or the staged routes: Esc does that. Unsaved changes in Settings or the preset editor get the usual warning on the first press. The second press discards them. The panel editor asks if you want to save them, and only your answer discards them. Under the Lock, on a Kiosk panel and during setup it does nothing.

### Scale and Density

Settings > This browser has **Scale** (100, 115, 130 or 150%) and **Density** (1, 2 or 3). Scale makes the whole page bigger or smaller. Density sets the size of the controls: 1 is small, 2 is the default and 3 is large, for touch screens. Your profile and Everyone's defaults can set them too, as for Theme. Panel pages follow the Scale and Density of the person who looks at them. The Palette has **Next scale step** and **Next density step**.

### Hide History

Settings > This browser > **Hide History** hides History on the desktop main page. The patch boxes and Presets then sit in the middle of the window, below the page header and any banner. Results show under Presets and do not move the boxes. There is no keyboard mode while History is hidden: Esc with empty boxes only clears them, and Alt+Shift+k does nothing. When a preset adds takes from History, History shows until the pick ends. Your profile and Everyone's defaults can set it too, as for Theme. The Palette has **Hide History** or **Show History**, which changes it for This browser. The phone layout ignores it.

### Search and filters

The Source and Destination filters above History and the **Filters** button (`/` in keyboard mode) limit what History shows, per browser. Filters can be named sets, shared with everyone from Settings or shared as a link. Click several set buttons in History's header to stack them. Click one again to remove it from the stack. With none left, History shows All. Under Settings > This browser, **Stacked filters behavior** says whether an entry must match all of them, which is the default, or any one. All filters use one small expression language:

| Typed | Matches |
|---|---|
| `65` | number 65 |
| `1-50`, `1 thru 50`, `1 to 50` | numbers 1 to 50 |
| `PIP` | names containing PIP (any case) |
| `'NOT USED'` | names containing that text, read literally (`''` for a quote inside) |
| `"CAM 1"` | the name exactly (any case), so not CAM 10 |
| `/^DSM\d/` | names matching the regex (any case unless flags are given) |
| `!65`, `!PIP`, `not 'PIP'` | excludes |

With two or more routers, a number or a range needs a router. Pick it in **Router for number terms** in the Filters dialog. Terms for a name match on every router.

Commas separate terms. A name matches if it fits any plain term and no `!` term. A filter of only `!` terms matches everything but those.

**Globally hidden destinations** (Settings > Look and feel > History) uses the same language to hide noisy destinations, such as a shader's monitor, from everyone's History. Sode still records them.

## Keys

On a Mac, Option is Alt. Where a row says Ctrl*, a Mac uses Cmd. The other keys use Control on a Mac too. Sode shows the same list on the main page and on a Grid panel with Ctrl+?.

### Main page

| Where | Key | What it does |
|---|---|---|
| Boxes | Tab | Next box |
| Boxes | `+` or Ctrl*+Enter | Add the destination. On the empty box directly after an add: add the next destination |
| Boxes | Ctrl*+click | Add a destination from History or the match list |
| Boxes | Ctrl+s, Ctrl+d, Ctrl+f | Fill the source, destination or levels of the last take |
| Boxes | Ctrl+Shift+s, Ctrl+Shift+d | Fill the next source or destination |
| Boxes | Alt+r | With two or more routers, in the Source or Destination box: change the router of that box. With three or more, it opens the list of the routers |
| Boxes | Enter | Take: the staged routes and the route in the boxes, in one Confirm |
| Boxes | Ctrl*+z, Ctrl*+Shift+z | Undo or redo the last take from this browser. Each press goes one take further |
| Boxes | Ctrl+e | Open or close the Grid popup |
| Boxes | Backspace | In the empty Destination box: take the last added destination back into the box |
| Boxes | Backspace | At the start of a picked name: change the ID. The name goes, and the ID is text |
| Boxes | Esc | Close the match list. Then clear the boxes and the staged routes. Then Keyboard mode |
| Match lists | ↑, ↓, Ctrl*+j, Ctrl*+k | Move through the list |
| Match lists | PgUp, PgDn | Move one page |
| Match lists | Enter or Tab | Pick the highlighted match |
| Presets | Alt+1 to Alt+9 | Open the Confirm of the preset on that key. An empty key does nothing |
| Presets | Alt+Shift+1 to Alt+Shift+9, or Shift+click | Fill the boxes from the preset, no take |
| Presets | Ctrl*+g | Open the Presets dialog |
| Presets dialog | ↑, ↓, Ctrl*+j, Ctrl*+k | Select a preset |
| Presets dialog | Enter, Shift+Enter in the search box | Take the selected preset, or fill the boxes from it |
| Presets dialog | Alt+↑, Alt+↓ | Move the selected preset in the order |
| Presets dialog | Enter, F2 on a route; Delete or Backspace | Edit the route; remove it |
| Presets dialog | Esc | Clear the search, then close |
| Grid popup | Arrows, `h` `j` `k` `l` | Move the cursor |
| Grid popup | Space | On a name: pick it. On a crosspoint: stage the route, or the Diagonal of the picks |
| Grid popup | `v` | Draw a line from the cursor. Space stages it |
| Grid popup | Enter | Take: the staged routes and the route in the boxes, in one Confirm |
| Grid popup | `s`, `d`, `f` | Source search, Destination search, Levels box |
| Grid popup | `u`, Ctrl*+z, Ctrl*+Shift+z | Undo the last take from this browser; redo it |
| Grid popup | Esc | Remove the line, then the search, then the picks, then close. The staged routes stay |
| Preset editor | Enter in the Patch boxes | Add the routes to the preset |
| Anywhere | Alt+Shift+h | Home (see [Home key](#home-key)) |
| Anywhere | Ctrl+Shift+p | Palette. Firefox on Windows and Linux keeps this key, so there type the Palette character first in an empty box |
| Anywhere | Ctrl+, | Settings |
| Anywhere | Ctrl+l | Lock |
| Anywhere | Ctrl+Shift+l | Sign out, after a Confirm. While stepped in: Step out |
| Anywhere | Alt+Shift+t | Theme, light or dark. Not under the Lock |
| Anywhere | F1 | Docs, in a new tab, at the topic of the open dialog or of the part with the focus. Works on every page but a panel |
| Anywhere | Ctrl+? | The list of keys |
| Settings | Ctrl*+j, Ctrl*+k | Next or previous search result or section |
| Settings | Esc | Clear the search box with the focus, then close Settings |

### Keyboard mode

| Key | What it does |
|---|---|
| Esc with empty boxes, or Alt+Shift+k | Start. Alt+Shift+k and a click end it |
| `j`, `k`, ↓, ↑ | Next or previous row |
| Shift+j, Shift+↓ | Next group |
| Shift+k, Shift+↑ | Latest take |
| `l`, →, Enter | Open the row |
| `h`, ←, Shift+Enter | Close the row |
| `u` | Undo |
| `r` | Retry a Failed take, or redo any other |
| `x`, Shift+x | Protect the destination in the boxes, or free Sode's Protect on it (Source box empty) |
| `p` | Go to the preset chips. ← and → move, Enter opens, Esc goes back |
| `s`, `d`, `f` | Go to the Source, Destination or Levels box |
| Shift+s, Shift+d | Go to the Source or Destination search box over History |
| Enter, Shift+Enter | In a History search box: next or previous match. With its list open, Enter picks from it |
| Ctrl+/ | In a History search box: change between Find and Filter |
| `/` | Filters |
| `,` | Settings |
| `?` | The list of keys |
| Esc | Back to Source, at the top of the page |

### Palette

| Key | What it does |
|---|---|
| Enter | Open the row. A preset still asks for a Confirm |
| Shift+Enter | Fill the boxes from a preset, or add a filter set to the stack |
| Alt+p | Pin or unpin the row |
| Alt+↑, Alt+↓ | Move a pin |
| `>` | First in an empty Source or Destination box: open the Palette. Settings > This browser sets the character |
| Esc | Clear the search, then back one step, then close |
| Backspace | In the empty box: back one step. It does not close the Palette |

### Grid panels

| Where | Key | What it does |
|---|---|---|
| Grid | Arrows, `h` `j` `k` `l` | Move the cursor |
| Grid | PgUp, PgDn, Alt+arrows | Move one window |
| Grid | Home, End | The first source and destination; the last destination |
| Grid | Ctrl*+Home, Ctrl*+End | The first or last source |
| Source and Destination bars | Space, `x` | Pick the name; add it to the picks or remove it |
| Source and Destination bars | Shift+move | Pick a range along the bar |
| Crosspoints | Space | Stage the route, or the Diagonal of the picks. Press again to take |
| Crosspoints | Shift+move | Pick the names that the cursor crosses: sources for a move across, destinations for a move up or down |
| Crosspoints | `v` | Draw a line. Space stages it |
| Crosspoints | Enter | Take the staged routes |
| Crosspoints | Delete, Backspace, right-click, Alt+click | Remove one staged route |
| Crosspoints | `g`, Shift+g | Go to the source of the row; go to the next destination that has the source |
| Crosspoints | `u` | Stage the Undo of this panel |
| Crosspoints | `f` | Levels box |
| Crosspoints | Esc | Remove the Drawn line. Press again to clear the search, then the picks, then the staged routes |
| Find | `s`, `d` | Source or Destination search box |
| Find | Enter, Shift+Enter, Ctrl*+j, Ctrl*+k, or `n`, Shift+n on the grid | Next or previous match |
| Find | Ctrl+/ | Change between Find and Filter |
| Find | Tab | The other search box |
| Find | Esc | Go back to the cursor. The box keeps its text. Press again to clear it |
| Anywhere | `?`, Ctrl+? | The list of keys |
| Anywhere | Alt+Shift+h | Home. Not on a Kiosk panel |
| Anywhere | Alt+Shift+t | Theme, light or dark. Not under the Lock, on a Kiosk panel, or on a panel with its own theme |
| Anywhere | Ctrl+Shift+p | Palette, as your own sign-in. Not on a Kiosk panel |
| Anywhere | Ctrl+Shift+l | Sign out, after a Confirm. While stepped in: Step out. Not on a Kiosk panel |

### Panels page and panel editor

| Where | Key | What it does |
|---|---|---|
| Panels page | Ctrl*+j, Ctrl*+k | Next or previous panel |
| Panels page | Ctrl*+Enter | Open the panel |
| Panels page | Ctrl*+e | Edit the panel |
| Editor | Ctrl*+s | Save |
| Editor | Ctrl*+a, Ctrl*+c, Ctrl*+x, Ctrl*+v | Select all, copy, cut, paste |
| Editor | Ctrl*+z, Ctrl*+Shift+z | Undo or redo an edit |
| Editor | Arrows, Shift+arrows | Move the selection, or make it larger |
| Editor | Enter | Open the menu of the cell |
| Editor | Delete, Backspace | Clear the cells |
| Editor | Esc | Select nothing |

## Settings

Open Settings with the **Settings** button at the bottom of the page. Sode stores them in `/data/config.yaml`. A save applies immediately. Changes to the router address, matrix, levels, level offset or name options reconnect that router and read its names and routes again.

### Environment variables

The first table is for the process. These values are in no file and not in Settings. Restart Sode after a change.

| Variable | Default | Meaning |
|---|---|---|
| `SODE_LISTEN` | `:8080` | Address and port that Sode listens on |
| `SODE_CONFIG` | none; `/data/config.yaml` in the image | The config file. The other data files go in the same directory. Without it, see [Not saved](#not-saved) |
| `SODE_HISTORY` | none; `/data/history.jsonl` in the image | The History file |
| `SODE_HISTORY_MB` | `128` | Limit of the History files in MB, a whole number of 1 or more |
| `SODE_COMMLOG` | none; `/data/sent.jsonl` in the image | The Communication Log file for router messages. The event rows are in a file beside it (`sent.events.jsonl`). Without it, the last 20,000 rows stay in memory |
| `SODE_COMMLOG_MB` | `64` | Limit of `sent.jsonl` and `sent.1.jsonl` together in MB, a whole number of 1 or more |
| `SODE_UPTIME` | none; `/data/uptime.jsonl` in the image | The router uptime file. Without it, the uptime stays in memory |
| `SODE_SETTINGS_SAVES` | none; `/data/settings-saves.jsonl` in the image | The Settings saves record |
| `SODE_DEBUG` | off | `true` writes all SW-P-08 traffic to the server output in hex |
| `SODE_SETUP_CODE` | none | A code that the setup wizard asks for. The flag `-setup-code` wins |
| `SODE_ALLOWED_HOSTS` | none | The host names that Sode answers. The flag `-allowed-hosts` wins |

The second table fills the config. With `SODE_CONFIG` set and no config file yet, Sode opens the setup wizard and these values fill its fields. Its Finish writes the file, and after that the file wins and Sode does not use them. Without `SODE_CONFIG`, Sode reads them at each start. A key in the second column is in a router entry when the row says "router". The [Keys of config.yaml](#keys-of-configyaml) give the default and the meaning.

| Variable | Key it fills |
|---|---|
| `SODE_ROUTER` | `address` (router) |
| `SODE_MATRIX` | `matrix` (router) |
| `SODE_LEVEL_COUNT` | `levels` (router) |
| `SODE_LEVEL_WIRE_OFFSET` | `levelOffset` (router) |
| `SODE_LEVEL_NUMBERING` | `levelNumbering` (router) |
| `SODE_DEFAULT_LEVELS` | `defaultLevels` (router) |
| `SODE_NUM_OFFSET` | `numberOffset` (router) |
| `SODE_NAME_LEN` | `nameLength` (router) |
| `SODE_NAMES` | `nameRequests` (router) |
| `SODE_NAME_REREAD_S` | `nameRereadSeconds` (router) |
| `SODE_TALLY_RESYNC_S` | `routeRereadSeconds` (router) |
| `SODE_FIRE_MODE` | `fireMode` (router) |
| `SODE_SALVO_GROUP` | `salvoGroup` (router) |
| `SODE_CONFIRM_LOCKOUT_MS` | `confirmLockoutMs` |
| `SODE_CONFIRM_ENTER` | `confirmEnter` |
| `SODE_RESULT_DISMISS_S` | `resultDismissSeconds` |
| `SODE_TIE_HOP_WEIGHT` | `tieHopWeight` |
| `SODE_TRUSTED_PROXIES` | `trustedProxies`, separated by commas |
| `SODE_MAX_PIN_LEN` | `maxPinLen` |
| `SODE_ACCESS_PRESET` | Many: an [Access preset](#access-presets), `open`, `standard` or `secured`. The full names also work |

**Setup code.** While setup is pending, any browser can run the setup wizard. Setup is pending on a first start, and after a v1 install moves to `/data/v1/`. With a code set, the wizard asks for it before it starts. The compose files need a code: with none, Docker Compose stops and says "Set SODE_SETUP_CODE". Put it in a file `.env` beside `compose.yaml`. A browser without the code cannot run setup, take control of it or restore a backup. Wrong codes wait as wrong PINs do. Use the variable, because other users of the host can see a flag in the process list.

**Allowed hosts.** Give the names and addresses that people use to open Sode, separated by commas, for example `sode.example.com,10.0.0.20`. Do not add a scheme, port or path. Sode then refuses a request whose `Host` header names another host, which stops DNS rebinding. `/healthz` and `/api/health` stay open. A proxy must pass the original `Host` header; nginx needs `proxy_set_header Host $host;`.

### Keys of config.yaml

Change settings in Sode, not in the file. If you edit the file by hand, stop Sode first: a save writes the whole file again. Sode keeps a key that it does not know. A short file:

```yaml
format: 2
installUid: 3b8e05c1d29a7f44
routers:
  - uid: 7f3c9a1e2b4d5f60
    prefix: A
    title: Studio Ultrix
    address: 10.0.0.50:8910
    matrix: 0
    levels: 17
statusLabel: address
```

#### Top level

| Key | Default | Meaning and limits |
|---|---|---|
| `format` | `2` | The version of the file. A file without it is not a v2 file (see [Start and stop](#start-and-stop)) |
| `installUid` | made at the first start | Names this install. It never changes, not even with an import. Item links carry it |
| `routers` | one empty router | Every router, in the order of Settings > Routers. The first one is the default router |
| `statusLabel` | `address` | The text next to the Routers icon in the status bar: `address`, `name` or `none` |
| `confirmLockoutMs` | `500` | How long the Confirm ignores its key after it opens, 0 to 10000 ms |
| `confirmEnter` | `false` | Enter also confirms |
| `resultDismissSeconds` | `8` | A success banner closes after this many seconds, 1 to 3600. 0 keeps it open. A failure always stays |
| `trustedProxies` | empty | IP addresses or CIDRs of your proxy. Sode believes `X-Forwarded-For` from these only |
| `requireHttps` | `false` | Refuse a request that did not arrive over HTTPS (see [Behind a proxy](#behind-a-proxy)) |
| `hiddenDsts` | empty | Globally hidden destinations, a filter expression of up to 500 characters |
| `hiddenDstsRouter` | empty | The `uid` of the router that numbers in `hiddenDsts` mean |
| `filterSets` | empty | Everyone filter sets, at most 30 and 48 KiB |
| `presets` | empty | Everyone presets, at most 30 and 48 KiB |
| `tieLines` | empty | Tie lines, at most 200. They need two or more routers |
| `tieHopWeight` | `1` | The cost of each hop that changes a tie line, 0 to 100, added to the number of Affected destinations |
| `levelColors` | empty | A list of `#rrggbb`, one for each level from level 1. Blank keeps the default color |
| `sourceColor`, `destinationColor`, `presetColor`, `takeColor` | empty | Role colors, `#rrggbb`. Blank keeps the usual color. Words on the color are black or white, at a contrast of 4.5:1 or more |
| `browserDefaults` | see below | What a browser uses until a person chooses |
| `users` | empty | Up to 12 users |
| `newUserDefaults` | both off | The boxes that a new user starts with |
| `locks` | all off | The page locks |
| `autoLockMinutes` | `0` | Idle minutes before the Lock, up to 1440. 0 is never |
| `pinWaits` | `true` | Wait after wrong PINs |
| `maxPinLen` | `8` | Longest user PIN, 4 to 12 digits |
| `guestRole` | `standard` | The Role of a Guest: `standard` or `trusted` |
| `guestRights` | no limits | The Rights of a Guest and of a call with no key |
| `guestApiScopes` | `names`, `tally`, `protected`, `status` | The Keyless scopes |
| `api` | see below | The API settings |
| `apiClients` | empty | At most 12 clients of an Administrator, and 12 for each user. Clients of panels do not count |
| `publicPanels` | `true` | Public panels allowed. When off, no panel opens without a sign-in or a key |
| `newPanelActs` | `public` | The Authentication mode that a new panel starts with: `session`, `api`, `both` or `public` |
| `scheduledBackup` | `true` | Make a [scheduled backup](#scheduled-backup) each night |
| `backupKeep` | `14` | How many scheduled backups Sode keeps, 1 to 100 |
| `end` | `true` | The last line that Sode writes, so that it can see a file that was cut. Keep it at the end (see [Start and stop](#start-and-stop)) |

#### Each entry of routers

| Key | Default | Meaning and limits |
|---|---|---|
| `uid` | made with the router | Hidden. It never changes, not even with the address |
| `prefix` | `A` for the first | One or two letters A to Z. Sode hides it while there is one router |
| `title` | empty | The router title, up to 32 characters |
| `address` | empty | `host:port`. Empty leaves the router idle |
| `matrix` | `0` | SW-P-08 matrix, 0 to 15 with `std` names or with `native`, else 0 to 255 |
| `levels` | `17` | Number of levels, 1 to 256. Level + offset must stay in 0 to 255. Level 1 is video, the rest audio |
| `levelOffset` | `-1` | The router's level number is level + offset. `-1` puts level 1 on the router's level 0 |
| `levelNumbering` | `1` | How levels show and how you type them: `1` (1 to 17), `0` (0 to 16) or `va` (V, 1 to 16) |
| `defaultLevels` | empty | The levels of a blank Levels box, always 1-based here. Empty is every level, also after the count changes |
| `numberOffset` | `1` | Added to router numbers for display, 0 or 1. The Ultrix shows 1-based numbers |
| `nameLength` | `12` | Name length to ask for: 4, 8, 12 or 16 |
| `nameRequests` | `std` | `std` (cmd 100 and 102) or `ext` (cmd 228 and 230) |
| `nameRereadSeconds` | `60` | Read the names again this often, 10 to 86400. 0 is off |
| `routeRereadSeconds` | `300` | Read all routes and Protects again this often, 30 to 86400. 0 is off |
| `fireMode` | `sequential` | How Sode sends a Confirm of several routes: `sequential`, one connect after another, or `native`, the router's own salvos (see below) |
| `salvoGroup` | `127` | The router's salvo group for `native`, 0 to 127. All controllers share the staged list, so use a group that nothing else uses |
| `protectDevice` | `0` | The device number of Sode's Protects, up to 4095. 0 turns them off. Panel IDs use the same numbers and the router does not check the sender, so use a number that no panel has |

With `native`, Sode uses a SW-P-08 group send: cmd 120 or 248 to stage, then 121. The router must support it, and the Ross Ultrix does. On an Ultrix, 51 crosspoints took about 210 ms this way and about 840 ms as ordinary connects. If the router does not acknowledge the group send, Sode clears the group and sends the takes one after another.

In Router salvo mode, Settings and the setup wizard show the Router salvo group in place of a `protectDevice` of 0. The wizard saves that number. Settings saves it only with another change to that router.

#### browserDefaults

| Key | Default | Values |
|---|---|---|
| `theme` | `system` | `system`, `light` or `dark` |
| `scale` | `"100"` | `"100"`, `"115"`, `"130"` or `"150"` (percent) |
| `density` | `"2"` | `"1"` (small), `"2"` or `"3"` (large) |
| `layout` | `auto` | `auto`, `phone` or `desktop` |
| `clock` | `"24"` | `"24"`, `"12"` or `locale` |
| `flip` | `false` | Destination before source |
| `hideHistory` | `false` | Hide History on the desktop main page |
| `scrollTop` | `true` | Scroll to top on focus |
| `searchFilters` | `false` | Search in History uses filters |
| `setStack` | `and` | Stacked filters behavior: `and` or `or` |
| `nextMode` | `number` | Next match behavior: `number` or `fuzzy` |
| `stackGap` | `"30"` | Seconds to stack quick changes in History: `"0"` (off), `"10"`, `"30"`, `"60"`, `"120"` or `"300"` |
| `paletteChar` | `">"` | One of `>~!/;:=#@$%^&*\|?<_()[]{}§°¬£€¤`, or `off` |

#### locks

| Key | Default | Meaning |
|---|---|---|
| `main` | `false` | Lock the main page |
| `log` | `false` | Lock the Communication Log |
| `panel` | `false` | Lock the panel pages |

#### newUserDefaults

| Key | Default | Meaning |
|---|---|---|
| `persistent` | `false` | A new user has Never sign out |
| `noAutoLock` | `false` | A new user has No auto-lock |

#### api

| Key | Default | Meaning |
|---|---|---|
| `rateLimit` | `600` | Requests in a minute for each key. 0 is no limit |
| `takeCap` | `4` | API takes in flight at one time |
| `guestEnabled` | `false` | Keyless API: a call with no key gets in |
| `logReads` | `false` | Log API reads: one `api` row for each read |
| `assistantTakes` | `false` | An assistant key can use its `take` scope |

#### Each entry of users

| Key | Default | Meaning |
|---|---|---|
| `id` | made with the user | Hidden. It stays through a rename |
| `name` | | Up to 24 characters |
| `pin`, `len` | none | The PIN hash and the PIN length. Set a PIN in Sode, not here |
| `pinNeeded` | `false` | The user keeps the Role for when they set a PIN |
| `role` | | `standard`, `trusted` or `administrator` |
| `persistent` | `false` | Never sign out |
| `noAutoLock` | `false` | No auto-lock |
| `rights` | no limits | The user's Rights |
| `profile` | empty | What the user saved for Me, at most 48 KiB |

#### profile of a user

| Key | Meaning |
|---|---|
| `prefs` | The user's own values of `browserDefaults` |
| `filterSets`, `presets` | Saved for Me, in the form of the top-level lists |
| `presetOrder` | The order of the presets, up to 200 |
| `palettePicks` | The last Palette picks, up to 5 |
| `palettePins` | The Palette pins, up to 24 |

#### Each entry of apiClients

| Key | Meaning |
|---|---|
| `name` | The name of the client |
| `scopes` | Its scopes ([api.md](api.md), Scopes) |
| `rights` | Its Rights |
| `panel` | The id of the panel that the client belongs to |
| `owner` | The `id` of the user who owns the client. Empty for an Administrator's client |
| `networks` | CIDRs that its keys work from. Empty is anywhere |

#### rights and guestRights

A key that is not there sets no limit, but for `protect`. An empty list allows nothing.

| Key | Meaning |
|---|---|
| `sources`, `dsts` | The allowed sources and destinations |
| `allSourcesOn`, `allDstsOn` | The `uid` of each router on which all sources or destinations are allowed |
| `levels` | The allowed levels, for each router `uid` |
| `presets` | The ids of the allowed Everyone presets |
| `protect` | `true` allows Protects and `false` does not. Without the key, a Trusted user and an Administrator can Protect; a Standard user and an API client cannot |
| `tieLines` | `false` takes away Use tie lines |
| `visibility` | `readonly` shows what is outside the Rights; `hidden` does not |

#### Each entry of presets

| Key | Meaning |
|---|---|
| `id` | Hidden. It stays through a rename |
| `name` | The preset name |
| `items` | The routes, at most 100 sources and 200 destinations in all |
| `broken`, `moved` | Marks that Sode sets: items that are gone, and names that moved |

#### Each entry of items

| Key | Meaning |
|---|---|
| `src` | One source |
| `dsts` | Its destinations, at most 100 |
| `levels` | Levels, 1 to 256. Empty is the default levels |
| `ties` | The ids of the tie lines of a route across routers, at most 8 |

#### Each entry of filterSets

| Key | Meaning |
|---|---|
| `id`, `name` | The hidden id and the name |
| `router` | The router `uid` that number terms mean |
| `src`, `dst` | Filter expressions, up to 500 characters each |
| `sode`, `ext` | Show takes from Sode; show Externals |
| `hidden` | Show the globally hidden destinations |
| `broken` | A mark that Sode sets |

#### Each entry of tieLines

| Key | Meaning |
|---|---|
| `id` | Hidden. Presets and panels store it |
| `name` | The Tie line name, unique, up to 32 characters. Sode fills a blank one from the source name |
| `from` | A destination, the upstream end |
| `to` | A source on another router, the downstream end |
| `moved` | A mark that Sode sets when a name on the router changed |

#### A source or a destination

| Key | Meaning |
|---|---|
| `router` | The router `uid` |
| `n` | The number on the router, from 0 |
| `shown` | The number as people see it. Only an export file has it, and an import does not read it |
| `name` | The name at the last save |

### Access presets

An Access preset sets these at one time (Settings > Access > Locks, the setup wizard or `SODE_ACCESS_PRESET`). It also sets the auto-lock to never. It is a start: change each setting after it. An unknown name in `SODE_ACCESS_PRESET` stops the first start. Without `SODE_CONFIG`, the page locks stay off.

| Setting | Open access | Standard access | Secured access |
|---|---|---|---|
| Page locks | none | none | main page and panels |
| Guest role | Trusted user | Standard user | Standard user |
| Wait after wrong PINs | off | on | on |
| Keyless API | on: names, tally, protected, status, presets and take | on: names, tally, protected and status | off |
| Public panels allowed | on | on | off |
| Mode for new panels | Public | Public | User |
| New users | Never sign out, No auto-lock | Never sign out, No auto-lock | neither |
| Use tie lines for a Guest | on | off | off |

### Not saved

Without `SODE_CONFIG`, Sode reads its settings from the `SODE_*` variables and keeps every change in memory only. The main page shows a yellow Not saved banner, on a phone too. There is no setup wizard. Until you add a user, every browser is an Administrator and no lock or PIN recheck applies. `SODE_ACCESS_PRESET` writes its preset, but the page locks stay off. The first user you add must be an Administrator with a PIN. A restart starts empty again. Item links and paired panels from before the restart stop working.

To fix it, set `SODE_CONFIG` to a file on a volume that Sode keeps, for example `/data/config.yaml` (the image sets this), and restart Sode. The setup wizard then runs, and the `SODE_*` variables fill its fields.

### No Administrator

Sode always keeps one Administrator with a PIN. Use this command if no Administrator knows their PIN, or if a hand-edited config file has users but no Administrator. Run it on the machine that runs Sode, in the directory with its compose file:

```sh
docker compose exec sode /sode -make-administrator "NAME" && docker compose restart sode
```

It asks for a new PIN on the terminal, and the PIN does not show as you type it (Linux and macOS). The user named NAME (any case) becomes an Administrator with that PIN. A name that no user has adds a new Administrator, if Sode has fewer than 12 users. At 12 users, give the name of a user that exists. The command refuses a PIN that breaks the PIN rules. To pipe the PIN in, use `echo 1234 | docker compose exec -T sode /sode -make-administrator "NAME"`. Restart Sode at once: until the restart, the running server keeps its old user list, and a save from it writes the old list back. That user's API keys end at the restart, as for any PIN change.

A config with users and no Administrator still starts. Sode refuses every Administrator action and names the command in the refusal. The main page shows a banner with the command. The phone layout of the main page does not show the banner, but Settings on the phone shows it.

## Data files

All of Sode's data is in the directory of the config file, `/data` in the image. Back up that directory, or use **Back up everything** (see [Export and import](#export-and-import)). Files are mode 0600. Without `SODE_CONFIG`, all but the four log files stay in memory only.

| File | What it holds | Limit |
|---|---|---|
| `config.yaml` | The settings, users, presets, filter sets, tie lines and API clients | |
| `config.yaml.prev` | The config before the last save | one |
| `config.yaml.before-<version>` | The config at the first start of that release, for a rollback | one for each release |
| `config.yaml.unknown-<UTC time>` | A copy of a config with keys that this release does not know, as after a rollback | Sode never removes it |
| `history.jsonl`, `history.1.jsonl` | History | 128 MB together (`SODE_HISTORY_MB`), more than 400,000 entries. When full, the oldest half goes |
| `history.jsonl.base` | The number of the next entry after a clear. Keep it with the other two | |
| `sent.jsonl`, `sent.1.jsonl` | The router messages of the Communication Log | 64 MB together (`SODE_COMMLOG_MB`). When full, the oldest half goes |
| `sent.jsonl.lost` | The count of log rows that are not on the disk, so that the next start can tell of them. | |
| `sent.events.jsonl` | The event rows of the Communication Log, such as sign-ins, keys and exports | 365 days and 64 MB. See [Communication log](#communication-log) |
| `settings-saves.jsonl` | The Settings saves record | 365 days and 5 MB |
| `uptime.jsonl` | The router uptime of the first router | 365 days and 5 MB |
| `uptime.jsonl.uid-<uid>` | The uptime of each other router | 365 days and 5 MB each. It goes with the router |
| `uptime.jsonl.alive`, `uptime.jsonl.router` | The time Sode was last alive; the router of the main file | |
| `tokens.json` | Hashes of the sign-ins | 8 for each user. One not used for 90 days ends, or for 48 hours when the sign-in is for one tab |
| `keys.json` | Hashes of the API keys | 50 for each user, 200 for each client |
| `keys-ended.json` | Keys that ended, so an old key gets the right error | 1024 |
| `protects.json` | The Protects that Sode set | |
| `followup.json` | What a stopped save or import must still complete | |
| `names/<uid>.yaml` | The last names of each router, for a start without the router | |
| `names/tielines.changes.yaml` | The last change of each tie line | |
| `panels/<id>.yaml` | One panel | 500 panels, up to 24 by 24 squares |
| `panels/<id>.art/` | The images of the panel | 2 MB and 1024 by 1024 pixels each, 64 MB for a panel |
| `panels/<id>.checkpoints` | Its Checkpoints | 10, the oldest goes first |
| `panelsets/` | Checkpoint sets | 200 |
| `templates/` | Panel templates | 200, and 50 for each user |
| `panelwatch.yaml` | The panels that Sode watches | |
| `artdefaults.yaml`, `artdefaults.art/` | Default artwork | 2000 entries, 64 MB |
| `icons.yaml`, `icons/` | The Icon library (see [Icon library files](#icon-library-files)) | 64 MB |
| `inbox/` | Copies that users send to each other | 100 waiting for each user, 30 days |
| `backups/` | The [scheduled backups](#scheduled-backup) | The newest 14 (`backupKeep`) |
| `import-staging/` | An import in progress. Sode empties it at start | |
| `v1/` | The files of a v1 install (see [Start and stop](#start-and-stop)) | |

The config and its copies hold PIN hashes, so copy them with care. A failed backup of the config is a line in the server output, and it does not stop a save or a start.

#### Scheduled backup

At 03:00 each night, Sode writes the file of **Back up everything** to `backups/sode-backup-<UTC time>.zip`. The time is in the time zone of the server. The image uses UTC, and the variable `TZ` changes it, for example `TZ=Europe/Berlin`. When Sode was off at that time, it makes the backup a minute after its start. A new install gets its first one a minute after the setup.

Settings > Server > Scheduled backup turns it off, sets how many Sode keeps, and downloads or restores one. Only an Administrator sees it. A download asks for the PIN, since the file holds PIN hashes. **Restore…** opens the file in the Import tab with Replace import. A backup has no History, no logs and no This browser settings. Sode never sends it to a different computer, and it is on the same disk as the data. So download one from time to time.

Sode makes no backup when the free space is less than two times the last one. When a backup fails, the last good one stays. The Server status shows it to an Administrator, the Communication Log has a row, and Sode tries again each hour. Sode deletes only files with its own backup names. Without `SODE_CONFIG` there is no scheduled backup.

**History is not saved.** When Sode cannot write the History file, for example on a full disk, takes still work. The main page and `/log` show **History is not saved** with the reason and the count of entries that are only in memory. Sode tries again every 10 seconds. A restart before that loses the entries. At most 50,000 entries wait in memory. After that the oldest ones go, and a row in the Communication Log says so.

**Communication Log is not saved.** The same banner tells when the Communication Log or the Settings saves record cannot be written. Event rows and Settings saves rows wait in memory, 5,000 at most, and go in when the disk works again. Sode tries each second. Router messages do not wait, so they are lost. A `logSaved` or `logLost` row then says how many rows waited and how many are lost. After a restart, a `logLost` row says how many rows the earlier run lost.

**Damaged files.** Sode does not delete a file that it cannot use:

| What | What Sode does |
|---|---|
| A log file with content that does not fit | Keeps it with `.bad-` and the time after its name, and starts a new one |
| A History file with damaged lines | Keeps the lines in the file, and History does not show them |
| A Settings saves record or an uptime file with damaged lines | Keeps a copy with `.damaged-` and the time, and takes the lines out |
| A different data file that is damaged | Keeps it with `.damaged-` and the UTC time after its name, and starts with an empty one |
| A data file with some records that do not fit | Keeps a copy with `.damaged-` and the time, and uses the records that fit |
| A damaged `keys-ended.json` | Does not start, and names the file |
| A data file that it cannot read, for example with wrong permissions | Does not start, and names the file |

The `start` row of the Communication Log names each such file.

## Start and stop

| At start | What Sode does |
|---|---|
| `SODE_CONFIG` names no file, or an empty one | Opens the setup wizard. Nothing is saved before Finish |
| The same, or a file with no users, but `config.yaml.prev` has users or History has takes | Keeps setup shut, and the page says so. Put `config.yaml.prev` or another good copy in the place of `config.yaml`. To restore a backup or to set up Sode again, set `SODE_SETUP_CODE` |
| `config.yaml` has no `end: true`, and `config.yaml.prev` has it | Stops, and changes no file: the end of `config.yaml` is gone. Put `config.yaml.prev` or another good copy in its place. If the file is whole, add the line `end: true` at its end |
| `config.yaml` is from v1 | Moves the v1 files into `/data/v1/` (`v1-2` when that is there) and opens the setup wizard |
| `config.yaml` has no `format` and is not from v1 | Stops, and tells you to add the line `format: 2` |
| `config.yaml` has a newer `format` | Stops. Use the release that wrote it |
| A value in the config or in a variable is not valid | Stops, and names each one |
| The port is in use | Stops |

With each stop, the reason is the last line of the server output (`docker compose logs sode`), and the exit code is 1. On a normal stop (SIGTERM or Ctrl+C), Sode waits up to 8 seconds for takes and saves in progress.

| Flag | What it does |
|---|---|
| `-make-administrator NAME` | See [No Administrator](#no-administrator) |
| `-reset-https` | Turns Require HTTPS off in the config file. Restart Sode after it |
| `-setup-code CODE` | As `SODE_SETUP_CODE` |
| `-allowed-hosts LIST` | As `SODE_ALLOWED_HOSTS` |
| `-healthcheck` | Asks the running Sode for `/healthz`. Exit code 0 is up and 1 is down. The image uses it |

## Users and locks (optional)

The setup wizard makes the first Administrator. Settings > Access > Users has a Manage users button that opens its own dialog. Its changes save with the Save button of Settings. There you add people, each with a name and a 4-12 digit PIN. Two users can have the same PIN.

Every sign-in asks for the name, then the PIN. The name box finds a user as you type and lists every user. Pick a name with the arrow keys and Enter, or click it. The browser remembers the last name. The Lock of a signed-in user asks for the PIN only.

The Rights tab has a No auto-lock box for a user who runs a wall browser that the idle auto-lock must skip. Only an Administrator sets it, and the Lock button still works for that user. Manage users also has an API clients tab and a Rights tab. Rights limit which sources, destinations, levels and presets a user, an API client or Guest can command, for the browser and the API alike. With two or more routers, each router has its own limits for sources, destinations and levels. A new router has no sources or destinations for a user with a limit, until an Administrator allows them. A row's **Edit rights** button opens that user in the Rights tab, and the Save button of Settings sends it all. A user's own API keys are under Settings > Preferences > My user, in **My API keys**.

Settings > Access > Locks turns on locks per page type, for the main screen, the Communication Log and the panel pages, and sets the idle auto-lock. Only an Administrator changes them, like the rest of Locks. A locked page opens behind a lock screen with a number pad. It opens the moment the typed PIN matches, with no Enter. The server enforces locks per WebSocket connection.

Until a connection signs in as a user, the server refuses its takes, name re-reads and history clearing. On the log page, it also refuses reads of the Communication Log and uptime graph. A save of shared settings, Everyone filter sets and Everyone presets needs a Trusted user or an Administrator. A save of users needs an Administrator. `/healthz` and `/api/health` stay open. The user's name replaces the IP in history and in the log. Only an Administrator gets the address of a browser with nobody signed in. Each other page and every API key gets "a browser". With no users set up, each page gets the address.

- **Lock again.** Press Ctrl+L, or open the Lock drop-down in the corner and pick Lock, or use Lock in Settings > Preferences > My user. With a user signed in, that raises the Lock and keeps the session. The server holds it, so a reload or a reconnect shows the PIN pad again. Sode sends nothing to the router from that session until the same user's PIN resumes it. Another user's PIN does not resume it and counts as a wrong try. Other tabs of the same session lock and resume with it. **Sign out** on the Lock ends the session and revokes its tokens. The idle minutes set in Settings (0 means never) raise the same Lock for every signed-in user, Never sign out users included. The one exception is a user marked No auto-lock. It never signs anyone out, and their PIN resumes the session with nothing lost. The page runs that timer, and the server holds the Lock it raises. A dropped connection of a user who is not signed in for good also locks, since that sign-in belongs to the connection.
- **Roles.** Each user has a Role in Manage users: Standard user, Trusted user or Administrator. A Trusted user can save the shared settings of Look and feel that a Trusted user edits, Everyone filter sets and Everyone presets. Only an Administrator can clear history, change users, API clients and locks, or change anything that reconnects or weakens a guard. That covers the router address, matrix, levels or level offset, and how names are read. It also covers the fire mode and the router's salvo group, trusted proxies and the Wait after wrong PINs switch. A Role change applies immediately. A user without a PIN acts as a Standard user, or as the Guest role when that is higher. Their Rights are no wider than Guest Rights.
- **Never sign out.** A user marked Never sign out gets a random session token when they sign in. The browser keeps it in localStorage. The server keeps only its hash in `tokens.json` next to the config file, up to 8 per user. Past that it drops the oldest. A token not used for 90 days expires, and a page that stays connected counts as using it. A reload or a dropped connection does not sign them out, and the idle timer locks them without signing them out. If you tick the box while they are already signed in, or they change their own PIN, their open page gets a token immediately. As a result, the next reload keeps them in. Sign out revokes the token. Lock and Ctrl+L keep it and mark the session locked, so the next reload still shows the PIN pad. Changing that user's PIN, removing the user or unticking the box ends every one of their sessions. A wall panel signs in one time as a trusted user who never signs out.
- **Lock with nobody signed in.** Where no PIN lock is on and nobody is signed in, **Ctrl+L** (or Lock in Settings > Preferences > My user) covers the page. It stays until you press the letter it shows, like a take's confirm, after the confirm lockout. On a touch screen, tap the button. It guards against keyboard mashing and is not a PIN. It covers only this browser page, and a reload clears it. While someone is signed in, the Lock is the server-held one described under Lock again. It is a PIN pad with no Cancel, and the letter does nothing. The auto-lock minutes also put the letter Lock up when nobody is signed in and the page is idle.
- **Wrong PINs** for users are counted per user name, so one person's wrong PINs do not slow down anyone else. Waits start at the 5th wrong PIN for that name and double from 30 seconds up to 5 minutes. A right PIN for that name stops its wait. Nothing locks for good. Sode forgets the count after an hour without a wrong PIN. Settings > Access > Locks > Wait after wrong PINs (on by default) turns the waits off, except for the names of Administrators, which always wait. Names that match no user always wait too. A PIN of a length no user has is only a wrong try, but the page only sends lengths some user has. With users of different lengths, the page sends a PIN half a second after the last digit.
- **Administrator required.** You change users and locks as an Administrator, and a lock cannot be on without a user. If no Administrator knows their PIN, use the command under No Administrator. Sode stores each user under `users:` with a PIN hash, never the PIN. Set PINs in Settings, not by hand.
- **Limits.** A lock guards actions, not data. The log lock also guards reading the log. Names, routes, recent history, user names and PIN lengths keep streaming to a locked browser, by design. Idle auto-lock is a client-side convenience in the page, and the server does not enforce it.

## Profiles and sharing (optional)

With users set up, each user has a **profile**. It holds their own This browser settings, filter sets and presets, and Sode keeps it so it goes with them to any browser. Wherever you can save a setting, filter set or preset, you get a third choice, **Me**, beside **Everyone** and **This browser**. A browser's own choice wins, then the user's, then everyone's. For example, if Ana sets Light on one tablet, her other devices do not change. **Save for me** beside the setting (Settings > Preferences > This browser) changes them all.

Someone who is not signed in is a guest. A guest gets this browser's and everyone's settings and sees no Me options. With no users, none of this shows. To sign in with no locks on, use **Sign in** under Settings > Preferences > My user. That sign-in lasts until the tab closes, unless the user has Never sign out.

A profile belongs to its user, but admins and trusted users can see and edit every profile. Each row of Manage users has an **Edit profile** button, and trusted users get the same buttons in Settings > Access > Users. Everyone signed in has **My profile** under Settings > Preferences > My user. On the Lock, **Sign in as…** switches user.

**Share.** The **Item link** button of a preset gives a link that opens the Presets dialog on that preset. The link holds an id and not a copy, so it works only on the same install. **Send a copy** gives another user their own copy: it waits in their Inbox for 30 days until they accept or decline it.

## Export and import

An export is one zip of YAML files and images. There are two dialogs, both on a computer only.

| Dialog | Who | What it can hold |
|---|---|---|
| Settings > Server > Export & Import | Administrator | Settings (by section), Routers, Tie lines, Users, Presets, Filter sets, Panels, Artwork, API clients and This browser |
| Settings > Preferences > My user > Export & Import | Each signed-in user | That user's Profile, Me presets and Me filter sets |

**Export.** Tick categories or single items. Each one shows its size. A router always goes with an item that uses it, and so do the Icon library icons of a panel or of Default artwork. **Include PINs** (on by default) puts the PIN hashes of the users in the file, so keep such a file private. **Back up everything** exports each category with PINs in one click. No export holds API keys, sign-ins, History, the Communication Log or uptime.

**Import.** Sode checks the file and shows a review, and writes nothing before you press Import.

| Mode | What it does |
|---|---|
| Add import | Adds the items of the file. For an item that is here already, choose the new one, the current one, skip or a new name |
| Replace import | Makes each ticked category the same as the file, and removes the items that the file does not have. Keep current Administrators is on by default |

An import that changes something here, and each Replace import, asks for your PIN again. Exports have names beside numbers, so a file can go to a different install. The review matches each name to your router. You choose where one does not match. An item whose source, destination or level is not here arrives marked Broken. A user's own import only adds. The import needs free space beside `config.yaml` for two times the size of the file. The setup wizard can also restore a backup.

## Icon library files

The Icon library is the `icons/` directory and its index, `icons.yaml`, both beside `config.yaml` (in `/data` in the image). **Back up everything** and an export with Artwork hold it. A cell names an icon by its id (`lib:<id>`), and Push, Copy and Templates keep that reference, since they stay on one install. A cell whose icon is not in the library draws no Icon A.

To add many icons in one step, put SVG and PNG files in `icons/drop-in/`. Sode makes that directory on start. It reads the files at start and when a Trusted user presses **Rescan** in the Icon library dialog (Choose icon, Uploaded icons, **Icon library**). The API's `POST /icon-library/rescan` does the same.

Sode checks each file as it checks an upload. It must be PNG or SVG, at most 2 MB, and a PNG at most 1024 by 1024 pixels. The whole library has a limit of 64 MB. The file name without its extension becomes the icon name, cut to 40 characters. A name that another icon has becomes "Name 2". Sode removes each file it adds from `icons/drop-in/`. A file it skips stays there. Sode reports it, with the reason, in the Rescan's status line and in an `iconRescan` row of the Communication Log. Sode never reads through a link: a linked file is skipped, and a `drop-in` that is itself a link is not read. Hidden files such as `.DS_Store` are ignored.

## API

`/api/v1` lets other apps read names, tally, History and status, and fire takes and presets. Apps can also undo, redo and retry History entries, and follow live changes on a WebSocket stream. The API is always on. *Keyless API* lets a call with no key in, with the *Keyless scopes* inside Guest Rights. *Log API reads* writes one `api` row per read. *Assistant takes* lets assistant keys use the `take` scope. Keys, scopes, rights, visibility and limits are in [api.md](api.md), and the contract is `/api/v1/openapi.yaml`, open with no key. For AI assistants, see [mcp.md](mcp.md).

## Monitoring (Uptime Kuma)

`GET /api/health` reports the server, the state of Sode as a whole and each router. It needs no PIN and shows no settings:

```json
{"server":"up","state":"degraded","routers":[{"uid":"3f9c...","prefix":"A","title":"Main","router":"up","targetAddress":"10.0.0.1:8910"},{"uid":"7d21...","prefix":"B","title":"Stage 2","router":"down","targetAddress":"10.0.0.2:8910","err":"connection refused"}],"version":"Beta 2.0.0","uptimeSeconds":86400,"browsers":2}
```

`state` is `healthy` when every router is up and `down` when every router is down. It is `degraded` when one or more routers are down and one or more are up. A router that is connecting counts as down. `routers` has one element for each router, in the order of Settings. Its `router` is `up`, `connecting` or `down`, and `err` appears when that router link has a problem. There are no flat router fields: read `state` and `routers`. The status code is 200 only while Sode is Healthy and 503 otherwise, so a plain HTTP(s) monitor alerts when any router is lost. A dead server shows as no answer. Uptime Kuma counts a 503 as down even for a JSON Query monitor. To watch the server alone, add `503` to that monitor's accepted status codes. For a JSON Query monitor, use `state` as the key and `healthy` as the expected value. `/healthz` only says that Sode answers: `{"server":"up"}`.

## Communication log

`/log` lists every message Sode wrote to the router, newest first and live, with what it was for and whether the router ACKed it. Open it with **Communication Log** at the foot of Settings. Settings search finds it in History. The page is read-only. Settings has a search box above its section list that finds sections and single settings by name or by common words ("password", "dark", "proxy"). `/log` shows the router messages and the event rows as one log. Without `SODE_COMMLOG`, the last 20,000 rows of the two together stay in memory. When rows come faster than the disk takes them, Sode drops some. The page then shows how many are not saved, and the server log has a line with the count, at most one a minute.

Router messages do not push out the event rows, since those have their own file. Sode keeps event rows for 365 days, and at most 64 MB of them. That is about 700 rows a day. These 64 MB are on top of `SODE_COMMLOG_MB`, so give the disk room for both. A row can stay one day longer, since Sode looks for old rows one time a day. It also stays longer after a time of 30 days or more with no event rows. Sode cannot tell such a time from a clock that jumped, and a wrong clock must not remove rows. When the file is full, Sode makes 20% of it free. First it removes the rows that can come in large numbers, the oldest first. These are browsers, API streams and router links that connect or drop, and the rows of Log API reads. Next go the rows of what Sode refused, such as failed sign-ins. The oldest of the other rows go last. When the disk has no room to write the file again, new event rows go in `SODE_COMMLOG`.

After an update from a release without `sent.events.jsonl`, the old event rows stay in `SODE_COMMLOG` until the size limit removes them. If you go back to such a release, it moves `sent.jsonl` aside as damaged and starts a new log. The reason is that the file then has gaps in its numbers. When you copy the log, copy the three files together.

Only an Administrator sees the address of a browser. Every other reader and every API key sees "a browser" in its place, in each row, so a search cannot find the address either. The addresses of routers show to all. So does the address of an API client that sends a bad key, if its `User-Agent` is not that of a browser. In rows from before this release Sode cannot tell the two apart, so that address is hidden too. With no users set up, each person who opens `/log` acts as an Administrator and sees the addresses.

Besides messages to the router, the log has event rows. They show in the default view and have their own filter chips:

- **Browsers.** A browser's WebSocket that connects or drops. An Administrator sees its address.
- **Commands.** What people fire that changes something. These are takes, undos and retries, re-reading names, clearing history, and saving settings, filter sets or presets. A sign-in row says whether the PIN was right, never the PIN itself. For an Administrator it also has the address of the browser. When the request has the headers of a proxy that `trustedProxies` does not name, the address is that of the proxy. The row then says so. A proxy that adds no such headers looks the same as a browser.
- **Router link.** The router link when it goes down (one row per outage), comes up or is changed in Settings, and Sode when it starts and stops.
- **Settings saves.** One row for each save of shared settings, in Settings or through the API. Open the row to see each field with its old and new value. A list shows what was added and removed, and a PIN shows only "changed". Values of Access and Server fields show only to an Administrator. Changes in My user and This browser get no row. Sode keeps these rows for 365 days, and at most 5 MB, in `SODE_SETTINGS_SAVES`. A time of 182 days or more with no save does not count, since it can be a clock that jumped. When old rows go after a time of 30 days or more with no save, a `savesAged` row gives the count. They are in no export.

ACKed messages also show how long the router needed.

Sode checks a quiet router link each 2 seconds. The log has one row for each 10 seconds of good checks, and a row for each check that failed. A router that stops answering shows as down in 6 seconds or less.

### Router uptime graph

The **Router uptime** graph at the top of the log is one strip with toggles for 1 hour, 24 hours, 7 days and 30 days. The default view is 24 hours. Each toggle shows its bar length, for example "24 hours (15 min)". A toggle also sets the log's From time to that long ago, so the table shows the same period, and Clear times undoes it. Setting From or To by hand shows that range instead. Click a bar to see only that slot. The log's times become the bar's, the table is sorted newest first, and a banner says so. **Back** restores the times and sort you had.

Each bar is a slot: a minute for an hour, 15 minutes for a day and an hour for a week. Hover a bar for the details. A bar is grey when the router link was up the whole slot. A healthy state shows no color (docs/color-roles.md). It is yellow when the link was down for part of the slot. It is also yellow when messages failed, needed a retry or needed more than 300 ms to ACK. It is red when the link was down or Sode was not running, and the color of an empty control with nothing recorded. Sode keeps the record for 365 days in `SODE_UPTIME`, and at most 5 MB of it. With two or more routers, each other router has its own file beside it (`uptime.jsonl.uid-` and the `uid` of the router). `uptime.jsonl.router` holds the `uid` of the router of the main file. When you remove a router, Sode deletes its own file. Sode finds the times when it was not running from a stamp that it rewrites every minute. As a result, a crash shows as down from the last minute that Sode was alive.

## Protocol notes

Crosspoints use extended commands: 0x82 connect, 0x84 connected and 0x95/0x97 tally dump. A take succeeds when the router sends Connected for every requested level, with a 3s timeout. Routers send nothing for a connect that changes nothing, so Sode interrogates and counts those as "already". Sode reads which destinations are protected with the extended protect dump (0x93, answered by 0x94). It also applies the 0x8D and 0x8F the router sends, one for each level, when a client changes which levels of a destination are protected. Sode refuses takes to protected destinations before it sends anything, also to a destination that Sode itself Protected. Sode sets a Protect with 0x8C and clears it with 0x8E, on every level of the destination. Each message covers one level, and 0x8D or 0x8F confirms it. Sode discards messages queued while it is disconnected. Names are polled, since the router does not announce renames.

## Simulator

The simulator (`go run ./cmd/swp08sim`) is a fake router for tests and for a try-out. Numbers in its variables start at 0.

| Variable | Default | Meaning |
|---|---|---|
| `SIM_PORT` | `8910` | The port that it listens on |
| `SIM_SOURCES`, `SIM_DESTS`, `SIM_LEVELS` | `200`, `120`, `17` | The size of the router |
| `SIM_NAMES_FILE` | none | A file that it reads again on each name request, with lines such as `src 12 CAM C` or `dst 0 PGM`. No name makes that number blank |
| `SIM_EMPTY_DSTS` | none | `5,7`: nothing is routed to these destinations at the start |
| `SIM_PROTECTS` | none | `12:2:9,20:1:112` (destination:kind:device): Protected at the start on every level. Kind 1 is a Protect and 2 a Router lock. Destination 12 starts with a Router lock by device 9, and `12:0:0` frees it |
| `SIM_IGNORE_DSTS` | none | `5,7`: acknowledge a connect to these, but do not do it |
| `SIM_SILENT_DSTS` | none | `5,7`: do the connect, but do not announce it |
| `SIM_SLOW_DSTS` | none | `9:6000` (destination:ms): announce the connect after this delay |
| `SIM_STALL_DSTS` | none | `5:4` (destination:connects): after this many connects to the destination, freeze. The connections stay open, but no answer comes, also not to a new client |
| `SIM_NO_SALVO` | off | `1`: a router without the group send commands |
| `SIM_SALVO_ANNOUNCE` | off | `1`: announce the routes of a group send, as the Ultrix sometimes does |
| `SIM_EXTERNAL_SECONDS` | `0` | Make a route this often, as a router panel does. 0 is off |
| `SIM_EXTERNAL_DST` | `3` | The destination of every second one of those routes |
| `SIM_EXTERNAL_SILENT` | off | `1`: do not announce those routes, so Sode finds them only when it reads all routes again |
| `SIM_EXTERNAL_FOLLOW` | none | `2>40,3>41`: destination 40 changes to the source of destination 2 a moment after it |

## Checks on real gear

`cmd/gearcheck` has two checks for a person to run on real gear. No address has a default. They were tested on the simulator only.

### Watch Sode for a long time

```
read -rs SODE_KEY && export SODE_KEY
go run ./cmd/gearcheck watch -sode http://<Sode address> -for 72h -report watch-1.txt
```

The key is that of an API client with the scopes `status`, `log` and `history` only. The key of a user cannot have `log`. Paste the key after the first line, or put it in a file and add `-key-file <file>`. The check never prints it.

- **What it sends.** Each 10 seconds it sends GET requests to `/api/v1/status`, `/log` and `/history` of Sode. It sends nothing to a router, no take, no Protect and no settings. It reads Sode, since the Communication Log has each drop of each Router link, also a short one.
- **How it ends.** It prints a report when the time ends or when you press Ctrl+C. It also writes the report file one time each minute, so a crash of the computer loses little. The report has names and addresses of your system, so read it before you share it.
- **A good result.** Drops, Late, Failed and Bad are 0 for each router, and Up is 100%. "Memory in use" goes up and down but does not grow all the time. "Log size" stops at the limit of the log.
- **A slow router.** Sode checks a quiet link each 2 seconds. A router that is slow but well has a count in Slow and a high "Slowest ACK", and "Drops" and "No reply" stay 0. If "No reply" goes up while the router is well, the check is too strict for that router.

Turn off *Log API reads* first. If it is on, each read of the check writes a row in the log.

### Connect the source that a destination already has

```
go run ./cmd/gearcheck connect -router <address>:<port> -dst <number> -level <number>
```

This is the openGear step: does the bridge send Connected (0x84) for a connect that changes nothing? The numbers are those of the protocol, from 0. With a Number offset of 1, destination 5 in Sode is `-dst 4`. Add `-matrix` if the matrix is not 0. Do not use a destination that is on air. Choose one that nobody uses and that is not Protected. A router can refuse a connect to a Protected destination in silence, and that looks the same as a good result.

- **What it sends.** It asks two times and shows the address and the bytes each time. After you type `read`, it sends one interrogate (0x81). After you type `connect`, it sends an interrogate, one connect (0x82) with the source that is there, and an interrogate 3 seconds later. It also sends an ACK for each message from the router.
- **When it stops.** With no terminal or no first answer, it sends nothing. It sends no connect if the source is not known, or if it changed before your second answer. Another person can still change the destination in the moment between the last read and the connect.
- **A good result.** "Connected (0x84)" says "no, only an ACK came", and "Source" says "It stayed". If Connected came back, Sode needs a follow-up ticket. If the source did not stay, look at the destination at once.

## Releases and image tags

You cut releases by tag and promote them without a rebuild. [RELEASING.md](../RELEASING.md) has the steps and the rules. In short, bump `Version` in `internal/app/version.go`, the `**Version:**` line in README.md and the `## Beta <version>` heading in [CHANGELOG.md](../CHANGELOG.md), which `TestVersionNoted` checks. Then merge to `main`, push a `vX.Y.Z-rc.N` tag to build a signed candidate, and run the *promote* workflow to make it `X.Y.Z` and `latest`.

| Tag | Follow it if you want |
| --- | --- |
| `latest`, or `1.5` for one minor line | tested releases only (use this with automatic updates) |
| `rc` | the next release before it ships |
| `edge` | whatever is merged on `main`, unsigned and possibly broken |
| `1.5.0`, or `@sha256:...` | to stay put |

Releases touch only the first row, so automatic updaters on `latest` never receive a candidate or an `edge` build.
