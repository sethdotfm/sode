# Multiview is a mode of a Buttons panel

Producers need a simple page to choose what is on their own multiviewers. Multiview does this as a switch on a Buttons panel (owner, 2026-12-30). A Destination cell becomes a pip that opens a Page of sources, and the press there acts on that pip. Pages, merged cells, the one plan, Push, templates, sharing and the Live Editor all work as they do on any Buttons panel. A person can also turn it on for a panel that already exists.

Considered: a third panel type beside Buttons and Grid. A type never changes (ADR 0011), so no existing panel could become a multiview. Push, templates and Checkpoint sets would also each need rules for one more type, for a body that is almost the same as a Buttons panel. Also a change of the multiviewer's own layout from Sode. SW-P-08 carries routes only, so this needs a different control path to the router.

Consequences: the Buttons panel has a mode that changes how a Destination cell looks and what a press on it does. Code that reads a Destination cell must look at the mode. The shape on the page is a drawing, so a person must change it when the layout of the multiviewer changes.
