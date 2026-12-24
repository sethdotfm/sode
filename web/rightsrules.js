// Rights rules, pure (only pure imports) so Node tests them. Rights on the wire: {sources, allSourcesOn, dsts, allDstsOn,
// levels, presets, protect, tieLines, visibility}.
// A missing list means all and [] means none. Sources and dsts are router references {router, n, name}.
// n is the router's own number, with no numberOffset, as in plan items' .n. The editor sends {n, router}, never a bare
// number, and the server fills the name. It names the router also with one router: with two or more, the server
// refuses an item with no router.
// allSourcesOn and allDstsOn are the UIDs of the routers where every item is allowed beside the list. A router that is
// not in them and has no entry in the list has no item allowed.
// Levels are UI levels 1..N by router UID (routerlevels.js). Presets are preset ids. Keep in step with config.Rights.
import { levelsOn, putLevels } from './routerlevels.js';
import { placeOf } from './routerids.js';

// refN: a list entry's router number. Tests and plans pass plain numbers.
export const refN = (x) => (x && typeof x === 'object' ? x.n : x);

// router is the UID of v's router: a right for source 5 on one router does not allow source 5 on another. Without
// it, or for an entry with no router, only the number counts (presets, and the Grid panel lists). Levels are the list
// of router; a router the levels do not name is not limited.
const sameRouter = (x, router) => !router || !x || typeof x !== 'object' || !x.router || x.router === router;

const ALL_ON = { sources: 'allSourcesOn', dsts: 'allDstsOn' };
const allOn = (rights, kind) => rights?.[ALL_ON[kind]] || [];
// limited: the sources or destinations have a limit on some router.
const limited = (rights, kind) => Array.isArray(rights?.[kind]) || allOn(rights, kind).length > 0;

// rightsIn (routerids.js) gives places in allSourcesOn, not UIDs. v is then an item number, which has its place.
const onAll = (rights, kind, v, router) => allOn(rights, kind).some((r) => (typeof r === 'number' ? placeOf(v) === r : !router || r === router));

export const allowed = (rights, kind, v, router) => {
  const list = kind === 'levels' ? levelsOn(rights?.levels, router) : rights?.[kind];
  if (Array.isArray(list) && list.some((x) => refN(x) === v && sameRouter(x, router))) return true;
  return kind in ALL_ON ? !limited(rights, kind) || onAll(rights, kind, v, router) : !Array.isArray(list);
};

// The reason the server would refuse the plan whole, or ''. Same order and words as outsideRights in
// internal/app/rights.go. Undo restores what the router had, so it skips the Before source. routerOf gives the UID of a
// route end's router.
export function planOutside(rights, plan, off, levelName = String, routerOf = () => undefined) {
  if (!rights) return '';
  if ((plan.preset || plan.presetId) && !allowed(rights, 'presets', plan.presetId)) return `preset "${plan.preset}" is outside your rights`;
  for (const it of plan.items) {
    if (!it.groups.length) continue;
    if (!allowed(rights, 'dsts', it.dst.n, routerOf(it.dst))) return `destination ${it.dst.n + off} is outside your rights`;
    for (const g of it.groups) {
      for (const u of g.levels) if (!allowed(rights, 'levels', u, routerOf(it.dst))) return `level ${levelName(u)} is outside your rights`;
      if (!it.undo && !allowed(rights, 'sources', g.src.n, routerOf(g.src))) return `source ${g.src.n + off} is outside your rights`;
    }
  }
  return '';
}

// The editor: a list is "All" or "Only these", typed as shown numbers.

export function listText(list, off) {
  const shown = [...new Set(list.map((x) => refN(x) + off))].sort((a, b) => a - b);
  const out = [];
  for (let i = 0; i < shown.length; ) {
    let j = i;
    while (shown[j + 1] === shown[j] + 1) j++;
    out.push(j > i ? `${shown[i]}-${shown[j]}` : String(shown[i]));
    i = j + 1;
  }
  return out.join(', ');
}

export function parseList(text, off) {
  const out = new Set();
  for (const tok of text.split(/[\s,]+/).filter(Boolean)) {
    const m = /^(\d+)(?:-(\d+))?$/.exec(tok);
    if (!m) return { error: `"${tok}" is not a number or a range like 3-7` };
    const [a, b] = [Number(m[1]), Number(m[2] ?? m[1])];
    if (b < a) return { error: `"${tok}": the first number is higher than the last` };
    if (a - off < 0) return { error: `"${tok}" is below the first number, ${off}` };
    if (b - a > 100000) return { error: `"${tok}" is too long a range` };
    for (let n = a; n <= b; n++) out.add(n - off);
  }
  return { list: [...out].sort((x, y) => x - y) };
}

