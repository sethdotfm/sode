// The status tone table (docs/color-roles.md): each status kind that Sode shows, and its kit class on each surface.
// A builder that shows a status reads its class here, so one kind has one color on every page. Each class is a
// literal, so colorroles.test.mjs sees every color. Pure, no imports: every page loads it.

// A healthy, info or waiting state: no color (dark cockpit). The kit's ok alert, toast and banner are grey.
const NEUTRAL = {
  badge: 'bl-badge',
  alert: 'bl-alert bl-alert--ok',
  note: 'bl-note',
  toast: 'bl-toast bl-toast--ok',
  banner: 'bl-banner bl-banner--ok',
  dot: 'bl-dot bl-dot--ok',
  // A countdown bar: the bare bar is the accent, which reads as info.
  progress: 'bl-progress__bar bl-progress__bar--ok',
  text: '',
};
// A warning or unsaved work: amber. Amber is otherwise Take only (G8).
const CAUTION = {
  badge: 'bl-badge bl-badge--warn',
  alert: 'bl-alert bl-alert--warn',
  note: 'bl-note bl-note--warn',
  toast: 'bl-toast bl-toast--warn',
  banner: 'bl-banner bl-banner--warn',
  dot: 'bl-dot bl-dot--warn',
  progress: 'bl-progress__bar bl-progress__bar--warn',
  text: 'bl-note--warn',
};
// A failure: red. The text surface is the kit's error note color alone, with no note size or margin.
const FAILURE = {
  badge: 'bl-badge bl-badge--error',
  alert: 'bl-alert bl-alert--error',
  note: 'bl-note bl-note--error',
  toast: 'bl-toast bl-toast--error',
  banner: 'bl-banner bl-banner--error',
  dot: 'bl-dot bl-dot--error',
  progress: 'bl-progress__bar bl-progress__bar--error',
  text: 'bl-note--error',
};
// A state that Sode does not know yet: purple. The kit has it on a badge and a dot only.
const NO_DATA = { ...NEUTRAL, badge: 'bl-badge bl-badge--idle', dot: 'bl-dot bl-dot--idle' };
// A staged destination: orange (--bl-view, G8). The kit has no class for it, so the badge is Sode's (base.css).
const STAGED = { ...NEUTRAL, badge: 'bl-badge sode-badge--staged' };

const KINDS = {
  // Result kinds (banner.js). ok is a Take that succeeded: neutral, as any other result (G7).
  ok: NEUTRAL,
  done: NEUTRAL,
  info: NEUTRAL,
  warn: CAUTION,
  error: FAILURE,
  // A History row with the status Failed: red words, no square (G10). The other History statuses are plain words.
  failed: FAILURE,
  // An approval that waits, and a change that waits for one. Not a failure.
  waiting: NEUTRAL,
  // A save that the server refused: one tone in the save bar and in the field's note.
  refused: FAILURE,
  // A Protect or a Router lock, yours or another system's: the shield and the words in the text color.
  protect: NEUTRAL,
  // A Degraded or Down router.
  routerDown: FAILURE,
  noData: NO_DATA,
  staged: STAGED,
  // The Live Editor: its takes change the router. A warning.
  live: CAUTION,
  // How many messages a higher one holds back.
  held: NEUTRAL,
};

// tone('failed', 'text') is 'bl-note--error'. An unknown kind is neutral. A surface with no class is ''.
export const tone = (kind, surface) => (KINDS[kind] || NEUTRAL)[surface];

// Puts the class of kind on node for surface, and takes off the class of every other kind on that surface.
export function setTone(node, kind, surface) {
  const all = new Set(Object.values(KINDS).flatMap((row) => row[surface].split(' ')));
  const want = tone(kind, surface).split(' ').filter(Boolean);
  for (const c of all) if (c && !want.includes(c)) node.classList.remove(c);
  node.classList.add(...want);
}
