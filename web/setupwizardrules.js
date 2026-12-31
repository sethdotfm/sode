// The setup wizard's rules (pure): its steps, what each step needs before Next, and the Finish
// message. setupwizard.js draws them; internal/app/setup.go checks the answers again.
import { levelLabelOf, levelDefaultOf } from './levels.js';
import { numberingRange, protectFill, PROTECT_MAX } from './routerdetailrules.js';

export const STEPS = [
  ['welcome', 'User'],
  ['router', 'Router'],
  ['access', 'Access'],
  ['done', 'Done'],
];
export const DONE = STEPS.length - 1;

// The Access step's rows, under SHEET_CORNER, in the wizard and in Run setup again. The server sends each preset's Yes or
// No by these keys (setupRows). A row says only what differs; the corner says it is without sign-in.
export const SHEET_CORNER = 'A person who is not signed in can:';
export const PRESET_ROWS = [
  ['takeNoSignIn', 'Change routes'],
  ['tieNoSignIn', 'Change routes across routers'],
  ['sharedNoSignIn', 'Change shared presets and filter sets'],
  ['panelLinks', 'Open public panels'],
  ['appsRead', 'Read names and tally from another app, without a key'],
  ['appsTake', 'Take from another app, without a key'],
];

// The sentence under the table, from the same rows. preset: {name, rows}.
export function whoTakes({ name, rows }) {
  if (!rows.takeNoSignIn) return `With ${name}, nobody can make takes with no sign-in.`;
  const apps = rows.appsTake ? ', and so can other apps without a key' : '';
  const tie = rows.tieNoSignIn ? '' : ', but not across routers';
  return `With ${name}, each person who can open Sode can make takes with no sign-in${tie}${apps}.`;
}

const NAME_MAX = 24;
const TITLE_MAX = 32; // a Router title, as config.Router.problems checks it
const PIN_MIN = 4;
const GROUP = 127; // the router's last group, which other control systems seldom use

// The wizard's fields from the hello's config, which SODE_* filled. Multi destination and its group use the config's value only when SODE_* set it (setup.env).
export function startAnswers(cfg = {}, setup = {}) {
  const env = setup.env || {};
  const group = String(env.group && cfg.salvoGroup != null ? cfg.salvoGroup : GROUP);
  return {
    name: '',
    pin: '',
    pin2: '',
    // The same default title as Add router in Settings > Routers: "Router A".
    routerTitle: cfg.routerTitle || `Router ${cfg.routerPrefix || 'A'}`,
    router: cfg.router || '',
    levels: String(cfg.levels || ''),
    levelNumbering: cfg.levelNumbering || '1',
    numberOffset: String(cfg.numberOffset ?? 1),
    fireMode: (env.fireMode && cfg.fireMode) || 'sequential',
    group,
    // Sode's device number for Protects: protectOf gives the group until the person types a number (protectTyped).
    protect: '',
    protectTyped: false,
    preset: setup.preset || 'standard',
  };
}

// Each tab keeps its answers in sessionStorage, so a tab that lost setup to Take control gets them back when it takes
// control again. sessionStorage, not localStorage: two tabs of one browser share localStorage, and a shared machine
// would keep a name and a router address. Never the PINs.
export const KEPT_KEY = 'sode-setup-answers';
const KEPT = ['name', 'routerTitle', 'router', 'levels', 'levelNumbering', 'numberOffset', 'fireMode', 'group', 'protect', 'preset'];

// Only a typed device number is kept, so a kept one is typed.
export const keptAnswers = (d) => Object.fromEntries(KEPT.map((k) => [k, k === 'protect' && !d.protectTyped ? undefined : d[k]]));

// The start answers with each kept answer put back; anything that is not a kept string is left out.
export function refillAnswers(d, kept) {
  const out = { ...d };
  if (!kept || typeof kept !== 'object') return out;
  for (const k of KEPT) if (typeof kept[k] === 'string') out[k] = kept[k];
  if (typeof kept.protect === 'string') out.protectTyped = true;
  return out;
}

// protectOf: the text of Sode's device number. Until the person types one it is protectFill: the Router salvo group in
// Router salvo mode (owner). A typed number stays, also when it is the same as the group or 0.
export const protectOf = (d) => (d.protectTyped ? d.protect : protectFill({ fireMode: d.fireMode, ['salvoGroup']: d.group }));

// The hint under Sode's device number.
export const protectHint = (d) =>
  d.protectTyped
    ? 'Sode sets Protects with this number. 0 is off.'
    : 'Sode sets Protects with this number. It is the Router salvo group until you type a number. 0 is off.';