export const parseNames = (text) => [
  ...new Set(
    text
      .split('\n')
      .map((s) => s.trim())
      .filter(Boolean),
  ),
];

// [key, name, shifted]: each router has these three. shifted: the numbers show with the router's numberOffset.
export const NUMBERED = [
  ['sources', 'Sources', true],
  ['dsts', 'Destinations', true],
  ['levels', 'Levels', false],
];

const NO_ROUTERS = [{ uid: '', name: '', off: 0, levels: 0 }];

// presets: [{id, name}] the editor can name. The draft shows names. An id it cannot name stays in keep
// and goes back on save: a deleted preset, or one it does not list.
// routers: [{uid, name, off, levels}], every router (rightsRouters). byRouter has each one's own {all, text} for the
// sources, destinations and levels, so an edit of one router never changes another. loaded is the Rights it came from:
// what they say about a router that is not in routers goes back on save.
export function draftOf(rights, routers = NO_ROUTERS, presets = []) {
  const r = rights || {};
  // protect: '' leaves the Protect right unset (a user's Role decides; off for an API client and Guest).
  // tieLines: the Use tie lines right. Unset is on, so only off goes on the wire.
  const d = {
    visibility: r.visibility === 'hidden' ? 'hidden' : 'readonly',
    protect: r.protect === true ? 'yes' : r.protect === false ? 'no' : '',
    tieLines: r.tieLines !== false,
    loaded: r,
  };
  const refs = (kind, router) => {
    if (!limited(r, kind) || allOn(r, kind).includes(router.uid)) return { all: true, text: '' };
    return {
      all: false,
      text: listText(
        (r[kind] || []).filter((x) => sameRouter(x, router.uid)),
        router.off,
      ),
    };
  };
  d.byRouter = routers.map((router) => {
    const lv = levelsOn(r.levels, router.uid);
    return { router, sources: refs('sources', router), dsts: refs('dsts', router), levels: { all: !lv, text: lv ? listText(lv, 0) : '' } };
  });
  const ids = Array.isArray(r.presets) ? r.presets : [];
  const nameOf = new Map(presets.map((p) => [p.id, p.name]));
  d.presets = {
    all: !Array.isArray(r.presets),
    text: ids
      .filter((id) => nameOf.has(id))
      .map((id) => nameOf.get(id))
      .join('\n'),
    keep: ids.filter((id) => !nameOf.has(id)),
  };
  return d;
}

// Typed names to ids, ignoring case, or {error} for a name no preset has.
function presetIds(text, keep, presets) {
  const out = [];
  for (const name of parseNames(text)) {
    const p = presets.find((x) => x.name.toLowerCase() === name.toLowerCase());
    if (!p) return { error: `Presets: no preset is named "${name}"` };
    if (!out.includes(p.id)) out.push(p.id);
  }
  return { ids: [...out, ...(keep || []).filter((id) => !out.includes(id))] };
}

// The sources or destinations of the draft for the wire, or null for no limit. lists: the numbers typed for each router.
// All on every router is no limit, so it holds for a router added later too. The exception is Rights that loaded as
// All on each router by name. They stay so, since a save of another field must not make them wider.
function refsOf(d, kind, lists) {
  const known = new Set(d.byRouter.map((b) => b.router.uid));
  const loaded = (Array.isArray(d.loaded[kind]) ? d.loaded[kind] : []).filter((x) => x?.router);
  const kept = loaded.filter((x) => !known.has(x.router));
  const on = allOn(d.loaded, kind);
  const keptOn = on.filter((uid) => !known.has(uid));
  const every = d.byRouter.every((b) => b[kind].all);
  const wasByName = limited(d.loaded, kind) && [...known].every((uid) => on.includes(uid));
  if (every && !kept.length && !keptOn.length && !wasByName) return null;
  return {
    list: [...d.byRouter.flatMap(({ router }, i) => (lists[i] || []).map((n) => (router.uid ? { n, router: router.uid } : { n }))), ...kept],
    on: [...d.byRouter.filter((b) => b[kind].all).map((b) => b.router.uid), ...keptOn],
  };
}

