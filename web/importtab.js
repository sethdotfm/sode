// The server plans every step (POST api/import, docs/agents/profiles.md); the page sends ticks and choices.

import { el, S, sentence, showSlot } from './core.js';
import { call } from './exportcalls.js';
import { recheckPin } from './recheck.js';
import { check as checkBox, segmented, btn, emptyBox } from './formbits.js';
import { missingList, tick, caret, catHead, adminRow, planRow, keepFocus } from './transfertree.js';
import { CATEGORIES, OWN_CATEGORIES, ADMIN_ONLY, sizeText } from './exportrules.js';
import * as R from './importrules.js';
import { stillBroken } from './remaprules.js';
import { remapState, remapReq, remapView, remapReview, rowOf } from './importremap.js';
import { applyBrowser } from './browserapply.js';
import { fmtTime } from './device.js';
import { pinShow, hidePin } from './pinshow.js';
import { tone } from './tones.js';

const MODES = [
  ['add', 'Add import'],
  ['replace', 'Replace import'],
];

// opts: setNote(text, error), setTitle(title or '', tabs: they show), backup() downloads Back up everything. own: My user's own items
// (api/own/import), with the file's other categories shown as Administrators only.
export function importTab({ setNote, setTitle, backup, own = false }) {
  const route = own ? 'api/own/import' : 'api/import';
  const cats = own ? OWN_CATEGORIES : CATEGORIES;
  const ids = own ? 'own-xi' : 'xi'; // both dialogs are in the page
  const panel = el('div', 'sode__xi-import');
  const fileInput = el('input');
  fileInput.type = 'file';
  fileInput.accept = '.zip,application/zip';
  fileInput.id = `${ids}-file`;
  fileInput.hidden = true;
  const chooseBtn = btn('', 'Choose a file…', () => fileInput.click());
  chooseBtn.id = `${ids}-choose`;
  const brokenBadge = el('span', tone('error', 'badge'));
  const reviewBtn = btn('', 'Review…', () => review());
  reviewBtn.id = `${ids}-review`;
  const backBtn = btn('', 'Back', () => back());
  backBtn.id = `${ids}-back`;
  const importBtn = btn('', 'Import', () => apply());
  importBtn.id = `${ids}-import`;
  const anotherBtn = btn('', 'Import another', () => reset());
  const acts = el('span', 'sode__xi-acts', brokenBadge, chooseBtn, reviewBtn, backBtn, importBtn, anotherBtn);

  let file = null;
  let check = null;
  let pick = null;
  let remap = null; // importremap.js state
  let planned = null; // the review's plan
  let step = 'file'; // file, list, review, done
  let seq = 0;
  let done = null; // what the apply did not write: { lines, unfinished, lost }
  let shownTitle = '';
  let fromBackup = false; // opened by Restore of Scheduled backup
  const expanded = new Set();

  const showActs = () => {
    chooseBtn.hidden = step !== 'file';
    reviewBtn.hidden = step !== 'list';
    backBtn.hidden = importBtn.hidden = step !== 'review';
    anotherBtn.hidden = step !== 'done' || fromBackup;
    const broken = step === 'list' ? R.brokenItems(check.plan).filter((it) => pick.items[it.cat]?.has(it.key) && brk(it).length).length : 0;
    brokenBadge.hidden = !broken;
    brokenBadge.textContent = `${broken} Broken`;
    reviewBtn.disabled = step === 'list' && !R.importReq(pick).categories.length;
    importBtn.disabled = step === 'review' && !!planned?.refused;
    importBtn.textContent = own ? 'Import' : pick?.mode !== 'replace' ? 'Import (add)' : fromBackup ? 'Replace and restore' : 'Replace and import';
    importBtn.classList.toggle('bl-btn--danger', restores());
  };

  // A restore that turns to Add import is an import again.
  const restores = () => fromBackup && pick?.mode === 'replace';

  // In the list the plan is the check's. Later remap choices remove references from it.
  const brk = (it) => stillBroken(it.broken, remap.rowsBy, remap.targets, remap.choices);
  const fullReq = () => ({ ...R.importReq(pick), ...remapReq(remap) });

  function form(req) {
    const fd = new FormData();
    fd.append('plan', JSON.stringify(req)); // the server reads the plan first
    fd.append('file', file);
    return fd;
  }

  // again: a router target changed, so the check plans again with the ticks and choices kept.
  async function load(f, again = false, mode = '') {
    file = f;
    const my = ++seq;
    setNote('Reading…');
    try {
      const routers = again ? { routers: { ...remap.targets } } : {};
      const res = await call(route, { method: 'POST', body: form({ mode: 'add', categories: R.PLANNED, ...routers }) });
      const got = await res.json();
      if (my !== seq) return;
      check = got;
      remap = remapState(check, again ? remap : null);
      if (!again) {
        pick = R.newPick(check);
        if (mode) pick.mode = mode;
        expanded.clear();
        for (const cat of R.PLANNED) if (check.plan.categories[cat]?.items.length) expanded.add(cat);
      }
      step = 'list';
      setNote('');
      render();
    } catch (e) {
      if (my === seq) setNote(e.message, true);
    }
  }
  fileInput.addEventListener('change', () => {
    if (fileInput.files[0]) load(fileInput.files[0]);
    fileInput.value = '';
  });

  const missing = (it, list = it.broken) => missingList(list);

  function itemRow(cat, c, it, i) {
    const ticked = pick.items[cat].has(it.key);
    const broken = brk(it);
    return planRow({
      cat,
      it,
      ticked,
      disabled: !!c.refused || !!it.refused || !!it.kept,
      onTick: (on) => {
        if (on) pick.items[cat].add(it.key);
        else pick.items[cat].delete(it.key);
        render();
      },
      broken: broken.length > 0,
      hint: it.refused || it.kept ? it.refused || it.kept : it.same ? 'No change' : it.note || '',
      size: it.size || 0,
      choice: ticked &&
        R.hasChoice(c, it, pick) && {
          id: `${ids}-choice-${cat}-${i}`,
          options: R.choicesFor(cat, it),
          value: pick.choices[cat][it.key],
          onPick: (v) => {
            pick.choices[cat][it.key] = v;
            render();
          },
        },
      missing: broken.length ? missing(it, broken) : '',
    });
  }

  function catRows(cat, text) {
    const c = check.plan.categories[cat];
    const items = c?.items || [];
    const state = R.catState(check, pick, cat);
    const count = items.length > 1 ? ` ${pick.items[cat].size}/${items.length}` : '';
    // Replace import can empty a category the file holds with no items.
    const why = c?.refused || (!items.length && pick.mode === 'replace' ? 'Empties it here' : '');
    const box = tick(`cat:${cat}`, text + count, {
      checked: state !== 'none',
      mixed: state === 'some',
      disabled: !!c?.refused || (!items.length && pick.mode !== 'replace'),
      onChange: (on) => {
        R.setCat(check, pick, cat, on);
        render();
      },
    });
    const head = catHead(
      cat,
      items.length > 0 && caret(expanded, cat, text, render),
      box,
      why,
      R.catSize(check, pick, cat),
      c?.refused ? 'sode__error-text' : '',
    );
    if (!expanded.has(cat) || !items.length) return [head];
    return [head, el('div', 'sode__xi-items', ...items.map((it, i) => itemRow(cat, c, it, i)))];
  }

  function routerNames() {
    // An own import plans no Routers category and no remap, so the check names the live routers.
    if (own) {
      const lines = (check.routers || []).map((r) => {
        const name = r.Title || r.Prefix;
        const here = (check.liveRouters || [check.router]).includes(r.UID);
        return el('li', null, here ? `${name}: a router here` : `${name}: another router. Items that use it arrive Broken.`);
      });
      return lines.length ? [el('h3', 'bl-label sode__label sode__xi-h', 'Router names'), el('ul', 'sode__xi-list', ...lines)] : [];
    }
    return remapView(remap, { fmt: fmtTime, onChange: () => render(), onRouter: () => load(file, true) });
  }

  function fileHint() {
    const where = `Sode ${check.sode}, ${check.sameInstall ? 'this install' : 'another install'}`;
    if (!own) return where;
    return check.from ? `${where}, from ${check.from}` : `${where}. No profile for you.`;
  }

  // Add import or Replace import. Replace import is for Administrators, and the dialog is only theirs.
  function modeRow() {
    if (own) return el('div', 'sode__xi-mode', el('strong', null, 'Add import'));
    const replace = pick.mode === 'replace';
    const seg = segmented('xi-mode', 'Import mode', MODES, (v) => {
      pick.mode = v;
      render();
    });
    seg.set(pick.mode);
    for (const r of seg.node.querySelectorAll('input')) r.dataset.key = `mode:${r.value}`;
    const row = el('div', 'sode__xi-mode', seg.node);
    if (replace) {
      const keep = checkBox('Keep current Administrators', {
        id: 'xi-keep-admins',
        checked: pick.keepAdmins,
        onChange: (on) => {
          pick.keepAdmins = on;
        },
      });
      keep.input.dataset.key = 'keepAdmins';
      row.append(el('div', 'sode__xi-sub', keep.label));
    }
    return row;
  }

  function listView() {
    const rows = [];
    if (own) {
      for (const [cat, text] of OWN_CATEGORIES) if (check.plan.categories[cat]) rows.push(...catRows(cat, text));
      for (const [cat, text] of ADMIN_ONLY) if (check.admin?.includes(cat)) rows.push(adminRow(cat, text));
    } else for (const [cat, text] of CATEGORIES) if (check.categories.includes(cat)) rows.push(...catRows(cat, text));
    return [
      el(
        'div',
        'sode__xi-file',
        el('strong', null, file.name),
        el('span', 'bl-text-muted bl-num sode__xi-size', sizeText(file.size)),
        fromBackup ? '' : btn('bl-btn--ghost bl-btn--sm', 'Change', () => fileInput.click()),
        el('span', 'bl-hint sode__hint sode__xi-sub', fileHint()),
      ),
      modeRow(),
      el('div', 'sode__xi-cats', ...rows),
      ...routerNames(),
    ];
  }

  async function review() {
    const my = ++seq;
    setNote('Checking…');
    reviewBtn.disabled = true;
    try {
      const res = await call(route, { method: 'POST', body: form(fullReq()) });
      const got = await res.json();
      if (my !== seq) return;
      planned = got.plan;
      step = 'review';
      setNote('');
      render();
    } catch (e) {
      if (my === seq) setNote(e.message, true);
    } finally {
      showActs();
    }
  }

  const pinInput = el('input', 'bl-input');
  pinInput.type = 'password';
  pinInput.inputMode = 'numeric';
  pinInput.id = `${ids}-pin`;
  pinInput.autocomplete = 'current-password';
  const pinBox = pinShow(pinInput);
  pinBox.classList.add('sode__xi-pin');
  pinInput.addEventListener('keydown', (e) => {
    if (e.key !== 'Enter') return;
    e.preventDefault();
    apply();
  });
  pinInput.addEventListener('input', () => showSlot(pinErr, false));
  const pinErr = el('div', tone('error', 'note'));
  pinErr.id = `${ids}-pin-err`;
  pinErr.setAttribute('role', 'alert');

  const sayPin = (text) => {
    pinErr.textContent = sentence(text);
    showSlot(pinErr, true);
  };

  const needsPin = () => planned?.critical && S.users.length > 0;
  const label = (cat) => cats.find(([c]) => c === cat)?.[1] || cat;

  function reviewView() {
    const counts = R.reviewCounts(planned);
    const broken = R.brokenItems(planned);
    const replace = pick.mode === 'replace';
    const ends = (planned.categories.users?.items || []).filter((it) => it.note?.startsWith('Ends ')).map((it) => it.note);
    const out = [
      el('p', null, el('strong', null, replace ? 'Replace import' : 'Add import'), check.sameInstall ? ' from this install' : ' from another install'),
      el(
        'table',
        'bl-table bl-table--compact sode__xi-counts',
        el('tbody', null, ...counts.map((c) => el('tr', null, el('th', null, label(c.cat)), el('td', null, c.text)))),
      ),
    ];
    out.push(...remapReview(remap, goTo));
    if (broken.length)
      out.push(el('h3', 'bl-label sode__label sode__xi-h', `Broken (${broken.length})`), el('ul', 'sode__xi-list sode__xi-broken', ...broken.map(brokenLine)));
    if (ends.length) out.push(el('ul', 'sode__xi-list', ...ends.map((t) => el('li', null, `${t}.`))));
    if (check.unknown?.length) out.push(el('p', 'bl-hint sode__hint', `Dropped, unknown to this Sode: ${check.unknown.join(', ')}.`));
    if (planned.refused) out.push(el('div', tone('error', 'alert'), `Sode refuses this import: ${planned.refused}.`));
    else if (planned.critical) {
      const row = el('div', 'sode__xi-crit', btn('bl-btn--sm', 'Back up everything first', backup));
      if (needsPin()) row.append(Object.assign(el('label', 'bl-label sode__label', 'PIN'), { htmlFor: pinInput.id }), pinBox);
      const warn = replace ? 'Critical: removes what the file does not hold.' : 'Critical: Use new overwrites current items.';
      out.push(el('div', tone('warn', 'note'), warn), row, pinErr);
    }
    return out;
  }

  function brokenLine(it) {
    const li = el('li', null, `${it.as || it.name}: missing ${missing(it)}`);
    const at = it.broken.map((m) => rowOf(remap, m)).find(Boolean);
    if (at)
      li.append(
        ' ',
        btn('bl-btn--ghost bl-btn--sm', 'Show', () => goTo(...at)),
      );
    return li;
  }

  function goTo(uid, key) {
    if (remap.rowsBy[uid]?.some((x) => x.key === key && x.state === 'moved')) remap.open.add(uid);
    back();
    const sel = [...panel.querySelectorAll('[data-row], [data-term]')].find((x) => (x.dataset.row ?? x.dataset.term) === key)?.querySelector('select');
    sel?.scrollIntoView({ block: 'center' });
    sel?.focus();
  }

  function back() {
    step = 'list';
    planned = null;
    render();
  }

  async function apply() {
    if (step !== 'review' || importBtn.disabled) return;
    if (needsPin() && !pinInput.value) return pinInput.focus();
    showSlot(pinErr, false);
    importBtn.disabled = true;
    const my = ++seq;
    try {
      if (needsPin()) {
        const r = await recheckPin(pinInput.value);
        if (my !== seq) return;
        if (!r.ok) {
          sayPin(r.err);
          pinInput.value = '';
          pinInput.focus();
          return;
        }
      }
      setNote(restores() ? 'Restoring…' : 'Importing…');
      const res = await call(`${route}/apply`, { method: 'POST', body: form(fullReq()) });
      const got = await res.json();
      if (my !== seq) return;
      planned = got.plan;
      step = 'done';
      setNote('');
      // The apply's own values: its server moved them as the remap choices say.
      const lost = planned.categories.browser?.items.length ? await applyBrowser(got.browser, pick.mode === 'replace') : [];
      done = { lines: R.failedLines(planned, got.failed), unfinished: got.unfinished || '', lost: R.lostText(lost) };
      render();
    } catch (e) {
      if (my !== seq) return;
      if (e.code === 'recheck') {
        setNote('');
        sayPin(e.message);
      } else setNote(e.message, true);
    } finally {
      importBtn.disabled = false;
    }
  }

  function doneView() {
    const counts = R.reviewCounts(planned);
    const { lines, unfinished, lost } = done;
    const n = lines.length;
    const text = [
      restores() ? 'Restored.' : 'Imported.',
      n && `${n} ${n === 1 ? 'item was' : 'items were'} not written.`,
      unfinished && sentence(unfinished),
      lost,
    ].filter(Boolean);
    return [
      el('div', tone(text.length > 1 ? 'warn' : 'done', 'alert'), text.join(' ')),
      n ? el('ul', 'sode__xi-list', ...lines.map((t) => el('li', null, t))) : '',
      el(
        'table',
        'bl-table bl-table--compact sode__xi-counts',
        el('tbody', null, ...counts.map((c) => el('tr', null, el('th', null, label(c.cat)), el('td', null, c.text)))),
      ),
    ];
  }

  function render() {
    keepFocus(panel, () => {
      if (step === 'file')
        panel.replaceChildren(emptyBox('sode__empty', 'No file yet', 'Choose a Sode export file. You see what it holds before anything changes.'), fileInput);
      else if (step === 'list') panel.replaceChildren(...listView(), fileInput);
      else if (step === 'review') panel.replaceChildren(...reviewView());
      else panel.replaceChildren(...doneView());
      const title = fromBackup ? 'Restore from a backup' : step === 'review' ? 'Import from file?' : '';
      if (title !== shownTitle) setTitle(title, !title);
      shownTitle = title;
      showActs();
    });
    if (step === 'review') (needsPin() ? pinInput : importBtn).focus();
  }

  function reset() {
    seq++;
    file = check = pick = planned = remap = null;
    done = null;
    step = 'file';
    fromBackup = false;
    pinInput.value = '';
    hidePin(pinInput);
    showSlot(pinErr, false);
    render();
  }

  // A restore is a Replace import with its own words.
  function restore(f) {
    fromBackup = true;
    render();
    return load(f, false, 'replace');
  }

  reset();
  return { panel, acts, reset, restore };
}
