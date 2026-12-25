[![DISCLOSURE: This was written by an LLM.](https://seth.fm/badges/written-by-ai.svg)](https://seth.fm/blog/ai-policy)

# Security policy

Sode drives a broadcast router, so report a vulnerability privately and not in a public issue.

## Reporting a vulnerability

Use GitHub's private vulnerability reporting: open the repository's **Security** tab and choose **Report a vulnerability**. The report reaches the maintainer as a private advisory. There, the maintainer works out the fix and the published advisory with you. There is no email address for reports.

Include the Sode version, which Settings shows, how to reproduce the problem, and what an attacker gains.

## Supported versions

Fixes go into the latest release line, the highest `X.Y` in the [releases](https://github.com/sethdotfm/sode/releases). Until a line has a release, its newest rc image gets the fix. Older lines and `edge` or `sha-` images get no fixes; update to the latest release.

## What Sode guards

Sode is for a trusted network. Do not open it to the internet.

| Guard | What it does | What it does not do |
|---|---|---|
| PINs and page locks | Stop a take or a change from a browser that is not signed in | Hide data. Names, routes, recent History, user names and PIN lengths still reach a locked main page |
| Rights | Limit what a user, a Guest or an API client can command, in the browser and in the API | Limit what a person does at the router or in another control system |
| Require HTTPS | Refuses a request that did not come over HTTPS through your trusted proxy | Give Sode its own TLS. It serves plain HTTP |
| Allowed hosts | Refuses other host names, which stops DNS rebinding | Work until you set it |

[docs/reference.md](docs/reference.md#users-and-locks-optional) has the rules.

## Scope

In scope:

- the Sode server
- the web UI
- the WebSocket and `/api/v1`
- the published images on `ghcr.io/sethdotfm/sode`

Out of scope:

- your TLS proxy, which the README asks you to put in front of Sode
- the Ultrix router and the SW-P-08 protocol itself
- deployments that skip the documented proxy setup
