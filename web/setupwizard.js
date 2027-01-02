// The setup wizard (docs/agents/server.md, setup.go): a config file with no users opens it in
// place of the patch page. Nothing is sent but the Router step's address until Finish.
import { $, S, el, on, emit, onMsg, wsSend, icon, LINK_DOWN, routerData, routerSetting, showSlot } from './core.js';
import { statusText } from './statustext.js';
import { keepSignInToken } from './signin.js';
import { desktopOnly } from './desktoponly.js';
import { layout, onLayout } from './layout.js';
import { docsLink, setTopic } from './docslink.js';
import { restoring, restorePage, leaveRestore, wireRestore } from './setuprestore.js';
import { pinShow } from './pinshow.js';
import { levelPicks } from './levelbox.js';
import {
  STEPS,
  DONE,
  PRESET_ROWS,
  SHEET_CORNER,
  startAnswers,
  pinMax,
  stepProblem,
  problemIsMistake,
  stopAt,
  chipGoes,
  chipDone,
  numberingChoices,
  finishMessage,
  routerLine,
  guideLevels,
  envHint,
  KEPT_KEY,
  keptAnswers,
  refillAnswers,
  connectionTitle,
  doneParts,
  FIRE_MODE_TIP,
  protectOf,
  protectHint,
  whoTakes,
  pinsDiffer,
  NO_ANSWER_ASK,
  LEVELS_HINT,
} from './setupwizardrules.js';
import { pinWarning, differNote } from './pinwarning.js';
import { PROTECT_MAX } from './routerdetailrules.js';
import { readTab, writeTab } from './store.js';
import { setTone } from './tones.js';
import { glideTo } from './glide.js';
import { guardNext, afterPress } from './pressguard.js';

const root = document.documentElement;
let d = null; // the answers; null while the wizard is closed
let at = 0;
let reached = 0;
let finished = false;
let finishing = false; // Finish sent, no answer yet: its hello comes first
let seq = 0;
let asked = ''; // the address that Next asked about: no answer from it
let stepsAnswer = false; // answers() as the steps show it
let sentRouter = ''; // the address the server tries now
let routerTimer = 0;
let sheetPresets = []; // the hello's presets, kept: the hello after Finish has none
let filled = {}; // the hello's setup, for the "Filled from" hints.
// '' closed, 'claim' asked the server, 'run' this browser runs setup, 'wait' the wait page, 'code' asks the setup code.
// 'shut': Sode was set up before, and its settings are gone (setup.go setupShut).
let mode = '';
// The setup code (SODE_SETUP_CODE), in memory only. Each setupClaim sends it, since a reconnect is a new connection.
let code = '';
let codeErr = ''; // the server's refusal of the last code
let claiming = 0; // the id of the setupClaim with no answer yet.
let taken = false; // another browser took control from this one.
let free = false; // the browser that ran setup closed.
let again = null; // Run setup again (mode 'again'): {finish(d), cancel()} from setupagain.js

const max = () => pinMax(S.cfg || {});
// Run setup again keeps nothing: Cancel drops its answers.
const keep = () => d && !d.again && writeTab(KEPT_KEY, JSON.stringify(keptAnswers(d)));
const dropKept = () => writeTab(KEPT_KEY, null);
function readKept() {
  try {
    return JSON.parse(readTab(KEPT_KEY));
  } catch {
    return null;
  }
}
// The footer's note. Kind 'hint' (why Next is off, no mistake yet) and 'busy' (Saving…) are the kit's hint. Kind ''
// is an error: the kit's error note.
function footNote(text, kind = '') {
  const n = $('setup-err');
  n.textContent = text;
  n.classList.toggle('is-hint', kind === 'hint');
  n.classList.toggle('is-busy', kind === 'busy');
  n.classList.toggle('bl-hint', kind !== '');
  n.classList.toggle('bl-note', kind === '');
  setTone(n, kind === '' ? 'error' : 'info', 'text');
}
const showProblem = () => {
  const differ = STEPS[at][0] === 'welcome' && pinsDiffer(d.pin, d.pin2, max());
  const text = differ ? '' : stepProblem(d, at, max());
  footNote(text, text && !problemIsMistake(d, at, max()) ? 'hint' : '');
};
const hint = (key, ...more) => [...more, envHint(filled, key)].filter(Boolean).join(' ');

