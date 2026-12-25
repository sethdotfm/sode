# An AI assistant acts as its user with a narrow key, and panels are configuration

The owner wants an AI assistant to help with studio work, such as "make a 4 by 2 panel with the four cameras on top and the four DSMs below, Public, slug director". A panel belongs to a user, so only a user's key can make one. A user's key always has the `take` scope. A key from My user cannot make panels. So an assistant had no key that could make a panel and could not take.

An assistant key is a user's key with a list of scopes. It acts as its user: the panels it makes belong to that user, and its Rights are that user's, read live. Its scopes are only the ones the user ticked when they made it. The default is to read names, tally, Protects, status, presets, History and layouts, and to read and change panels. The default has no `take`, `protect` or `log`. A user can tick `take` or `protect`. They work only while Settings > Access > API > Assistant takes is on, and that switch is off by default. A change to it is a Critical action, so it needs a PIN recheck. So an administrator decides if any assistant can take, and each user decides for their own key. The scope check on each route enforces this, as it does for any key.

A panel that an assistant makes can take, such as a Public panel with no confirm. The owner ruled that a panel is configuration: the assistant can make it. The checks that apply to a person apply here too. Public panels allowed must be on, and the panel client's Rights are within the user's (ADR 0006). An assistant that makes a Public panel can then take through its page like anyone with the link. That is the meaning of Public, not a new gap.

Each History entry and each `api` row in the Communication Log that an assistant key causes carries `assistant`, and the pages show an AI badge on it. So a person can see which changes an assistant made.

Sode speaks the Model Context Protocol at `POST /api/v1/mcp`, so a person adds Sode as a connector in their AI app with the address and the key. Only an assistant key can use it. Each tool sends one call to another route of the API with the same key. Thus the tools add no permission of their own. The tool list hides tools whose scope the key does not have. This helps the assistant, but it is not a guard.

Considered: a separate program beside the AI app that calls the API. It is one more thing to install and keep at the same version. Also considered: a skill file alone, with curl. It gives the assistant the user's full key. Also considered: capping a new panel client's scopes at the scopes of the key that made it. Then the director panel cannot route until the user gives the assistant `take`, which the owner did not want.

Consequences: an assistant key dies with its user's PIN, like any user's key (ADR 0003). The key goes into the AI app's connector settings, never into a chat. A link that the assistant gives uses the address that the AI app called. When Sode is open as localhost, the assistant must ask for the address that phones use.

## Addendum (2026-12-23): Tools for large routers

On two routers of 2500 sources and 750 destinations, the answer with all names was about 96 KB and the tally was about 411 KB. An AI app cut them, so the assistant could not find an item. These rules replace "Each tool sends one call".

- A tool can send more than one call to the API, all with the same key. Each call has the scope check, Rights and rate limit of its route, and each counts toward the rate limit. The tools still add no permission.
- A tool finds, joins and cuts only what the routes answered to its key. It never reads the state of Sode. So an item that is hidden from the user stays hidden, also in a refusal that lists candidates.
- The MCP layer reads the context of the key itself: its user, name and scopes. `sode_whoami`, the tool list and the scope refusal use it. When a scope is missing, the MCP layer writes the `refused` row that the route would write.
- No answer is over 16 KiB. A list stops before that, and then says `more` and how to narrow the search. A tool that changes something answers a summary, so the limit never hides a change that was made.
- A panel cell or a take can give a name. The name must be exact, but case and extra spaces do not count. Sode refuses a name that is on no item or on two, and a name that does not agree with the number. The refusal lists candidates, and a person chooses.
- `sode_update_panel` changes only what it is sent. The assistant reads a short form of a panel. Sent back as the whole panel, that form would remove Rights, artwork and confirm settings.
- `sode_take` refuses a route that needs a tie line. A person chooses tie lines on the Sode page.

The REST API does not change. Considered: search and limit parameters on the REST routes. They would change the caches and the contract of all API clients for the need of one.

## Addendum (2026-12-23): Live tools, tie lines, Pages, and what an assistant never does

The owner decided that an assistant can do the normal work of a take, with permission. These rules replace "`sode_take` refuses a route that needs a tie line", and "A user can tick `take` or `protect`".