// What a router added later gets from the draft. The All of each router can be no limit (rightsOf saves none), or a limit
// that names each router. Only this line tells the two apart.
export const LATER_TEXTS = [
  [true, true, 'A router added later gets all sources and all destinations.'],
  [true, false, 'A router added later gets all sources and no destinations.'],
  [false, true, 'A router added later gets no sources and all destinations.'],
  [false, false, 'A router added later gets no sources and no destinations.'],
];
export const laterText = (d) => {
  const open = (kind) => refsOf(d, kind, []) === null;
  return LATER_TEXTS.find(([s, t]) => s === open('sources') && t === open('dsts'))[2];
};

// {rights} for the wire, or {error} naming the first bad list, with its router when there are two or more.
export function rightsOf(d, presets = []) {
  const rights = {};
  let levels = d.loaded.levels ?? null;
  const typed = { sources: [], dsts: [] };
  for (const b of d.byRouter) {
    const { uid, name: routerName, off } = b.router;
    const at = d.byRouter.length > 1 ? `${routerName}, ` : '';
    for (const [kind, name, shifted] of NUMBERED) {
      const p = b[kind].all ? { list: null } : parseList(b[kind].text, shifted ? off : 0);
      if (p.error) return { error: `${at}${name}: ${p.error}` };
      if (kind !== 'levels') typed[kind].push(p.list);
      else {
        const max = b.router.levels || 99;
        if (p.list?.some((u) => u < 1 || u > max)) return { error: `${at}Levels: use 1-${max}` };
        levels = putLevels(levels, uid, p.list);
      }
    }
  }
  for (const kind of ['sources', 'dsts']) {
    const r = refsOf(d, kind, typed[kind]);
    if (r) rights[kind] = r.list;
    if (r?.on.length) rights[ALL_ON[kind]] = r.on;
  }
  if (levels) rights.levels = levels;
  if (!d.presets.all) {
    const p = presetIds(d.presets.text, d.presets.keep, presets);
    if (p.error) return p;
    rights.presets = p.ids;
  }
  if (d.visibility === 'hidden') rights.visibility = 'hidden';
  if (d.protect) rights.protect = d.protect === 'yes';
  if (!d.tieLines) rights.tieLines = false;
  return { rights };
}

// Rights tab rows are keyed by a number that never changes, so a rename keeps the selection.

export const entryKeys = (users, clients) => [...users.map((u) => `user:${u.rid}`), ...clients.map((c) => `client:${c.rid}`), 'guest'];

export const pickValid = (keys, pick) => (keys.includes(pick) ? pick : keys[0]);

export const rightsTab = (id) => ({ tab: 'rights', pick: `user:${id}` });

// An entry is {orig, draft, dirty}: what loaded, the editor's draft, and which fields the draft
// changed ('rights', 'noAutoLock'). extra holds noAutoLock (a user).
// orig.rights is undefined for a row that never loaded. Untouched fields go back as loaded, so a save
// never rewrites rights through the editor's text (and a number offset change cannot shift them).
// presets: the [{id, name}] this entry can name, kept for the save.
// routers: as in draftOf.
export const newEntry = (rights, routers, extra = {}, presets = []) => ({
  orig: { rights, ...extra },
  draft: { ...draftOf(rights, routers, presets), ...extra },
  dirty: new Set(),
  presets,
});

function entryRights(e) {
  if (!e) return {};
  if (!e.dirty.has('rights')) return e.orig.rights ? { rights: e.orig.rights } : {};
  return rightsOf(e.draft, e.presets);
}

// The rights part of a `users` save: {users: [{rights?, noAutoLock?}] in row order, apiClients,
// guestRights?} or {error}. A missing field tells the server to keep what it has.
// No auto-lock goes only after an edit. Keyless scopes save with the API settings (apirules.js).
export function accessReq({ entries, users, clients }) {
  const out = { users: [], apiClients: [] };
  for (const u of users) {
    const e = entries.get(`user:${u.rid}`);
    const r = entryRights(e);
    if (r.error) return { error: `${u.name}: ${r.error}` };
    out.users.push({ ...(r.rights ? { rights: r.rights } : {}), ...(e?.dirty.has('noAutoLock') ? { noAutoLock: e.draft.noAutoLock } : {}) });
  }
  for (const c of clients) {
    const r = entryRights(entries.get(`client:${c.rid}`));
    if (r.error) return { error: `${c.name}: ${r.error}` };
    out.apiClients.push({ name: c.name.trim(), scopes: c.scopes, rights: r.rights || {} });
  }
  if (entries.has('guest')) {
    const g = entries.get('guest');
    const r = entryRights(g);
    if (r.error) return { error: `Guest: ${r.error}` };
    out.guestRights = r.rights || {};
  }
  return out;
}
