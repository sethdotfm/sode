# Run 3 spec: package moves, a standby, a demo site

Owner request, 2026-12-30: "Tackle those too! Not the v2 release." It starts when the owner has merged run 2, so that the design is tried and deployed before the ground under it moves. One PR for each part. The run merges none of them.

## A. Package moves (sethdotfm/sode#894, 924, 925)
- `internal/panel`, then `internal/transfer`, as the issues say. The owner's yes of 2026-12-30 answers the open question.
- Exported names are designed for each need and listed with a reason. No mass export. Behavior, JSON, statuses and files on disk stay.
- The stop rule of 925 stays: with a closure of more than about 100 declarations from outside, write the list in the issue and stop that part.

## B. Standby
- A second Sode can stand by for the first. It copies the settings, panels, presets, users and icons over an authenticated link, and it opens no connection to a router.
- **A person starts the takeover.** It is never automatic: two active Sodes on one router can overwrite each other and share its salvo group. The standby says "The main Sode does not answer" and has one button, Take over, with a confirm that says what will happen.
- After a takeover, the first Sode finds the new main one when it comes back, stays off the routers and says so. When the two cannot see each other, the confirm says that the person must make sure that the other one is off.
- A Sode that has a peer dials no router at start until the peer answers, or a person confirms on that Sode. A Sode that is not the main one refuses each take, on the API too.
- History before the takeover stays on the first one, and the standby says so.
- An ADR comes first. Tests stop, cut and restore each side, and restart the old main one while the link between the two is cut, on the simulator, and prove that at no time two Sodes send to one router after a takeover that both can see.

## C. Demo site (sethdotfm/sode#887)
- Each visitor gets their own Sode and simulator inside the browser, from GitHub Pages. So there is no server to pay for or to reset, and no visitor sees another.
- First a spike: the Go server and the simulator as WebAssembly, joined in memory, with the page's requests and WebSocket served by a shim. Known hurdles: no HTTP server or router dial in a browser, a WebSocket that a service worker cannot serve, file storage and system calls. Limits: 15 MB compressed to download, 5 s to the first page. If it does not fit, stop, write what was measured and close nothing.
- Invented names, a finished Multiview panel and a sentence that says that it is a demo with no real router.

## Out of scope
The v2 release, an automatic takeover, and a real router.