// The Router step's Connection heading. Run setup again edits the router that is there, so it adds no first router.
export const connectionTitle = (again) => (again ? 'Connection' : 'Connection: Add your first router');

// The Done step's text, as parts for setupwizard.js to draw: a plain string, {strong} (the name), {num} (the address, in the number font)
// or {br}. preset is the full preset name, as "Open access".
export function doneParts(name, address, preset, linked) {
  const who = [{ strong: name }];
  const addr = { num: address };
  const rights = ` with ${preset} permissions.`;
  return [
    'Congratulations!',
    { br: true },
    'You are signed in as ',
    ...who,
    ...(linked ? [' and connected to the router at ', addr, rights] : [rights, ' The router at ', addr, ' has not answered yet, and Sode keeps trying.']),
  ];
}

// The help tip of Multi destination take behavior, in the wizard and in Settings > Routers (web/index.html,
// cfg-rt-fireMode-help, which a node test keeps the same). Facts: docs/reference.md (SODE_FIRE_MODE), docs/agents/salvos.md.
export const FIRE_MODE_TIP =
  'One after another: Sode sends each route alone, about 16 ms apart. Router salvo: the router holds all the routes and switches them together. The router must have router salvos, and the router salvo group must be free.';

// '' when SODE_* did not fill it.
export function envHint(setup, key) {
  const name = setup?.env?.[key];
  return name ? `Filled from ${name}.` : '';
}

export const pinMax = (cfg = {}) => cfg.maxPinLen || 8;

const wholeIn = (s, lo, hi) => /^\d+$/.test(String(s).trim()) && +s >= lo && +s <= hi;

export function stepProblem(d, i, max = 8) {
  switch (STEPS[i]?.[0]) {
    case 'welcome': {
      if (d.again) return ''; // Run setup again skips Add a first user
      const name = d.name.trim();
      if (!name) return 'Enter your name.';
      if ([...name].length > NAME_MAX) return `A name has at most ${NAME_MAX} characters.`;
      return restorePinProblem(d.pin, d.pin2, max);
    }
    case 'router':
      if ([...(d.routerTitle || '').trim()].length > TITLE_MAX) return `A Router title has at most ${TITLE_MAX} characters.`;
      if (!d.router.trim()) return 'Enter the router address.';
      if (!wholeIn(d.levels, 1, 256)) return 'Levels is a number from 1 to 256.';
      if (d.fireMode === 'native' && !wholeIn(d.group, 0, 127)) return 'Router salvo group is a number from 0 to 127.';
      if (d.fireMode === 'native' && !wholeIn(protectOf(d), 0, PROTECT_MAX)) return `Sode's device number is a number from 0 to ${PROTECT_MAX}.`;
      return '';
  }
  return '';
}

// Add a first user and a restore without PINs use it.
export function restorePinProblem(pin, pin2, max = 8) {
  if (!/^\d+$/.test(pin) || pin.length < PIN_MIN || pin.length > max) return `A PIN has ${PIN_MIN} to ${max} digits.`;
  if (pin !== pin2) return PINS_DIFFER;
  return '';
}

// One digit again and again, or each digit one up or one down from the last, also past 9 and 0.
export function simplePin(pin) {
  if (!/^\d+$/.test(pin) || pin.length < PIN_MIN) return false;
  const steps = new Set([...pin].slice(1).map((c, i) => (+c - +pin[i] + 10) % 10));
  return steps.size === 1 && [0, 1, 9].includes([...steps][0]);
}
export const SIMPLE_PIN = 'This PIN is easy to guess. You can still use it.';

// The footer shows a problem as a muted hint until it is a mistake: its field has text that is wrong. A field
// still empty, or a PIN still being typed, is no mistake yet.
export function problemIsMistake(d, i, max = 8) {
  if (!stepProblem(d, i, max)) return false;
  const has = (s) => String(s ?? '').trim() !== '';
  switch (STEPS[i]?.[0]) {
    case 'welcome': {
      const name = d.name.trim();
      if (!name) return false;
      if ([...name].length > NAME_MAX) return true;
      return pinMistake(d.pin, d.pin2, max);
    }
    case 'router':
      if ([...(d.routerTitle || '').trim()].length > TITLE_MAX) return true;
      if (!d.router.trim()) return false;
      if (!wholeIn(d.levels, 1, 256)) return has(d.levels);
      if (!wholeIn(d.group, 0, 127)) return has(d.group);
      return has(protectOf(d));
  }
  return false;
}