// h: el with attributes; a false or null attribute is left out.
function field(id, label, value, attrs = {}, hint = '', tip = '') {
  const input = el('input', { id, class: 'bl-input', autocomplete: 'off', ...attrs });
  input.value = value;
  return el(
    'div',
    { class: 'bl-field sode__field' },
    el('label', { for: id, tip: tip || null }, label),
    attrs.type === 'password' ? pinShow(input) : input,
    hint ? el('span', { class: 'bl-hint sode__hint' }, hint) : null,
  );
}

// label null: the section heading with id setup-<name>-label names the group.
function choice(name, label, opts, hint = '') {
  const group = el('span', { class: 'bl-btn-group', role: 'radiogroup', 'aria-labelledby': `setup-${name}-label` });
  for (const [v, t] of opts) {
    const id = `setup-${name}-${v}`;
    const input = el('input', { type: 'radio', class: 'bl-btn-check', name, id, value: v });
    input.checked = d[name] === v;
    group.append(input, el('label', { class: 'bl-btn', for: id }, t));
  }
  return el(
    'div',
    { class: 'bl-field sode__field' },
    label ? el('span', { class: 'bl-field__label sode__field-label', id: `setup-${name}-label` }, label) : null,
    group,
    hint ? el('span', { class: 'bl-hint sode__hint' }, hint) : null,
  );
}

const section = (title, sub, ...inner) => sectionAs(null, title, sub, ...inner);
// title is the heading text, or [text, a node after the heading] such as a help button.
function sectionAs(id, title, sub, ...inner) {
  const [text, after] = Array.isArray(title) ? title : [title, null];
  const h = el('h3', { class: 'bl-text-strong sode-setup__h', id }, text);
  const head = after ? el('div', { class: 'sode-setup__head' }, h, after) : h;
  return el('section', { class: 'bl-section sode-setup__section' }, head, sub ? el('p', { class: 'bl-hint sode-setup__sub' }, sub) : null, ...inner);
}

// A help button: it takes focus, so its tip shows from the keyboard too. It sits after a heading, so its tip opens
// from the button's left edge over the heading (tooltip.js keeps it off the section). The tip is the whole
// description and a screen reader does not read a tip, so a hidden copy describes the button.
const helpButton = (id, label, tip) =>
  el(
    'button',
    {
      type: 'button',
      class: 'bl-btn bl-btn--ghost bl-btn--icon sode__help',
      id,
      'aria-label': label,
      'aria-describedby': `${id}-text`,
      tip,
      tipPos: 'start',
    },
    icon('circle-help'),
    el('span', { class: 'bl-sr-only', id: `${id}-text` }, tip),
  );
const row = (...kids) => el('div', { class: 'sode-setup__row' }, ...kids);
const slot = (on, node) => (showSlot(node, on), node);
const row3 = (...kids) => el('div', { class: 'sode-setup__row sode-setup__row--3' }, ...kids);
const strong = (text) => el('span', { class: 'bl-text-strong' }, text);

const liveLine = () => routerLine(d.router, routerData('').link, routerData('').srcs.length, routerData('').dsts.length);
// Run setup again connects on Save, so it asks nothing.
const answers = () => !!d.again || !!liveLine()?.ok;

function statusLine() {
  // Run setup again moves no link before the save, so only the live address has a state.
  const line = d.again && d.router.trim() !== (S.routers[0]?.address || '') ? { ok: false, text: 'Connects on Save' } : liveLine();
  // The room of the line, so the answer moves no field.
  if (!line) return [slot(false, statusText('idle', '\u00a0'))];
  return [statusText(line.ok ? 'ok' : 'warn', el('span', null, line.text))];
}

