// The places that still break a hard rule about false signals (AGENTS.md, rules 5 to 8), each with its reason. The scans in
// statewords.test.mjs read it, and an entry that exempts nothing fails there. Only make this list shorter.
// file: the file. has: the text of the line, or for a style the selector and its declaration.
export const LATER = [
  {
    file: 'statewords.js',
    has: /^(grid|home) next$/,
    why: 'A staged route is orange on a Grid panel and on the main page (owner, G8 in ADR 0013), and yellow on the buttons. The word is one (owner, 2026-12-31). One color needs an owner decision',
  },
  { file: 'gridpanel.css', has: /^\.sode-gridpanel__held color: var\(--bl-view\)/, why: 'The orange Staged under a name of a Grid (owner, G8 in ADR 0013)' },
  { file: 'sodeparts.css', has: /sode-chip--staged .*--bl-view/, why: 'The orange strip of a staged chip (owner, G8 in ADR 0013)' },
  { file: 'gridpanelnote.js', has: /sode-chip--staged/, why: 'The orange count of staged routes on a Grid panel (owner, G8 in ADR 0013)' },
  { file: 'gridpanelnodes.js', has: /'Staged'/, why: 'The word under a name of a Grid (owner, G8 in ADR 0013)' },
  { file: 'gridpanelnodes.js', has: /'Protected'/, why: 'The Grid is outside the ticket of the buttons. It writes the word itself' },
  { file: 'gridpanelrights.js', has: /'Protected'/, why: 'The Grid is outside the ticket of the buttons. It writes the word itself' },
  {
    file: 'gridpanel.css',
    has: /\[data-skip\].*--bl-status-warn/,
    why: 'Skip on a Drawn line is yellow, and it does not wait for Take. The Grid is outside the ticket of the buttons',
  },
  {
    file: 'gridpanelconfirm.js',
    has: /tone\('warn', 'alert'\)/,
    why: 'The left-out routes in a Confirm are a yellow caution, as on the main page. The two change together',
  },
  {
    file: 'panelkeepalive.js',
    has: /bl-btn--commit/,
    why: 'Save of an Instance name is yellow while it waits: unsaved work is yellow in the kit and in AGENTS.md (owner)',
  },
  {
    file: 'gridpanelnodes.js',
    has: /^draws an item$/,
    why: 'A name on a Grid has no mark while its router is down. The Grid is outside the ticket of the buttons',
  },
  {
    file: 'gridpaneltake.js',
    has: /^draws Take$/,
    why: 'Take on a Grid panel stays on while the router of each staged destination is down. The Confirm refuses it. The Grid is outside the ticket',
  },
  { file: 'widgets.js', has: /^draws an item$/, why: 'A row of a match list has no mark while its router is down. A pick then says it under the boxes' },
  {
    file: 'presetstrip.js',
    has: /^draws an item$/,
    why: 'A preset chip on the main page has no mark while each router of the preset is down. Its Confirm refuses it',
  },
];