- **Presets and Undo.** `sode_take_preset` and `sode_undo` have the same gate as `sode_take`: the `take` scope and Assistant takes. Each also needs the scope of what it reads, `presets` or `history`. There is no tool for Redo, Retry or Put back.
- **Tie lines take two steps.** The assistant must explain the downstream effects before it uses a tie line. The first call sends nothing and gives each path with all that it changes. The second call names the path and sends back `seen`, a seal on those effects. Sode plans again and compares, then `POST /takes` does its own stale check under the tie locks. Sode never chooses the path, also when there is one only. What Sode cannot see is said to be unknown. Effects that do not fit in an answer are a refusal with a count, never a shorter list.
- **The seal is stateless.** It is an HMAC over the key id, the route, the effects and the values for the stale check, with a secret that is new at each start. Considered: to send the effects back as values. The assistant would copy hundreds of numbers, and it could write values that it never got. Considered: a store of plans in Sode, which needs an age limit and a size limit.
- **Pages.** An assistant can add, rename and remove Pages. All Page numbers in a call are from before the call, and a removal gives the name of the Page too. So a number that moved cannot remove the wrong Page.
- **Never.** An assistant key cannot set or free Protects, cannot delete a panel or a part of one (artwork, Default artwork, panel templates, Checkpoint sets, library icons, keys of a panel) and cannot change settings. Sode enforces this for the key, so it also applies to the REST API. A key made with `protect` before this rule does not get it. Settings have no API route.
- **Ask first is guidance, not a guard.** The instructions and each live tool tell the assistant to say what will change and to wait for a yes. A request to take is not that yes. The user can tell the assistant that it need not ask. Sode cannot know if the assistant asked, so there is no `confirmed` argument, which would only look like a check. Permission stands from when the scope and the switch are on until one goes off. Many AI apps can ask before each tool call, and that is the stronger check.

- **A route on one router can feed a tie line.** Its destination is then the upstream end, and everything downstream changes. The REST API has no plan for this. So the MCP layer works out the effects from `GET /tielines` and `GET /tally` with the same key, through each tie line in the chain. The same two steps apply to a take, a preset and an Undo. A tie line that nothing uses now still needs two calls, since someone can route it before the take goes. A tie line carries all levels and Sode does not map levels across it, so a change on one level counts for everything downstream. A route that feeds no tie line stays one call, and it costs one read of the tie lines.

Known limits:

- `POST /takes` and the Undo route have no stale check for the effects of a route on one router. The MCP layer compares them immediately before it sends, so a small window stays.
- The fire of a preset has the same window for its Affected destinations. `POST /presets` compares only the tie lines under the lock.
- `GET /tielines` does not list Other routes. When a destination feeds only an Other route, Sode does not warn. When Sode reads a router that an Other route feeds, the answer says that it is unknown.
- The count of hidden destinations is known only for a route across routers. For a route on one router, the answer says that some items are hidden. The MCP layer reads the visibility of the key for that.

Every `DELETE` route with the `panelsmanage` scope refuses an assistant key, so a new one does too. Routes that overwrite stay open, since a panel edit needs them: a panel edit, Push, restore of a checkpoint, and a new key in place of the old one. A key gives a panel no scope that it cannot use itself. A panel that is Public, API or Both has a client with the `take` scope. So an assistant key makes such a panel, a wider client or a key for one only while it can use `take` itself. That needs the scope and Assistant takes. The default assistant key makes panels that people sign in to, and a person can make one Public in the panel editor.

## Addendum (2026-12-24): An assistant never widens who can open a panel

An assistant key can keep or narrow who can open a panel that exists. It never widens that, also when it can use `take`. A person does it in Sode.

- **Allowed networks.** With no list stored, any list is narrower. Else each new entry must be inside one stored entry, and an empty list is refused.
- **`acts`.** The order is `session`, `api`, `both`, `public`, and the key can only go down. A panel that has allowed networks keeps its API client, since the networks go with the client.
- **Share, the public directory and Kiosk mode.** The key cannot add people to the share, list a hidden panel or turn off Kiosk mode. Kiosk mode is in the layout, so this also applies to a Push, a Checkpoint set and the restore of a checkpoint.
- **The refusal** is 403 `assistant_key_refused`, and the panel stays as it was.

A new panel is not a change of access: the rules above for `take` and Public panels allowed apply to it. So they do to a copy, which keeps the allowed networks of its source and is shared with nobody, and to a new key for a panel. The Rights of a panel's client also keep their own rules.

Considered: to permit a wider panel when the key can use `take`. That permission is about takes, and the person who set the networks or the share did not choose it.