// The link state is the field's last line, under its hint.
function addressField() {
  const box = field('setup-router', 'Address', d.router, { placeholder: '10.0.0.5:8910' }, hint('router'));
  box.append(el('div', { id: 'setup-router-status' }, ...statusLine()));
  return box;
}

const presets = () => sheetPresets;
const presetName = () => presets().find((p) => p.key === d.preset)?.name || d.preset;

function sheet() {
  const picked = (p) => (d.preset === p.key ? 'is-picked' : '');
  const head = el('tr', null, el('th', { class: 'bl-text-strong sode-setup__corner' }, el('span', { class: 'bl-check' }, SHEET_CORNER)));
  for (const p of presets()) {
    const input = el('input', { type: 'radio', class: 'bl-check__input', name: 'preset', id: `setup-preset-${p.key}`, value: p.key });
    input.checked = d.preset === p.key;
    if (input.checked) input.setAttribute('aria-describedby', 'setup-who');
    head.append(
      el(
        'th',
        { 'data-preset': p.key, class: picked(p) },
        el('label', { class: 'bl-check' }, input, el('span', { class: 'bl-check__label bl-text-strong' }, p.name)),
      ),
    );
  }
  const body = el('tbody');
  for (const [key, text] of PRESET_ROWS) {
    const row = el('tr', null, el('th', { scope: 'row' }, el('span', { class: 'sode-setup__cell' }, text)));
    for (const p of presets()) {
      const mark = p.rows[key]
        ? el('span', { class: 'sode-setup__cell sode-setup__yes' }, icon('check'), 'Yes')
        : el('span', { class: 'bl-text-muted sode-setup__cell sode-setup__no' }, icon('x'), 'No');
      row.append(el('td', { 'data-preset': p.key, class: picked(p) }, mark));
    }
    body.append(row);
  }
  return el('table', { class: 'bl-table bl-table--compact sode-setup__sheet' }, el('thead', null, head), body);
}

function whoLine() {
  const p = presets().find((x) => x.key === d.preset);
  return el('p', { class: 'bl-text-strong sode-setup__who', id: 'setup-who' }, p ? whoTakes(p) : '');
}

function doneText() {
  const linked = !!liveLine()?.ok;
  return doneParts(d.name.trim(), d.router.trim(), presetName(), linked).map((p) => {
    if (typeof p === 'string') return p;
    if (p.br) return el('br');
    return p.num != null ? el('span', { class: 'bl-text-num' }, p.num) : strong(p.strong);
  });
}

// The Level numbering guide: the main page's level chips for the typed count, display only.
function levelGuide() {
  const levels = guideLevels(d.levels, d.levelNumbering, routerData('').levels, S.levelDefaults);
  if (!levels.length) return null;
  const picks = levelPicks(levels, () => {});
  for (const b of picks) b.setAttribute('aria-pressed', 'true');
  const odd = levels.length % 2;
  const cols = Math.floor(levels.length / 2) + odd;
  // Past 12 columns the chips wrap to more rows, so a first level of 0 or V no longer stands alone.
  const grid = el('div', { class: `sode__levels${odd && cols <= 12 ? ' sode__levels--odd' : ''}`, inert: true }, ...picks);
  grid.style.setProperty('--sode-bar-cols', Math.min(cols, 12));
  const first = levels[0].label;
  const last = levels[levels.length - 1].label;
  return el('div', { class: 'sode__picker sode-setup__guide', role: 'img', 'aria-label': `Levels ${first} to ${last}` }, grid);
}

const nextLink = (text, section, href = '#settings') => el('li', null, el('a', { href, 'data-section': section }, text));

