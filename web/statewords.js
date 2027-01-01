// The one table of the states that a page shows: the word, the icon and the color of each (docs/color-roles.md, One word for
// one state). Pure. The panel pages read their words from it. test/statewords.test.mjs fails on a second word, icon or color
// for a state, and on a word or an icon with two jobs. What still breaks the rule is in test/falsesignals.mjs.
// Colors: yellow is Take and what waits for it, green is routed and red is a failure. White is the frame of Showing here on a Multiview Page and a Source Page.
// Gray is all others.
const state = (word, icon, color) => Object.freeze({ word, icon, color });

const COMMON = {
  next: state('Staged', '', 'yellow'),
  sending: state('Sending', '', 'gray'),
  connected: state('Connected', 'check', 'green'),
  already: state('Already', 'equal', 'gray'),
  failed: state('Failed', 'x', 'red'),
  held: state('Protected', '', 'gray'),
  down: state('Router down', 'server-off', 'red'),
  broken: state('Broken', 'unlink', 'gray'),
  moved: state('Name moved', 'arrow-right-left', 'gray'),
};

// viewed is the dashed ring. It has no word: a source press shows there what it changes.
export const PAGE_STATES = Object.freeze({
  buttons: Object.freeze({ ...COMMON, here: state('Showing here', '', 'green'), viewed: state('', '', 'gray') }),
  multiview: Object.freeze({ ...COMMON, here: state('Showing here', '', 'white'), viewed: state('', '', 'gray') }),
  grid: Object.freeze({ next: state('Staged', '', 'orange'), held: state('Protected', 'shield', 'gray') }),
  home: Object.freeze({ next: state('Staged', '', 'orange'), held: state('Protected', 'shield', 'gray') }),
});

export const PANEL_STATES = PAGE_STATES.multiview;
