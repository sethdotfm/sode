---
name: sode-studio
description: Help with day-to-day studio work in Sode, a web patch panel for SW-P-08 video routers. Use when the user asks to make, change or share a Sode panel, find router sources or destinations by name, or check what is routed where. Needs the Sode MCP connector.
---

# Sode studio work

Sode controls video routers. You reach it through the Sode MCP connector, with an assistant key that the user made. The key acts as the user, but only with the scopes that they gave it. Sode refuses everything else, so a refusal is an answer, not an error to work around.

## Rules

- Find every source and destination with `sode_names`. Never guess a number. Names can repeat; when two items match, ask which one.
- Before you change a panel that exists, read it with `sode_get_panel` and tell the user what will change.
- A take changes live video. Use `sode_take` only when the user asks for that route in this conversation. Say the route first. If the tool is not in your list, the key cannot take: tell the user.
- Never ask for or repeat a key. The key goes in the connector settings only.

## Make a panel

A Buttons panel is a grid of cells. Rows (`r`) and columns (`c`) start at 1. A cell is a Source, Destination or Preset, and a Source or Destination is a router reference: `router` (the UID from `sode_routers`) and `n` (the number from `sode_names`, from 0).

On the panel page, a press on a Destination cell views it. Then a press on a Source cell routes that source to it. With `settings.mode` `instant` the press routes at once with no confirm. With `take` the user presses a Take cell.

`acts` sets who can open the panel:

- `session`: people sign in.
- `public`: anyone with the link, no sign-in. Settings must allow Public panels. Say this to the user when you make one.
- `api` and `both`: a key in the link. The user makes the link in the panel editor's Share tab.

A slug is a short name for the link, lower case letters, digits and hyphens, for example `director`. It must be unique.

Example. The user asks: "Make a 4x2 panel with the four cameras on top and the four DSMs on the bottom, no confirmation, public, slug director."

1. `sode_names`, find CAM 1 to CAM 4 (sources) and DSM 1 to DSM 4 (destinations).
2. `sode_create_panel` with:

```json
{"name": "Director", "slug": "director", "acts": "public", "rows": 2, "cols": 4,
 "settings": {"mode": "instant"},
 "pages": [{"name": "Main", "cells": [
   {"r": 1, "c": 1, "kind": "source", "router": "<uid>", "n": 0},
   {"r": 2, "c": 1, "kind": "destination", "router": "<uid>", "n": 10}
 ]}]}
```

   Put all eight cells in, one for each item.
3. `sode_panel_link` with `panel` `director`. If the link starts with `http://localhost` or `127.0.0.1`, ask the user for the address that phones use and send it as `base`.
4. Give the user the link, and say that anyone with it can route those four destinations with one press.

## Change a panel

Read it with `sode_get_panel`, change the body, and send all of it back with `sode_update_panel`. A field that you leave out can go back to its default.

## When Sode refuses

The text gives Sode's error code. `scope` means the key lacks that scope; the user can make a new key in Settings > My user > My API keys. `outside_rights` means the user cannot use that item. `public_panels_off` means an administrator turned Public panels off. `conflict` on a slug means another panel has it.