const VIEW = {
  // Run setup again has no Add a first user, so it starts at the Router step.
  welcome: () => {
    const pin = field('setup-pin', 'PIN', d.pin, { type: 'password', inputmode: 'numeric', placeholder: `4 to ${max()} digits` });
    const pin2 = field('setup-pin2', 'Repeat PIN', d.pin2, { type: 'password', inputmode: 'numeric' });
    pin2.append(differNote('setup-pin2-err', pin.querySelector('input'), pin2.querySelector('input'), max()));
    return [
      'Set up Sode',
      section(
        'Add a first user',
        'This user will be the administrator.',
        row3(field('setup-name', 'Name', d.name, { maxlength: '24' }), pin, pin2),
        pinWarning('setup-pin-simple', pin.querySelector('input')),
      ),
    ];
  },
  router: () => [
    'Router setup',
    section('Router', '', row(field('setup-routerTitle', 'Router title', d.routerTitle, { maxlength: '32' }), el('div'))),
    section(connectionTitle(d.again), '', row(addressField(), el('div'))),
    section(
      'Levels and numbers',
      '',
      row(field('setup-levels', 'Levels', d.levels, { type: 'number', min: '1', max: '256' }, hint('levels', LEVELS_HINT)), el('div')),
      row(choice('levelNumbering', 'Level numbering', numberingChoices(d.levels), hint('levelNumbering')), levelGuide() || el('div')),
      choice(
        'numberOffset',
        'Source and destination numbers',
        [
          ['1', 'Start at 1'],
          ['0', 'Start at 0'],
        ],
        hint('numberOffset'),
      ),
    ),
    sectionAs(
      'setup-fireMode-label',
      ['Multi destination take behavior', helpButton('setup-fireMode-help', 'About Multi destination take behavior', FIRE_MODE_TIP)],
      'How Sode sends a take with many destinations.',
      choice(
        'fireMode',
        null,
        [
          ['sequential', 'One after another'],
          ['native', 'Router salvo'],
        ],
        hint('fireMode'),
      ),
      // The row keeps its room, so a press on the choice moves nothing.
      slot(
        d.fireMode === 'native',
        row(
          field(
            'setup-group',
            'Router salvo group',
            d.group,
            { type: 'number', min: '0', max: '127' },
            hint('group', 'Use a group that nothing else on the router uses.'),
          ),
          field('setup-protect', "Sode's device number", protectOf(d), { type: 'number', min: '0', max: String(PROTECT_MAX) }, protectHint(d)),
        ),
      ),
    ),
  ],
  access: () => ['Access', ...(hint('preset') ? [el('p', { class: 'bl-hint sode__hint', id: 'setup-preset-hint' }, hint('preset'))] : []), sheet(), whoLine()],
  done: () => [
    'Sode is set up',
    el(
      'div',
      { class: 'sode-setup__done' },
      el(
        'div',
        null,
        el('p', { id: 'setup-done-text' }, ...doneText()),
        el('button', { type: 'button', class: 'bl-btn bl-btn--ok bl-btn--lg', id: 'setup-open' }, 'Open Sode'),
      ),
      el(
        'nav',
        { class: 'sode-setup__next', 'aria-label': 'Next steps' },
        el('h3', { class: 'bl-label' }, 'Next steps'),
        el(
          'ul',
          null,
          // Add another router only goes to Routers: Add router there would start a router that is not saved.
          nextLink('Add another router', 'routers'),
          nextLink('Adjust level colors', 'level-colors'),
          nextLink('Add more users', 'users'),
          nextLink('Create your first panel', null, 'panels/editor'),
        ),
      ),
    ),
  ],
};

// Run setup again has no Add a first user and no Done: Finish opens the Save review. at counts in STEPS either way.
const first = () => (d?.again ? 1 : 0);
const last = () => (d?.again ? DONE - 1 : DONE);

