// Presets in the page: firing and filling the boxes from a preset, the layouts' hosts and the strip's keyboard mode. The
// strip above History is the Presets strip (presetstrip.js), the Presets dialog is presetdialog.js. Storage and pure parts
// are presetstore.js, the plan is plans.js.

import { routerData, routerOfItem, srcItem, dstItem, emit, on } from './core.js';
import { parseLevels } from './levelview.js';
import { showResult, presetPlan } from './plans.js';
import { findPreset, fillFrom, presetNamesRead } from './presetstore.js';

const hosts = [];
// host: { active(), confirm(plan), patch(), picks(), clear(), focus(), take(), clearAll(), takeState(), fill?(take) }.
// patch() gives { src: item, dsts: [item], levels: [ui] } (levels [] = default), or null while the boxes hold no patch.
// picks() gives the same with src null while Source has no pick. take() is the page's Take; it moves no focus and,
// while a preset adds patches (presetadd.js), returns { ok, text }. clearAll() is the page's Clear with no focus move.
// takeState() is { word, ok, disabled } for every Take button: ok is the add colour, disabled is "nothing to send".
// fill(take) is desktop only.
export const presetHost = (host) => {
  hosts.push(host);
};
const shown = () => hosts.find((h) => h.active());
export const presetShown = () => !!shown();
// The layout's host, for the Grid popup (gridpopup.js), or undefined while neither layout shows.
export const boxHost = () => shown();
// Also the layout that does not show, since its picks come back with it.
export const clearComposers = () => hosts.forEach((h) => h.clearAll());

export function fire(scope, name) {
  const s = findPreset(scope, name);
  const host = shown();
  if (!s || !host) return;
  if (!presetNamesRead(s)) return showResult('warn', 'Preset not sent', 'Router names not read yet.');
  const plan = presetPlan(s, parseLevels('') || []);
  emit('itemUsed', { kind: 'preset', scope: s.scope, id: s.id, name: s.name });
  if (!plan.items.length) {
    return showResult('error', `Preset ${s.name} not sent`, plan.warnings.length ? plan.warnings.join('; ') + '.' : 'It has no rows.');
  }
  host.confirm(plan);
}

// Shift-click (or Shift+Enter in the popup) fills the boxes and sends nothing. The boxes hold one
// source, so a preset with more rows fills the first row that the router still has.
export function fillBoxes(scope, name) {
  const s = findPreset(scope, name);
  const host = shown();
  if (!s || !host) return;
  if (!host.fill) return showResult('info', `Preset ${s.name}`, 'Fill needs the desktop layout.');
  if (!presetNamesRead(s)) return showResult('warn', 'Preset not filled', 'Router names not read yet.');
  const r = fillFrom(
    s,
    { src: (n, u) => routerData(u).srcBy.has(n), dst: (n, u) => routerData(u).dstBy.has(n), level: (l, u) => routerData(u).levelBy.has(l) },
    parseLevels('') || [],
  );
  if (!r.fill) return showResult('error', `Preset ${s.name} not filled`, 'Nothing in it exists on the router now.');
  const at = (u) => routerOfItem({ router: u });
  host.fill({
    src: srcItem(r.fill.src, '', at(r.fill.router)),
    dsts: r.fill.dsts.map((n) => dstItem(n, '', at(r.fill.dstRouter || r.fill.router))),
    levels: r.fill.levels,
  });
  const notes = [];
  if (r.many) notes.push(`Filled 1 of ${s.items.length} rows.`);
  if (r.partial) notes.push('Left out: destinations or levels that are not on the router.');
  if (notes.length) showResult('info', `Preset ${s.name}`, notes.join(' '));
}

// Keyboard mode `p` (desktop): first preset chip, ←/→ in DOM order (chips, More);
// Enter presses, Esc goes back to Source.
on('presetStrip', () => {
  const b =
    document.querySelector('[data-presets] .sode__set') ||
    document.querySelector('[data-presets] .sode__presets-all') ||
    document.querySelector('[data-presets] button');
  b?.focus();
});
document.addEventListener('keydown', (e) => {
  const box = e.target instanceof Element && e.target.closest('[data-presets]');
  if (!box || e.ctrlKey || e.metaKey || e.altKey) return;
  const bs = [...box.querySelectorAll('button')];
  const i = bs.indexOf(e.target);
  if (e.key === 'ArrowRight' || e.key === 'ArrowLeft') {
    e.preventDefault();
    bs[(i + (e.key === 'ArrowRight' ? 1 : bs.length - 1)) % bs.length].focus();
  } else if (e.key === 'Escape') {
    e.preventDefault();
    document.getElementById('src')?.focus();
  }
});
