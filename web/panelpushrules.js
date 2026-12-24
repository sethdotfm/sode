// What the Push modal on the panels page offers and sends. Pure. The server decides who can push to
// what (a panel's canEdit), and refuses the whole Push if any target is not allowed.

import { artLeftOut } from './panelrules.js';
import { sizeText } from './gridmodel.js';
import { plural } from './gridclip.js';

const same = (a, b) => String(a).toLowerCase() === String(b).toLowerCase();

// A group is the panels whose names differ only by a trailing number: EVS 1 to EVS 4 are "EVS".
export const groupKey = (name) =>
  String(name)
    .replace(/[\s_-]*\d+\s*$/, '')
    .trim() || String(name).trim();

// Panels the caller can push to: changeable, and not the panel that is pushed.
export const pushCandidates = (panels, srcId) => panels.filter((p) => p.canEdit && p.id !== srcId);

// Groups of two or more, by name, each with its panels in number order; every panel that stands
// alone goes in `single`.
export function pushGroups(candidates) {
  const by = new Map();
  for (const p of candidates) {
    const k = groupKey(p.name);
    by.set(k.toLowerCase(), [...(by.get(k.toLowerCase()) || []), { ...p, key: k }]);
  }
  const groups = [];
  const single = [];
  for (const list of by.values()) {
    const sorted = list.sort((a, b) => a.name.localeCompare(b.name, undefined, { numeric: true }));
    if (sorted.length > 1) groups.push({ key: sorted[0].key, ids: sorted.map((p) => p.id), panels: sorted });
    else single.push(sorted[0]);
  }
  groups.sort((a, b) => a.key.localeCompare(b.key));
  single.sort((a, b) => a.name.localeCompare(b.name, undefined, { numeric: true }));
  return { groups, single };
}

// The ids to push to: every panel of a ticked group plus the panels ticked one by one. Each id comes
// one time, in list order. The list never holds the source or a panel the caller cannot change.
export function pushTargets(panels, srcId, { groups = [], ids = [] } = {}) {
  const cand = pushCandidates(panels, srcId);
  const keys = new Set(groups.map((g) => String(g).toLowerCase()));
  const one = new Set(ids);
  return cand.filter((p) => one.has(p.id) || keys.has(groupKey(p.name).toLowerCase())).map((p) => p.id);
}

// all, some or none of a group's panels are ticked, for the group's own box.
export function groupState(selected, group) {
  const n = group.ids.filter((id) => selected.has(id)).length;
  return n === 0 ? 'none' : n === group.ids.length ? 'all' : 'some';
}

export function setGroup(selected, group, on) {
  const next = new Set(selected);
  for (const id of group.ids) on ? next.add(id) : next.delete(id);
  return next;
}

export const pushBody = (ids) => ({ targets: [...ids] });

// Which of a set's panels a Push goes to. It is the ticked ones that the set holds, or all of them
// when none of its panels is ticked.
export function setTargets(set, selected) {
  const held = set.entries.map((e) => e.panel);
  const ticked = held.filter((id) => selected.has(id));
  return ticked.length ? ticked : held;
}

export const setBody = (set, selected) => ({ targets: setTargets(set, selected) });

const nameOf = (panels, id) => panels.find((p) => p.id === id)?.name || id;
const list = (names) => (names.length < 3 ? names.join(' and ') : `${names.slice(0, -1).join(', ')} and ${names.at(-1)}`);

export function pushSummary(result, panels) {
  const done = (result.pushed || []).map((p) => nameOf(panels, p.panel));
  const skipped = (result.skipped || []).map((s) => nameOf(panels, s.panel));
  let text = done.length ? `Pushed to ${list(done)}. Checkpoints kept.` : 'Nothing pushed.';
  if (skipped.length) text += ` Skipped ${list(skipped)} (deleted).`;
  for (const p of result.pushed || []) if (p.artSkipped?.length) text += ` ${artLeftOut(p.artSkipped, nameOf(panels, p.panel))}`;
  return text;
}

// A Push that failed, the failure first, since a long answer scrolls. body is the error answer: pushed has the panels changed before the one that failed.
export function pushStopped(message, body, panels) {
  if (!body?.failed) return message;
  const done = body.pushed?.length ? ` ${pushSummary({ pushed: body.pushed }, panels)}` : '';
  return `Stopped at ${nameOf(panels, body.failed)}: ${message.replace(/\.$/, '')}.${done}`;
}

export function checkpointLabel(cp) {
  const when = String(cp.at || '')
    .replace('T', ' ')
    .slice(0, 16);
  return `${when}, ${cp.by}, ${sizeText(cp.rows, cp.cols)}, ${plural(cp.cells, 'cell')}`;
}

export const scopeLabel = (scope) => (scope === 'everyone' ? 'Everyone' : 'Me');

export const setLabel = (set) => `${set.name} (${scopeLabel(set.scope)}, ${plural(set.entries.length, 'panel')})`;

export const canSaveSet = (name, selected) => String(name).trim() !== '' && selected.size > 0;

export const ownerNote = (p, me) => (same(p.owner, me) ? '' : ` (${p.owner})`);

// The Push list in sections by owner: yours first, then each other owner by name. A section's label is '' when every
// panel is yours, since a heading would then say nothing.
export function ownerSections(candidates, me) {
  const by = new Map();
  for (const p of candidates) {
    const k = same(p.owner, me) ? '' : String(p.owner);
    by.set(k.toLowerCase(), [...(by.get(k.toLowerCase()) || []), p]);
  }
  const keys = [...by.keys()].sort((a, b) => (a === '' ? -1 : b === '' ? 1 : a.localeCompare(b)));
  const mixed = keys.length > 1 || (keys.length === 1 && keys[0] !== '');
  return keys.map((k) => {
    const panels = by.get(k);
    return { label: mixed ? `Owner: ${k === '' ? 'You' : panels[0].owner}` : '', panels };
  });
}
