// Static check of the color roles (docs/color-roles.md). Each color has one job, and Take is amber. Red is failure
// only, and healthy and info states show no color. TestChromeColorRoles checks the pages themselves.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';

const dir = join(dirname(fileURLToPath(import.meta.url)), '..');
const files = readdirSync(dir).filter((f) => /\.(js|css|html)$/.test(f));
const src = new Map(files.map((f) => [f, readFileSync(join(dir, f), 'utf8')]));
const doc = readFileSync(join(dir, '..', 'docs', 'color-roles.md'), 'utf8');
const using = (re) => files.filter((f) => re.test(src.get(f)));
// Each CSS rule with its file.
const sodeRules = () =>
  files
    .filter((f) => f.endsWith('.css'))
    .flatMap((f) => (src.get(f).match(/[^{}]+\{[^}]*\}/g) || []).map((r) => [f, r.replace(/\/\*[\s\S]*?\*\//g, '').trim()]));

// Buttons are the kit's variants as they are (ADR 0014, "Kit wins everywhere"). --commit applies unsaved changes and
// is every Take. --ok completes a task. --danger cannot be undone. One button never has two of them.
test('a button has one kit variant: commit, ok or danger', () => {
  const both = [...src]
    .filter(([f]) => !f.endsWith('.css'))
    .flatMap(([f, s]) =>
      s.split('\n').flatMap((l, i) => ((l.match(/bl-btn--(commit|ok|danger)\b/g) || []).length > 1 && !/toggle/.test(l) ? [`${f}:${i + 1}`] : [])),
    );
  assert.deepEqual(both, []);
  assert.ok(using(/bl-btn--ok\b/).length > 5, 'the kit finish button is in use');
});

test('each bl-btn--danger is an action that cannot be undone, named in docs/color-roles.md', () => {
  for (const f of using(/bl-btn--danger/)) assert.ok(doc.includes(f), `${f} uses bl-btn--danger but docs/color-roles.md does not name it`);
});

test('every Take control is amber, never the red button', () => {
  const takes = [
    // The page's Take starts plain: desktop.js makes it amber once it has a route to take.
    [/class="bl-btn sode__patch disabled" id="patch"/, 'index.html'],
    [/class="bl-btn bl-btn--commit sode__confirm-ok" data-commit id="confirm-ok">Take/, 'index.html'],
    // A Take is a commit, not a device state, so its Confirm's head is the kit's plain head (warn is device state).
    [/bl-modal__header"><span class="bl-modal__title" id="confirm-title">Confirm take/, 'index.html'],
    [/class="bl-btn bl-btn--commit sode__confirm-ok" data-commit id="confirm-ok">Take/, 'panel.html'],
    [/bl-modal__header"><span class="bl-modal__title" id="confirm-title">Confirm take/, 'panel.html'],
    [/'bl-modal__header', el\('span', \{ class: 'bl-modal__title', id: 'confirm-title' \}, 'Confirm take'\)/, 'panelmount.js'],
    [/commitLook\(btn\('bl-btn--commit', 'Take', null, 'confirm-ok'\), true\)/, 'panelmount.js'],
    [/'bl-btn bl-btn--commit bl-btn--lg sode-panel__take sode-gridpanel__take'/, 'gridpaneltake.js'],
    [/act\('bl-btn--commit bl-btn--lg sode-gridpop__take'/, 'gridpopup.js'],
    [/commitLook\(\$\('patch'\), !t\.ok && !t\.disabled\)/, 'desktop.js'],
    [/commitLook\(\$\('m-go'\), last && !t\.ok\)/, 'mobile.js'],
  ];
  for (const [re, f] of takes) assert.match(src.get(f), re, f);
  // The Take cells and buttons, the phone's sheet and slider: no red.
  const rules = [...files.filter((f) => f.endsWith('.css')).flatMap((f) => src.get(f).match(/[^{}]+\{[^}]*\}/g) || [])];
  const take = rules.filter((r) => /sode-panel__take|sode-gridpanel__take|sode__slide|sode-m__sheet|sode-ov__k-take|sode__patch/.test(r.split('{')[0]));
  assert.ok(take.length > 5);
  for (const r of take) assert.doesNotMatch(r, /--bl-status-error|--bl-danger-hover|--bl-hue-red/, r);
});

test('info and healthy states show no color', () => {
  assert.deepEqual(using(/bl-badge--info|bl-banner--info|bl-toast--info|bl-badge--ok|--bl-status-info/), []);
  // Green is routed only, and the kit's ok status is grey. So routed green is --bl-confirm. The panels use it for
  // the current source, the pending source and the connected ring. The Tie line picker uses it for the bar of a tie
  // line that carries the source already.
  assert.deepEqual(using(/--bl-status-ok/), []);
  assert.match(src.get('panels.css'), /\[data-s="current"\] \{\s*background-color: var\(--bl-confirm\);/);
  assert.match(src.get('panels.css'), /\[data-result="connected"\] \{\s*box-shadow: [^;]*var\(--bl-confirm\);/);
  assert.match(src.get('tiepicker.css'), /\.sode-tiepick__choice--has \{\s*--sode-state-c: var\(--bl-confirm\);\s*\}/);
  assert.doesNotMatch(src.get('panels.css'), /\.sode-panel__status--ok \{[^}]*--bl-status-ok/);
});

test('every state row in docs/color-roles.md names a non-color cue', () => {
  const state = doc.split('## State')[1].split('\n\n')[1];
  const rows = state.split('\n').filter((l) => l.startsWith('| ') && !l.startsWith('| Role') && !l.startsWith('|---'));
  assert.ok(rows.length >= 6);
  for (const r of rows) {
    const cells = r.split('|').map((c) => c.trim());
    assert.ok(cells[4]?.length > 5, `no cue in: ${r}`);
  }
});

// A status modifier built from a template ("bl-btn--${s}") hides its color from the checks above, so each one is a literal.
test('status modifier classes are literals, never built from a template', () => {
  assert.deepEqual(using(/bl-(btn|alert|toast|icon|badge|note|progress__bar)--(\$\{|['"`]\s*\+)/), []);
});

test('green is routed only: no green or blue status modifier, and a Take result is neutral', () => {
  assert.deepEqual(using(/bl-(icon|badge|note)--ok\b|bl-(icon|alert|note)--info\b/), []);
  // A result's countdown bar has its result's tone: the kit's ok bar is grey (--bl-status-ok), the bare bar the accent.
  assert.match(src.get('tones.js'), /\n  progress: 'bl-progress__bar bl-progress__bar--ok',/);
  assert.match(src.get('banner.js'), /tone\(r\.kind, 'progress'\)/);
  // A Take that succeeded (kind 'ok': plans.js, and a take with tie routes, tieflow.js) is neutral as every other
  // result (G7). No result banner is green.
  assert.match(src.get('tones.js'), /\n  ok: NEUTRAL,\n  done: NEUTRAL,\n  info: NEUTRAL,/);
  assert.match(src.get('banner.js'), /tone\(r\.kind, 'alert'\)/);
  assert.deepEqual(using(/sode-alert--routed/), []);
  assert.deepEqual(using(/(showResult|setResult)\(\s*\{?\s*(kind:\s*)?'ok'|kind: 'ok', title/), ['plans.js', 'tieflow.js']);
});

// The kit's plain alert and toast are its info blue, and its ok status is grey. So a neutral alert or toast is the
// kit's ok one, as it is.
test('a neutral alert and toast have no blue: the kit ok class on each one', () => {
  assert.match(src.get('tones.js'), /const NEUTRAL = \{[^}]*alert: 'bl-alert bl-alert--ok',[^}]*toast: 'bl-toast bl-toast--ok',/);
  const plain = [...src].flatMap(([f, s]) =>
    [...s.matchAll(/['"`](bl-(alert|toast))( [^'"`]*)?['"`]/g)].filter((m) => !/--/.test(m[3] || '')).map((m) => `${f}: ${m[0]}`),
  );
  assert.deepEqual(plain, []);
});

// One status tone table (tones.js): each kind has one class per surface, and the builders read it.
test('the status tone table: one color per kind, read by the builders', async () => {
  const { tone } = await import('../tones.js');
  // G7, G10, approval waits, refused saves, holds, a lost router, no data, staged (G8).
  assert.equal(tone('ok', 'alert'), 'bl-alert bl-alert--ok');
  assert.equal(tone('failed', 'text'), 'bl-note--error');
  assert.equal(tone('waiting', 'toast'), 'bl-toast bl-toast--ok');
  assert.equal(tone('waiting', 'note'), 'bl-note');
  assert.equal(tone('refused', 'note'), 'bl-note bl-note--error');
  assert.equal(tone('protect', 'badge'), 'bl-badge');
  assert.equal(tone('routerDown', 'alert'), 'bl-alert bl-alert--error');
  assert.equal(tone('noData', 'badge'), 'bl-badge bl-badge--idle');
  assert.equal(tone('staged', 'badge'), 'bl-badge sode-badge--staged');
  // Purple is no data only, and orange (the staged badge) reads --bl-view.
  assert.deepEqual(using(/--idle'/), ['tones.js']);
  assert.match(src.get('base.css'), /\.sode-badge--staged \{[^}]*color: var\(--bl-view\);/);
  for (const f of [
    'banner.js',
    'approvalcards.js',
    'panelwatch.js',
    'protects.js',
    'savereview.js',
    'settingssave.js',
    'degradedview.js',
    'history.js',
    'plans.js',
  ])
    assert.match(src.get(f), /from '\.\/tones\.js'/, `${f} reads the tone table`);
  // Only the table names a status modifier in a script; static HTML cannot import it.
  const scripts = using(/bl-(badge|alert|note|toast|banner|dot)--(warn|error|ok|idle)\b/).filter((f) => f.endsWith('.js'));
  assert.deepEqual(scripts, ['tones.js']);
  // An approval card waits with no color; a hold is never amber; the Degraded note is red.
  assert.doesNotMatch(src.get('approvalcards.js'), /bl-toast--/);
  assert.doesNotMatch(src.get('protects.js'), /bl-badge--warn/);
  assert.match(src.get('index.html'), /class="bl-alert bl-alert--error sode__degraded" id="conn-degraded"/);
});

test('unsaved work is amber, never red, and a clean Save has no state color', () => {
  // The Exit warning is plain strong text: the commit frame and the amber Save carry the meaning, and warn is device state.
  assert.match(src.get('index.html'), /class="bl-note bl-text-strong" id="settings-unsaved"/);
  // The Presets dialog's Save is beside its Take, so it is never amber (owner). It keeps its place and is off while
  // nothing is unsaved.
  assert.doesNotMatch(src.get('presetdialog.js'), /commitLook\(saveBtn/);
  assert.doesNotMatch(src.get('presetdialog.js'), /saveBtn\.hidden/);
  assert.match(src.get('presetdialog.js'), /saveBtn\.disabled = [^;\n]*!dirty/);
  // Settings: the kit's commit frame and an amber Save while edits are unsaved, busy while a Save waits.
  // One save state, with one table row each, and one writer of the frame (frameSaveState).
  const save = src.get('settingssave.js');
  assert.match(save, /unsaved: \{[^}]*button: 'bl-btn--commit'[^}]*frame: 'commit'/);
  assert.match(save, /saving: \{[^}]*frame: 'busy'/);
  assert.equal(save.match(/setWindowState\(/g).length, 2, 'only frameSaveState writes the frame');
  assert.match(
    save,
    /export function frameSaveState\(\) \{\n  const frame = [^\n]*\n  setWindowState\('commit', frame === 'commit'\);\n  setWindowState\('busy', frame === 'busy'\);/,
  );
  assert.doesNotMatch(src.get('settings.js'), /setWindowState/);
  assert.match(src.get('settings.js'), /frameSaveState\(\)/);
  assert.match(src.get('index.html'), /<div class="bl-savebar sode__savebar">/);
});

test("window states are the kit's, with literal classes", () => {
  const ws = src.get('windowstate.js');
  for (const c of ['bl-state-offline', 'bl-state-commit', 'bl-state-busy']) assert.ok(ws.includes(`'${c}'`), c);
  // setOffline puts the lost link on <html> and on the frame. The pages with the shared page header show it too
  // (/panels, the panel editor, /log). A panel page sets data-conn.
  assert.match(ws, /export function setOffline\(down\) \{\n  document\.documentElement\.dataset\.conn = [^\n]*\n  setWindowState\('offline', down\);/);
  for (const f of ['desktop.js', 'panelsbar.js']) assert.match(src.get(f), /setOffline\(!!c\.down\)/, f);
  assert.match(src.get('panelwait.js'), /setOffline\(!!o\)/);
  for (const f of ['desktop.js', 'panelsbar.js', 'panelwait.js']) assert.doesNotMatch(src.get(f), /dataset\.conn =/, f);
  for (const f of ['index.html', 'panels.html', 'paneleditor.html', 'panelpublic.html', 'log.html'])
    assert.match(src.get(f), /<div class="sode__frame" aria-hidden="true"><\/div>/, f);
  // One router of several lost is the conn chip's error, not the window's offline.
  assert.match(src.get('connview.js'), /toggle\('bl-conn--error', mark\.down > 0\)/);
  // Sode's own red outline is gone.
  assert.doesNotMatch(src.get('base.css'), /\.sode__frame \{[^}]*--bl-status-error/);
});

// The kit: location and values are neutral (--bl-current, --bl-latch), and the accent is focus, selection and the
// main action only.
test('location and values never read the accent', () => {
  const located =
    /is-now|is-done|is-picked|sode__filters-btn|sum-row--on|sode__chip-key|sode__topic|sode__review-topic|sode__acct|sode-lock__who-user|sode__links/;
  const hits = sodeRules()
    .filter(([, r]) => located.test(r.split('{')[0]) && /--bl-accent(-hover|-wash|-muted)?\)/.test(r.split('{')[1]))
    .map(([f, r]) => `${f} ${r.split('{')[0].trim()}`);
  assert.deepEqual(hits, []);
  assert.match(src.get('filters.js'), /toggle\('bl-btn--selected', lit\)/);
});

// --bl-commit is the text-safe amber; a surface is --bl-commit-fill with --bl-text-on-commit (llms.txt).
test('an amber surface is the commit fill', () => {
  const hits = sodeRules()
    .filter(([, r]) => /background(-color)?:[^;]*var\(--bl-commit\)/.test(r))
    .map(([f, r]) => `${f} ${r.split('{')[0].trim()}`);
  assert.deepEqual(hits, []);
});

test('no modifier class whose CSS is gone', () => {
  assert.deepEqual(using(/sode__role-badge/), []);
});

// Seam of the color roles and the tie line UI: tie lines use --bl-tieline, and only tie lines use it. The users: the
// picker's cable (its dot is the kit's radio). Also the wire of the tie confirm page and the Via marks. The chosen
// choice has no fill (O3): no identity fill outside panel pages.
test('only tie lines use --bl-tieline: the picker cable and the Via marks', () => {
  const rules = files.filter((f) => f.endsWith('.css')).flatMap((f) => (src.get(f).match(/[^{}]+\{[^}]*\}/g) || []).map((r) => [f, r]));
  const head = (r) =>
    r
      .split('{')[0]
      .replace(/\/\*[\s\S]*?\*\//g, '')
      .trim();
  const users = rules.filter(([, r]) => /--bl-tieline/.test(r.split('{')[1])).map(([f, r]) => `${f} ${head(r)}`);
  assert.deepEqual(users.sort(), [
    'gridpanel.css .sode-gridpanel__xp[data-tie-via]:not([data-n], [data-skip])::after',
    'sodeparts.css .sode-chip--tie',
    'tiepicker.css .sode-tieconfirm__wire',
    'tiepicker.css .sode-tiepick__cable',
  ]);
  // The Via marks are the tie line's Sode chip (ADR 0015): its role bar is the tie line color.
  assert.match(src.get('viaview.js'), /'sode-chip sode-chip--tie sode-via'/);
  // No kit chip, badge or button carries the kit's role bar class: a chip's role bar is the Sode chip's own.
  const chipBars = files.filter(
    (f) => f.endsWith('.js') && /bl-(chip|badge|btn)\b[^'`\n]*bl-rolebar--|bl-rolebar--[^'`\n]*bl-(chip|badge|btn)\b/.test(src.get(f)),
  );
  assert.deepEqual(chipBars, []);
  assert.doesNotMatch(src.get('tiepicker.js'), /bl-xpt--tieline/);
  // No script sets the color in code, and the tie line hue has no other name.
  const code = files.filter((f) => f.endsWith('.js') && /--bl-tieline/.test(src.get(f).replace(/\/\/.*$/gm, '')));
  assert.deepEqual(code, []);
  assert.deepEqual(using(/--bl-tieline-hover|#d4e8be|#586647/), []);
});

test('a Down router icon is red, and each router mark has its text', () => {
  // The kit's error icon color; a healthy state has none (core.js setDot).
  assert.match(src.get('core.js'), /const STATE_COLOR = \{ warn: 'bl-icon--warn', caution: 'bl-icon--warn', error: 'bl-icon--error' \};/);
  // Each router mark is a .bl-status with the icon and a word (connview.js and index.html).
  assert.match(src.get('connview.js'), /el\('span', 'bl-status', dot, text\)/);
  assert.match(src.get('index.html'), /id="conn-routers"><span class="bl-status"><span class="sode__state"><\/span><span>Router<\/span>/);
});

// buttonWords finds each button whose text is one of words, with its classes. A call or tag can span lines, and a
// button made in one statement and named in a later one (el('button', ...) then x.textContent = ...) counts too.
const buttonWords = (s, words) => {
  const w = words.join('|');
  const out = [];
  // btn('cls', 'Close'), act('cls', 'Done', ...), el('button', 'cls', 'Save').
  for (const m of s.matchAll(new RegExp(String.raw`\b(\w+)\(\s*('button'\s*,\s*)?(['"\x60])([^'"\x60]*)\3\s*,\s*(['"\x60])(${w})\5`, 'g'))) {
    if (m[2] || /btn|act/i.test(m[1])) out.push({ cls: m[4], word: m[6] });
  }
  // <button class="..." ...>Close</button>, also over lines and in template strings.
  for (const m of s.matchAll(new RegExp(String.raw`<button\b([^>]*)>\s*(${w})\s*<`, 'g'))) {
    out.push({ cls: (m[1].match(/class="([^"]*)"/) || [null, ''])[1], word: m[2] });
  }
  // const x = el('button', 'cls') or createElement('button'), with x.className or classList.add, then x.textContent.
  const cls = new Map();
  const add = (v, c) => cls.set(v, `${cls.get(v) || ''} ${c}`);
  for (const m of s.matchAll(/\b(\w+)\s*=\s*el\(\s*'button'\s*,\s*'([^']*)'/g)) add(m[1], m[2]);
  for (const m of s.matchAll(/\b(\w+)\s*=\s*document\.createElement\(\s*'button'\s*\)/g)) add(m[1], '');
  for (const m of s.matchAll(/\b(\w+)\.className\s*=\s*['"\x60]([^'"\x60]*)/g)) if (cls.has(m[1])) add(m[1], m[2]);
  for (const m of s.matchAll(/\b(\w+)\.classList\.add\(([^)]*)\)/g)) if (cls.has(m[1])) add(m[1], m[2]);
  for (const m of s.matchAll(new RegExp(String.raw`\b(\w+)\.textContent\s*=\s*(['"\x60])(${w})\2`, 'g'))) {
    if (cls.has(m[1])) out.push({ cls: cls.get(m[1]), word: m[3] });
  }
  return out;
};

test('buttonWords finds a button over several lines and one named in a later statement', () => {
  const s = `x = btn(\n  'bl-btn--ok',\n  'Done',\n  () => close(),\n);
  const cancel = el('button', 'bl-btn bl-btn--commit');\n  cancel.type = 'button';\n  cancel.textContent = 'Cancel';
  h = \x60<button type="button"\n  class="bl-btn bl-btn--ghost">\n  Close\n</button>\x60;`;
  assert.deepEqual(buttonWords(s, ['Save', 'Close', 'Cancel', 'Done']), [
    { cls: 'bl-btn--ok', word: 'Done' },
    { cls: 'bl-btn bl-btn--ghost', word: 'Close' },
    { cls: ' bl-btn bl-btn--commit', word: 'Cancel' },
  ]);
});

test('dialog buttons are kit variants: Save applies changes, Close and Cancel are plain, Done finishes', () => {
  let n = 0;
  for (const [f, s] of src) {
    if (f.endsWith('.css')) continue;
    for (const { cls, word } of buttonWords(s, ['Save', 'Close', 'Cancel', 'Done'])) {
      n++;
      // An icon-only ghost button (bl-btn--icon) names itself only in aria-label.
      if (cls.includes('bl-btn--icon')) continue;
      const bad =
        {
          Save: /bl-btn--(ok|danger|ghost)/,
          Done: /bl-btn--(commit|danger|ghost)/,
        }[word] || /bl-btn--(ok|commit|danger|ghost)/;
      assert.doesNotMatch(cls, bad, `${f}: ${word} is "${cls.trim()}"`);
    }
  }
  // It finds the buttons, so it never passes on nothing.
  assert.ok(n > 20, `${n} buttons found`);
  // The Tie line picker's Cancel has the height of its Take.
  assert.match(src.get('tiepicker.css'), /\.sode-tiepick__cancel[^{]*\{[^}]*height: var\(--sode-h-action\)/);
});

test('Make key is one finish button in all three places', () => {
  for (const f of ['mykeys.js', 'myclients.js', 'usersclients.js'])
    assert.match(src.get(f), /btn\('bl-btn--ok', 'Make key'/, `${f} draws Make key another way`);
});