function renderSteps() {
  stepsAnswer = answers();
  const list = [];
  STEPS.forEach(([, name], i) => {
    if (i < first() || i > last()) return;
    const now = i === at;
    const done = chipDone(i, at, reached, answers());
    const go = chipGoes(i, at, reached, finished);
    // The kit's breadcrumbs show the steps in order. A step you can go back to is a ghost button. The step you are on
    // is strong text with aria-current, and a later step is muted text. The open number sits in a plain kit badge. A
    // done step shows a check before its number. A later number has no badge.
    const num = String(i + 1 - first());
    const kids = [
      ...(done ? [el('span', { class: 'sode-setup__dot' }, icon('check'))] : []),
      el('span', { class: done ? 'bl-num' : `bl-num sode-setup__dot${now ? ' bl-badge' : ''}` }, num),
      el('span', { class: 'sode-setup__label' }, name),
    ];
    const chip = go
      ? el('button', { type: 'button', class: 'bl-btn bl-btn--ghost bl-btn--sm sode-setup__chip', 'data-go': String(i) }, ...kids)
      : el('span', { class: `sode-setup__chip ${now ? 'bl-text-strong' : 'bl-text-muted'}`, 'aria-current': now ? 'step' : null }, ...kids);
    list.push(el('li', { class: now ? 'is-now' : done ? 'is-done' : '' }, chip));
  });
  $('setup-steps').replaceChildren(...list);
}

const KEYS = {
  'setup-name': 'name',
  'setup-pin': 'pin',
  'setup-pin2': 'pin2',
  'setup-routerTitle': 'routerTitle',
  'setup-router': 'router',
  'setup-levels': 'levels',
  'setup-group': 'group',
  'setup-protect': 'protect',
};

// The Docs link of the wizard's header, by step.
const HELP = { router: 'routers', access: 'locks', done: 'take' };
const help = docsLink('setup', 'setup');
// After the header and not in it: the kit writes a panel's header in capitals.
$('setup-title').parentElement.after(help);
const waitHelp = docsLink('setup', 'setup');
$('setup-wait-title').parentElement.after(waitHelp);

function render(focus) {
  leaveRestore();
  const step = STEPS[at][0];
  renderSteps();
  const [title, ...body] = VIEW[step]();
  $('setup-title').textContent = title;
  setTopic(help, d.again ? 'setupAgain' : HELP[step] || 'setup');
  $('setup-body').replaceChildren(...body);
  $('setup-foot').hidden = step === 'done';
  $('setup-back').hidden = at === 0 && !d.again;
  // Cancel is the kit's outline button; Finish, which ends the wizard, is the kit's finish (bl-btn--ok).
  $('setup-back').textContent = at === first() ? 'Cancel' : 'Back';
  $('setup-back').classList.toggle('bl-btn--outline', at === first());
  $('setup-restore').hidden = step !== 'welcome' || !!d.again;
  $('setup-next').hidden = false;
  $('setup-next').textContent = { access: 'Finish' }[step] || 'Next';
  $('setup-next').classList.toggle('bl-btn--ok', step === 'access');
  showProblem();
  check();
  const f = focus ? $(focus) : $('setup-body').querySelector('input:not([type="radio"])');
  if (f) {
    // A redraw after a choice keeps its scroll place, so the choice stays under the pointer.
    f.focus({ preventScroll: !!focus });
    if (focus && f.type === 'text') f.setSelectionRange(f.value.length, f.value.length);
  } else if (step === 'done') $('setup-open')?.focus();
}

function check() {
  $('setup-next').disabled = finishing || !!stepProblem(d, at, max());
}

function go(i) {
  at = stopAt(d, i, max());
  render();
}

// The server moves its link to a typed address after a pause, so the status line can say if it answers.
function tryRouter() {
  clearTimeout(routerTimer);
  if (d?.again) return;
  routerTimer = setTimeout(() => {
    const addr = d?.router.trim();
    if (!addr || addr === sentRouter) return;
    sentRouter = addr;
    wsSend({ t: 'setupRouter', id: ++seq, router: addr });
  }, 600);
}

