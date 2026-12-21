# An AI assistant acts as its user with a narrow key, and panels are configuration

The owner wants an AI assistant to help with studio work, such as "make a 4 by 2 panel with the four cameras on top and the four DSMs below, Public, slug director". A panel belongs to a user, so only a user's key can make one. A user's key always has the `take` scope. A key from My user cannot make panels. So an assistant had no key that could make a panel and could not take.

An assistant key is a user's key with a list of scopes. It acts as its user: the panels it makes belong to that user, and its Rights are that user's, read live. Its scopes are only the ones the user ticked when they made it. The default is to read names, tally, Protects, status, presets, History and layouts, and to read and change panels. The default has no `take`, `protect` or `log`. A user can tick `take` or `protect`. They work only while Settings > Access > API > Assistant takes is on, and that switch is off by default. So an administrator decides if any assistant can take, and each user decides for their own key. The scope check on each route enforces this, as it does for any key.

A panel that an assistant makes can take, such as a Public panel with no confirm. The owner ruled that a panel is configuration: the assistant can make it. The checks that apply to a person apply here too. Public panels allowed must be on, and the panel client's Rights are within the user's (ADR 0006). An assistant that makes a Public panel can then take through its page like anyone with the link. That is the meaning of Public, not a new gap.

Each History entry and each `api` row in the Communication Log that an assistant key causes carries `assistant`, and the pages show an AI badge on it. So a person can see which changes an assistant made.

Sode speaks the Model Context Protocol at `POST /api/v1/mcp`, so a person adds Sode as a connector in their AI app with the address and the key. Only an assistant key can use it. Each tool sends one call to another route of the API with the same key. Thus the tools add no permission of their own. The tool list hides tools whose scope the key does not have. This helps the assistant, but it is not a guard.

Considered: a separate program beside the AI app that calls the API. It is one more thing to install and keep at the same version. Also considered: a skill file alone, with curl. It gives the assistant the user's full key. Also considered: capping a new panel client's scopes at the scopes of the key that made it. Then the director panel cannot route until the user gives the assistant `take`, which the owner did not want.

Consequences: an assistant key dies with its user's PIN, like any user's key (ADR 0003). The key goes into the AI app's connector settings, never into a chat. A link that the assistant gives uses the address that the AI app called. When Sode is open as localhost, the assistant must ask for the address that phones use.