// A PIN problem is a mistake once Repeat PIN has text, or the PIN has a letter or too many digits. The first digits of
// the PIN in Repeat PIN are no mistake: the person still types.
export const pinMistake = (pin, pin2, max = 8) =>
  !!restorePinProblem(pin, pin2, max) && ((pin2 !== '' && !pin.startsWith(pin2)) || !/^\d*$/.test(pin) || pin.length > max);

// The mistake that shows under Repeat PIN and not in the footer.
export const PINS_DIFFER = 'The PINs differ.';
export const pinsDiffer = (pin, pin2, max = 8) => restorePinProblem(pin, pin2, max) === PINS_DIFFER && pinMistake(pin, pin2, max);

// Next asks one time when the router of the Router step does not answer.
export const NO_ANSWER_ASK = 'The router does not answer. Press Next again to go on without it.';
export const LEVELS_HINT = 'A take fails on a level that the router does not have. Set the number that the router has.';

// The restore page when some stores outside the config were not written.
export const restoreFailedText = (n) => `The restore is complete, but ${n === 1 ? '1 item was' : `${n} items were`} not written. Check panels and artwork.`;

// Each item that the restore plan refused, as "name: why". The answer is the server's restoreResult.
export function restoreRefused(out) {
  const lines = [];
  for (const c of Object.values(out?.plan?.categories || {})) {
    for (const it of c?.items || []) if (it.refused) lines.push(`${it.name || it.key}: ${it.refused}`);
  }
  return lines;
}

// The furthest step at or before want that every earlier step lets through.
export function stopAt(d, want, max) {
  for (let i = 0; i < want; i++) if (stepProblem(d, i, max)) return i;
  return want;
}

// A chip moves to a visited step until Finish; after it every step is locked.
export const chipGoes = (i, at, reached, finished) => !finished && i !== at && i <= reached;

// A visited step is not a finished one: a chip shows its check only when a later step was reached, and the Router step's
// only while the router answers.
export const chipDone = (i, at, reached, answers = true) => i !== at && i < Math.max(at, reached) && (answers || STEPS[i][0] !== 'router');

// The three Level numbering buttons show the real range of the router, as its detail view in Settings > Routers does:
// "1–17", "0–16" and "V, 1–16".
export function numberingChoices(n) {
  const top = wholeIn(n, 1, 256) ? +n : NaN;
  return ['1', '0', 'va'].map((mode) => [mode, numberingRange(top, mode)]);
}

// Repeat PIN stays on the page.
export function finishMessage(d, id) {
  return {
    t: 'setupFinish',
    id,
    setup: {
      name: d.name.trim(),
      pin: d.pin,
      title: (d.routerTitle || '').trim(),
      router: d.router.trim(),
      levels: +d.levels,
      levelNumbering: d.levelNumbering,
      numberOffset: +d.numberOffset,
      fireMode: d.fireMode,
      group: d.fireMode === 'native' ? +d.group : GROUP,
      protectDevice: d.fireMode === 'native' ? +protectOf(d) : 0,
      preset: d.preset,
    },
  };
}

const count = (n, word) => `${n} ${word}${n === 1 ? '' : 's'}`;

// The Router step's status line, or null before an address is typed.
export function routerLine(address, router, srcs, dsts) {
  if (!address.trim()) return null;
  if (router === 'up' && srcs + dsts > 0) return { ok: true, text: `Connected: ${count(srcs, 'source')} and ${count(dsts, 'destination')} discovered.` };
  return { ok: false, text: 'No answer yet. Sode keeps trying.' };
}

// The Level numbering guide's chips: the typed count in the picked numbering, with the kit swatch of each position.
// known is the hello's levels. A level past them gets the swatch and default color that the server would give it
// (config.LevelMap); defaults is the hello's levelDefaults.
export function guideLevels(n, numbering, known = [], defaults = []) {
  const top = wholeIn(n, 1, 256) ? +n : 0;
  return Array.from({ length: top }, (_, i) => {
    const ui = i + 1;
    const label = levelLabelOf([], numbering, ui);
    const k = known[i];
    const swatch = k?.swatch || (ui === 1 ? 'video' : String(((ui - 2) % 16) + 1).padStart(2, '0'));
    const color = k?.color || levelDefaultOf(defaults, ui);
    return color ? { ui, label, swatch, color } : { ui, label, swatch };
  });
}