function paintRouter() {
  if (!d) return;
  $('setup-router-status')?.replaceChildren(...statusLine());
  if (answers() !== stepsAnswer) afterPress(() => d && renderSteps());
  if (asked && answers()) {
    asked = '';
    if (!finishing) showProblem();
  }
}

function paintDone() {
  const box = d && finished && $('setup-done-text');
  if (box) box.replaceChildren(...doneText());
}

$('setup-body').addEventListener('input', (e) => {
  const t = e.target;
  const k = KEYS[t.id] || t.name;
  if (!d || !k) return;
  if (t.type === 'radio' && !t.checked) return;
  d[k] = t.value;
  // Sode's device number follows the group until the person types a number; then its hint stops saying so.
  const p = $('setup-protect');
  if (k === 'protect' && !d.protectTyped) {
    d.protectTyped = true;
    const h = p?.parentElement.querySelector('.bl-hint');
    if (h) h.textContent = protectHint(d);
  } else if (k === 'group' && p && !d.protectTyped) p.value = protectOf(d);
  keep();
  if (k === 'router') {
    tryRouter();
    paintRouter();
  }
  if (t.type === 'radio' || k === 'levels') render(t.id);
  else check();
  if (!finishing) showProblem();
});

$('setup-body').addEventListener('click', (e) => {
  const cell = e.target.closest('[data-preset]');
  if (cell && d && d.preset !== cell.dataset.preset) {
    d.preset = cell.dataset.preset;
    keep();
    render(`setup-preset-${d.preset}`);
    return;
  }
  const next = e.target.closest('.sode-setup__next a[data-section]');
  if (next) {
    e.preventDefault();
    openSode();
    emit('settingsOpen');
    const section = document.querySelector(`fieldset[data-section="${next.dataset.section}"]`);
    if (section) glideTo(section, 'start');
    return;
  }
  if (e.target.closest('#setup-open')) openSode();
});

$('setup-body').addEventListener('keydown', (e) => {
  if (e.key !== 'Enter' || e.target.tagName !== 'INPUT' || $('setup-next').disabled) return;
  e.preventDefault();
  $('setup-next').click();
});

$('setup-steps').addEventListener('click', (e) => {
  const b = e.target.closest('[data-go]');
  if (b) go(+b.dataset.go);
});

$('setup-back').addEventListener('click', () => {
  if (restorePage()) return restorePage().back();
  if (d?.again && at === first()) closeAgain(false);
  else go(Math.max(first(), at - 1));
});

$('setup-next').addEventListener('click', (e) => {
  if (restorePage()) return restorePage().next();
  if (stepProblem(d, at, max())) return;
  if (STEPS[at][0] === 'router' && !answers() && asked !== d.router.trim()) {
    asked = d.router.trim();
    footNote(NO_ANSWER_ASK, 'hint');
    return guardNext(e);
  }
  if (STEPS[at][0] !== 'access') {
    at++;
    reached = Math.max(reached, at);
    render();
    return;
  }
  if (d.again) return closeAgain(true);
  // Finish sends every answer at once, so a wizard left half done leaves nothing behind.
  if (!wsSend(finishMessage(d, ++seq))) {
    footNote(LINK_DOWN);
    return;
  }
  finishing = true;
  check();
  footNote('Saving…', 'busy');
});

onMsg('setupFinishResult', (m) => {
  if (!d || m.id !== seq) return;
  finishing = false;
  if (!m.ok && !S.setup) return openSode(); // another browser finished first
  if (!m.ok) {
    footNote(m.err || 'Setup was refused.');
    check();
    return;
  }
  keepSignInToken(m);
  dropKept();
  finished = true;
  at = reached = DONE;
  render();
});

wireRestore({ max, back: () => render() });

function openSode() {
  d = null;
  mode = '';
  root.removeAttribute('data-sode-setup');
  $('setup').hidden = true;
  if (layout() === 'desktop') $('src')?.focus();
}

