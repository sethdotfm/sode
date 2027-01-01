// The Push modal on the panels page. The server decides who can push to what and keeps a checkpoint of every target first.
import { el, icon, whyTip } from './core.js';
import { btn, check, emptyBox, labeled, opt } from './formbits.js';
import { question } from './modal.js';
import { makeTabs } from './tabs.js';
import {
  pushCandidates,
  pushGroups,
  groupState,
  setGroup,
  pushBody,
  setBody,
  setTargets,
  pushSummary,
  pushStopped,
  checkpointLabel,
  setLabel,
  canSaveSet,
  ownerNote,
  ownerSections,
} from './panelpushrules.js';
import { focusBox } from './dialogkeys.js';
import { guardNext } from './pressguard.js';
import { setTone } from './tones.js';

const JSON_HEAD = { 'Content-Type': 'application/json' };
const post = (api, path, body) => api(path, { method: 'POST', headers: JSON_HEAD, body: JSON.stringify(body ?? {}) });

// ctx: {api, panels (every panel the page has), me, trusted, onDone(text)}.
export function openPush(panel, ctx) {
  const opener = document.activeElement;
  const cand = pushCandidates(ctx.panels, panel.id);
  const everyone = [panel, ...cand];
  const selected = new Set();
  let sets = null; // null while loading
  let setId = '';
  let armed = false;
  let restoreId = panel.id;
  let cps = null;
  let busy = false;

  // The room for the longest answer is there from the start, and more scrolls (panels.css). So no answer moves Close.
  const note = el('div', { class: 'bl-note sode__hint sode-ov__answer', role: 'status' });
  const say = (t, bad = false) => {
    note.textContent = t;
    note.scrollTop = 0;
    setTone(note, bad ? 'error' : 'info', 'text');
  };

  const targets = el('div', 'sode-ov__people');
  const pushBtn = btn('sode-ov__push', [icon('send'), ' Push']);
  const pushHint = el('p', 'bl-hint sode__hint sode-ov__why');
  pushHint.setAttribute('role', 'status');
  const pushTab = el(
    'div',
    'sode-ov__tabbody',
    el('p', 'bl-hint sode__hint', "Push copies this panel's layout to the panels you tick. Each panel keeps a checkpoint of what it had."),
    targets,
    el('div', 'sode-ov__do', pushBtn, pushHint),
  );

  function paintTargets() {
    targets.replaceChildren();
    if (!cand.length) return targets.append(el('p', 'bl-hint sode__hint', 'No other panels'));
    const row = (p) => {
      const c = check(p.name, {
        checked: selected.has(p.id),
        onChange: (v) => (v ? selected.add(p.id) : selected.delete(p.id), sync()),
      });
      c.input.dataset.panel = p.id;
      return c.label;
    };
    for (const sec of ownerSections(cand, ctx.me)) {
      if (sec.label) targets.append(el('h3', 'bl-label sode-ov__group', sec.label));
      paintSection(sec.panels, row);
    }
  }
  function paintSection(panels, row) {
    const { groups, single } = pushGroups(panels);
    for (const g of groups) {
      const state = groupState(selected, g);
      const head = check(`All ${g.key} panels (${g.ids.length})`, {
        checked: state === 'all',
        onChange: (v) => {
          const next = setGroup(selected, g, v);
          selected.clear();
          for (const id of next) selected.add(id);
          paintTargets();
          sync();
        },
      });
      head.input.indeterminate = state === 'some';
      head.input.dataset.group = g.key;
      targets.append(head.label, el('div', 'sode-ov__indent', ...g.panels.map(row)));
    }
    for (const p of single) targets.append(row(p));
  }

  const setSel = el('select', 'bl-select');
  setSel.setAttribute('aria-label', 'Checkpoint set');
  const setPush = btn('', [icon('send'), ' Push set']);
  const setDel = btn('bl-btn--ghost sode-ov__delete-set', [icon('trash-2'), ' Delete set']);
  const setHint = el('p', 'bl-hint sode__hint sode-ov__why');
  const nameIn = el('input', 'bl-input');
  nameIn.setAttribute('aria-label', 'Set name');
  nameIn.placeholder = 'Set name';
  nameIn.autocomplete = 'off';
  const scopeSel = el('select', { class: 'bl-select', id: 'panel-set-scope' });
  scopeSel.append(opt('me', 'Me'), ...(ctx.trusted ? [opt('everyone', 'Everyone')] : []));
  const incl = check(`Include ${panel.name}`, { checked: true });
  const saveSet = btn('', [icon('copy-plus'), ' Save as a set'], null, 'panel-set-save');
  const saveHint = el('p', 'bl-hint sode__hint sode-ov__why');
  const setsTab = el(
    'div',
    'sode-ov__tabbody',
    el(
      'p',
      'bl-hint sode__hint',
      'A checkpoint set keeps one saved layout per panel, so one Push gives each panel its own. Tick panels on the Push tab to pick some, or leave them unticked to push all of a set.',
    ),
    el('div', 'sode-ov__fields', el('span', 'bl-select-wrap', setSel), setHint),
    el('div', 'sode-ov__do', setPush, setDel),
    el('h3', 'bl-section__title', 'New set'),
    el('div', 'sode-ov__fields', nameIn, labeled('panel-set-scope', 'Save for', el('span', 'bl-select-wrap', scopeSel)), incl.label),
    el('div', 'sode-ov__do', saveSet, saveHint),
  );

  function paintSets() {
    setSel.replaceChildren(...(sets === null ? [opt('', 'Loading…')] : sets.length ? sets.map((s) => opt(s.id, setLabel(s))) : [opt('', 'No sets')]));
    if (sets?.some((s) => s.id === setId)) setSel.value = setId;
    else setId = setSel.value;
    const s = sets?.find((x) => x.id === setId);
    setHint.textContent = s
      ? `Pushes to ${setTargets(s, selected)
          .map((id) => everyone.find((p) => p.id === id)?.name || s.entries.find((e) => e.panel === id)?.name || id)
          .join(', ')}.`
      : '';
    sync();
  }

  const restoreSel = el('select', 'bl-select');
  restoreSel.setAttribute('aria-label', 'Panel to restore');
  restoreSel.append(...everyone.map((p) => opt(p.id, p.name + ownerNote(p, ctx.me))));
  const cpList = el('div', { class: 'sode-ov__people', 'data-still-list': '' });
  const restoreTab = el(
    'div',
    'sode-ov__tabbody',
    el(
      'p',
      'bl-hint sode__hint',
      'Each Push and restore keeps what it replaced, up to 10 per panel. A restore puts a layout back and keeps the one it replaces.',
    ),
    el('div', 'sode-ov__acts', el('span', 'bl-select-wrap', restoreSel)),
    cpList,
  );

  function paintCps() {
    cpList.replaceChildren();
    if (cps === null) return cpList.append(el('p', 'bl-hint sode__hint', 'Loading…'));
    if (!cps.length) return cpList.append(emptyBox('sode__empty', 'No checkpoints yet', 'Each Push and each restore makes one.'));
    for (const c of cps) {
      const b = btn('bl-btn--sm', [icon('rotate-ccw'), ' Restore']);
      b.dataset.cp = c.id;
      b.disabled = busy;
      cpList.append(el('div', 'sode-ov__cp', el('span', null, checkpointLabel(c), c.why ? el('span', 'bl-hint sode__hint', ` ${c.why}`) : ''), b));
    }
  }
  async function loadCps() {
    const id = restoreId;
    cps = null;
    paintCps();
    try {
      const r = await ctx.api(`api/v1/panels/${id}/checkpoints`);
      if (id === restoreId) cps = r.checkpoints;
    } catch (e) {
      if (id === restoreId) cps = [];
      say(`Checkpoints could not be loaded. ${e.message}`, true);
    }
    if (root.isConnected) paintCps();
  }

  function sync() {
    pushBtn.disabled = busy || !selected.size;
    pushBtn.lastChild.textContent = selected.size ? ` Push to ${selected.size} panel${selected.size === 1 ? '' : 's'}` : ' Push';
    const s = sets?.find((x) => x.id === setId);
    setPush.disabled = busy || !s;
    setDel.disabled = busy || !s || !s.canEdit;
    setDel.lastChild.textContent = armed ? ' Press again to delete' : ' Delete set';
    saveSet.disabled = busy || !canSaveSet(nameIn.value, new Set([...selected, ...(incl.input.checked ? [panel.id] : [])]));
    saveHint.textContent = selected.size ? '' : 'Tick panels on the Push tab first.';
    pushHint.textContent = cand.length && !selected.size ? 'Tick at least one panel.' : '';
    whyTip(pushBtn, !busy && !selected.size ? 'Tick at least one panel.' : '');
    whyTip(setPush, !busy && !s ? 'Pick a set first.' : '');
    whyTip(setDel, busy ? '' : !s ? 'Pick a set first.' : !s.canEdit ? 'You cannot delete this set.' : '');
    whyTip(saveSet, !busy && selected.size && !nameIn.value.trim() ? 'Type a name for the set first.' : '');
  }

  async function run(work) {
    busy = true;
    sync();
    say('');
    try {
      await work();
    } catch (e) {
      say(e.message, true);
    }
    busy = false;
    if (root.isConnected) {
      sync();
      paintCps();
    }
  }

  const items = [
    { id: 'push', text: 'Push', panel: pushTab },
    { id: 'sets', text: 'Checkpoint sets', panel: setsTab },
    { id: 'restore', text: 'Restore', panel: restoreTab },
  ];
  const tabs = makeTabs(items, (id) => {
    say('');
    if (id === 'sets') paintSets();
    if (id === 'restore' && cps === null) loadCps();
  });
  const q = question({
    back: opener,
    titleId: 'push-title',
    docs: 'panels',
    title: `Push ${panel.name}`,
    cls: 'bl-modal--md sode-ov__share',
    body: [tabs.node, ...items.map((i) => i.panel)],
    foot: [note, btn('bl-btn--outline sode-ov__close', 'Close', () => q.close(null))],
  });
  const { root } = q;
  // A push reloads the list behind the modal, which replaces the opener.
  q.answer.then(() => opener?.isConnected || document.querySelector('#panels-detail [data-act="push"]')?.focus());

  // A Push that stops part way changed the panels before it, so the page behind reads its list again in both cases.
  async function push(path, body, panels) {
    let text;
    let bad = false;
    try {
      text = pushSummary(await post(ctx.api, path, body), panels);
    } catch (e) {
      if (!e.body?.failed) throw e;
      text = pushStopped(e.message, e.body, panels);
      bad = true;
    }
    say(text, bad);
    cps = null;
    ctx.onDone(text);
  }
  pushBtn.addEventListener('click', () =>
    run(async () => {
      await push(`api/v1/panels/${panel.id}/push`, pushBody(selected), everyone);
    }),
  );
  setSel.addEventListener('change', () => {
    setId = setSel.value;
    armed = false;
    paintSets();
  });
  setPush.addEventListener('click', () =>
    run(async () => {
      const s = sets.find((x) => x.id === setId);
      await push(`api/v1/panel-sets/${setId}/push`, setBody(s, selected), [...everyone, ...s.entries.map((e) => ({ id: e.panel, name: e.name }))]);
    }),
  );
  setDel.addEventListener('click', (e) => {
    if (!armed) {
      guardNext(e);
      armed = true;
      return sync();
    }
    armed = false;
    run(async () => {
      await ctx.api(`api/v1/panel-sets/${setId}`, { method: 'DELETE' });
      sets = sets.filter((s) => s.id !== setId);
      setId = '';
      paintSets();
      say('Set deleted.');
    });
  });
  nameIn.addEventListener('input', sync);
  incl.input.addEventListener('change', sync);
  saveSet.addEventListener('click', () =>
    run(async () => {
      const ids = [...selected, ...(incl.input.checked ? [panel.id] : [])];
      const made = await post(ctx.api, 'api/v1/panel-sets', { name: nameIn.value, scope: scopeSel.value, panels: ids });
      sets = [...(sets || []), made];
      setId = made.id;
      nameIn.value = '';
      paintSets();
      say(`Saved set ${made.name}.`);
    }),
  );
  restoreSel.addEventListener('change', () => {
    restoreId = restoreSel.value;
    loadCps();
  });
  cpList.addEventListener('click', (e) => {
    const b = e.target.closest('[data-cp]');
    if (!b) return;
    guardNext(e); // the new list has another Restore at this place
    run(async () => {
      const name = everyone.find((p) => p.id === restoreId)?.name || restoreId;
      await post(ctx.api, `api/v1/panels/${restoreId}/checkpoints/${b.dataset.cp}/restore`);
      cps = null;
      const text = `Restored ${name}. Checkpoint kept.`;
      say(text);
      ctx.onDone(text);
      await loadCps();
    });
  });

  paintTargets();
  paintSets();
  paintCps();
  sync();
  focusBox(q.dialog);
  ctx
    .api('api/v1/panel-sets')
    .then((r) => (sets = r.sets))
    .catch((e) => {
      sets = [];
      say(`Checkpoint sets could not be loaded. ${e.message}`, true);
    })
    .finally(() => {
      if (root.isConnected) paintSets();
    });
}