// The server gives setup to one browser (setup.go). A phone never asks for it.
function claim(take = false) {
  if (layout() === 'phone' || claiming || mode === 'shut') return;
  if (S.setup?.code && !code) return toCode(mode === 'code' ? codeErr : '');
  claiming = ++seq;
  if (!wsSend({ t: 'setupClaim', id: claiming, ...(take ? { take: true } : {}), ...(code ? { code } : {}) })) claiming = 0;
}

// A hello asks again; the page then keeps what is typed.
function toCode(err) {
  if (mode === 'code' && err === codeErr) return;
  d = null;
  mode = 'code';
  codeErr = err;
  show();
}

function codePage() {
  $('setup-wait-title').textContent = 'Enter the setup code';
  setTopic(waitHelp, 'setupCode');
  const input = el('input', {
    type: 'password',
    class: 'bl-input',
    id: 'setup-code',
    autocomplete: 'off',
    spellcheck: 'false',
    'aria-label': 'Setup code',
  });
  const form = el(
    'form',
    { class: 'sode-setup__code', id: 'setup-code-form' },
    input,
    el('button', { type: 'submit', class: 'bl-btn', id: 'setup-code-go' }, 'Continue'),
  );
  form.addEventListener('submit', (e) => {
    e.preventDefault();
    code = input.value.trim();
    if (code) claim();
  });
  const kids = [el('p', null, 'Sode was started with a setup code. Enter it to run setup in this browser.'), form];
  if (codeErr) kids.push(el('p', { class: 'sode__error-text', id: 'setup-code-err', role: 'alert' }, codeErr));
  $('setup-wait-body').replaceChildren(...kids);
  input.focus();
}

function startWizard() {
  if (d) return;
  // The wizard sets up the first router: its settings come from the hello's routers list.
  const r0 = S.routers[0] || {};
  const router = {
    routerTitle: r0.title,
    routerPrefix: r0.prefix,
    router: r0.address,
    levels: routerSetting(r0, 'levels'),
    levelNumbering: r0.levelNumbering,
    numberOffset: r0.numberOffset,
  };
  d = refillAnswers(startAnswers({ ...S.cfg, ...router, fireMode: r0.fireMode, salvoGroup: r0.salvoGroup }, S.setup), readKept());
  filled = S.setup;
  sentRouter = (r0.address || '').trim();
  // A kept address the server does not try now: move the link to it, as typing it would.
  if (d.router.trim() !== sentRouter) tryRouter();
  at = reached = 0;
  finished = finishing = false;
  render();
}

function shutPage() {
  $('setup-wait-title').textContent = 'Settings are missing';
  setTopic(waitHelp, 'setupShut');
  $('setup-wait-body').replaceChildren(
    el('p', null, 'Sode was set up before, but config.yaml has no users now. So setup is shut, and nobody can take control of Sode here.'),
    el(
      'p',
      null,
      'On the server, stop Sode. Put config.yaml.prev or another good copy in the place of config.yaml, and start Sode. To restore a backup or to set up Sode again, start it with SODE_SETUP_CODE.',
    ),
  );
}

function waitPage() {
  if (mode === 'shut') return shutPage();
  const phone = layout() === 'phone';
  if (mode === 'code' && !phone) return codePage();
  $('setup-wait-title').textContent = phone ? 'Sode is not set up yet' : 'Setup is running in another browser';
  setTopic(waitHelp, 'setup');
  const kids = [];
  if (taken && !phone) kids.push(el('p', { class: 'bl-text-strong', id: 'setup-taken' }, 'Another browser took control. This browser keeps your answers.'));
  else if (free && !phone) kids.push(el('p', { class: 'bl-text-strong', id: 'setup-free' }, 'The other browser closed or lost its connection.'));
  if (phone) kids.push(desktopOnly('set it up', '', { flush: true }));
  else {
    kids.push(el('button', { type: 'button', class: 'bl-btn', id: 'setup-take', tip: 'The other browser keeps its answers', tipPos: 'start' }, 'Take control'));
  }
  $('setup-wait-body').replaceChildren(...kids);
}

function show() {
  const wizard = (mode === 'run' || mode === 'again') && layout() !== 'phone';
  const wait = !wizard && (['wait', 'code', 'shut'].includes(mode) || layout() === 'phone');
  $('setup-dialog').hidden = !wizard;
  $('setup-steps').hidden = !wizard;
  $('setup-wait').hidden = !wait;
  if (wait) waitPage();
}

// dropped: another browser took control, so this one's answers go.
function toWait(dropped) {
  d = null;
  mode = 'wait';
  if (dropped) taken = true;
  show();
}

$('setup-wait-body').addEventListener('click', (e) => {
  if (e.target.closest('#setup-take')) claim(true);
});

onMsg('setupClaimResult', (m) => {
  if (m.id !== claiming) return;
  claiming = 0;
  if (!S.setup || finished || finishing) return;
  if (!m.ok && m.code) {
    code = '';
    return toCode(m.err);
  }
  if (!m.ok) return toWait(mode === 'run');
  mode = 'run';
  taken = free = false;
  // A reconnect lost the hold, and the server put back the address this page had moved.
  if (d && sentRouter && (S.routers[0]?.address || '') !== sentRouter) {
    sentRouter = '';
    tryRouter();
  }
  show(); // first, since a hidden field takes no focus
  startWizard();
});

onMsg('setupTaken', () => {
  if (S.setup && mode === 'run' && !finished) toWait(true);
});

// Take control stays the only way to move setup, since the browser that closed can be a reload.
onMsg('setupFree', () => {
  if (!S.setup || mode !== 'wait') return;
  free = true;
  show();
});

on('hello', () => {
  if (mode === 'again') return;
  if (S.setup) {
    if (!mode) {
      sheetPresets = S.setup.presets || [];
      // Desktop shows nothing until the claim answers, so the first browser never sees the wait page.
      mode = S.setup.shut ? 'shut' : layout() === 'phone' ? 'wait' : 'claim';
      root.setAttribute('data-sode-setup', '');
      $('setup').hidden = false;
      show();
    }
    // Every hello asks again: after a reconnect the server no longer knows this browser runs setup.
    if (!finished && !finishing) claim();
    paintDone();
    return;
  }
  // Another browser finished setup: this one has nothing to save any more.
  dropKept();
  if (mode && !finished && !finishing && !restoring()) openSode();
  paintDone();
});

on('conn', () => {
  paintRouter();
  paintDone();
});
on('names', () => {
  paintRouter();
  paintDone();
});
onLayout(() => {
  if (mode === 'again' && layout() === 'phone') return closeAgain(false);
  if (!mode) return;
  show();
  if (mode === 'wait') claim();
});

// Run setup again (setupagain.js): the same steps over Settings, with no Add a first user and no Done. Nothing is sent here;
// Finish hands the answers back to stage into the one Save.
export function openAgain(answers, presets, hooks) {
  if (mode || layout() === 'phone') return;
  d = answers;
  // The first run's SODE_* hints are not true of the saved values.
  filled = {};
  again = hooks;
  sheetPresets = presets;
  at = reached = 1;
  finished = finishing = false;
  mode = 'again';
  root.setAttribute('data-sode-setup', '');
  $('setup').hidden = false;
  show();
  render();
}

// finish: true hands the answers to Finish, false is Cancel.
export function closeAgain(finish) {
  if (mode !== 'again') return;
  const answers = d;
  const hooks = again;
  d = again = null;
  mode = '';
  root.removeAttribute('data-sode-setup');
  $('setup').hidden = true;
  if (finish) hooks.finish(answers);
  else hooks.cancel();
}

// Before settings.js, which leaves Settings on Escape.
document.addEventListener(
  'keydown',
  (e) => {
    if (mode !== 'again' || e.key !== 'Escape') return;
    e.preventDefault();
    e.stopImmediatePropagation();
    closeAgain(false);
  },
  true,
);
