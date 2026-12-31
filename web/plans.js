import { resultText } from './gridpanelstage.js';
import {
  el,
  S,
  search,
  on,
  onMsg,
  emit,
  wsSend,
  off,
  srcItem,
  dstItem,
  numText,
  labelNode,
  tallyText,
  routerData,
  isDefaultRouter,
  routerOfItem,
  sameEnd,
  routerKnown,
  itemsKnown,
  LINK_DOWN,
} from './core.js';
import { protectedText, refusedGroups } from './protectrules.js';
import { protectSummary, sendProtect, holdsAt, holdBadge } from './protects.js';
import { tieHeld } from './tieheld.js';
import { levelText, levelsPhrase, oneLevel, levelBar, parseLevels, levelLabel } from './levelview.js';
import { allowed, planOutside } from './rightsrules.js';
import { bySource, srcRow, routeRow } from './routes.js';
import { fmtClock, pref } from './device.js';
import { failureGroups } from './history.js';
import { isOpenFailure } from './resolved.js';
import { resolvePreset, missingDsts } from './presetstore.js';
import { showResult, setResult } from './banner.js';
import { writeJSON, writeStr } from './store.js';
import { onMyRights } from './editorrights.js';
import { nextAfter, nextAdd } from './boxlist.js';
import { strong, destPart, takeQuestion, planItemHead } from './confirmtext.js';
import { noteSent, noteOwn, ownTakes, entryKey } from './stepback.js';
import { confirmed } from './undone.js';
import { whoseText } from './whosechange.js';
import { profileName } from './profile.js';
import { tone } from './tones.js';
import { previewNodes, levelSwatches } from './preview.js';
import { nowRows } from './previewrules.js';
export { showResult, resultNode } from './banner.js';
export { nameStem } from './boxlist.js';

let takeSeq = 0;
const takes = new Map();

// Plan: { verb, items: [{ dst, groups: [{src, levels}], skipped, undo, retry }] }, one item per
// destination; undo/retry are the entries an item undoes or retries. Protection is not kept
// here: planBlocked returns it. A plan can carry title and warnings (shown as is).

const routeItem = (dst, groups, retry = null) => ({ dst, groups, skipped: [], untouched: [], undo: null, retry });

// Failed-take levels the router answered for were not changed by the take (old route, or
// someone else's): undo leaves them alone. Levels with no answer stay in (it is possible
// that they switched). Late levels did change with the take, whatever `now` says.
const untouchedLevels = (e) => new Set(e.ok ? [] : (e.now || []).map(([u]) => u).filter((u) => !e.late?.includes(u)));

function undoItem(e) {
  const groups = new Map();
  const skipped = [];
  const untouched = untouchedLevels(e);
  for (const [u, s] of e.prev) {
    if (!routerData(e.router).levelBy.has(u) || untouched.has(u)) continue;
    if (s < 0) {
      skipped.push(u);
      continue;
    }
    if (!groups.has(s)) groups.set(s, []);
    groups.get(s).push(u);
  }
  const known = new Set(e.prev.map(([u]) => u));
  for (const u of e.levels) if (!known.has(u) && !untouched.has(u)) skipped.push(u);
  return {
    dst: dstItem(e.dst, e.dstName, e.router),
    groups: [...groups].map(([s, levels]) => ({ src: srcItem(s, '', e.router), levels: levels.sort((a, b) => a - b) })),
    skipped: skipped.sort((a, b) => a - b),
    untouched: [...untouched].filter((u) => routerData(e.router).levelBy.has(u)).sort((a, b) => a - b),
    undo: e,
    retry: null,
  };
}

// A failed take is a retry (linked to its entry); any other is a redo, sent as a plain new
// take. Needs a real source, a router that the page still has and a level that still exists.
export const canRedo = (e) => !!e && e.src >= 0 && routerKnown(e.router) && e.levels.some((u) => routerData(e.router).levelBy.has(u));
// Redo of the destination entry of a tie take opens the Tie line picker (docs/tielines-design.md, Redo and Retry). The
// route goes from the typed source (origin) with the tie lines of the take. The picker chooses them while they are
// usable, and marks them "Used last time" (tiepickrules.js lastState).
const tieAgainItem = (e) =>
  routeItem(dstItem(e.dst, e.dstName, e.router), [
    {
      src: srcItem(e.origin.n, e.origin.name || '', e.origin.router),
      levels: [...e.levels].sort((a, b) => a - b),
      ties: (e.hops || []).map((h) => h.tie),
      last: true,
    },
  ]);
const againItem = (e) =>
  e.origin && !isOpenFailure(e)
    ? tieAgainItem(e)
    : routeItem(
        dstItem(e.dst, e.dstName, e.router),
        [{ src: srcItem(e.src, e.srcName, e.router), levels: e.levels.filter((u) => routerData(e.router).levelBy.has(u)).sort((a, b) => a - b) }],
        isOpenFailure(e) ? e : null,
      );

// The Grid popup's staged routes (routesOf, gridpanelstage.js) as one take: one item for each destination, one group
// for each source on it. Route ends are router numbers. A route with box set is the patch boxes' route (One Take,
// gridpopup.js). Then the plan is mixed and each group says if it is staged, so the Confirm keeps the two apart.
// ends gives the items of the route numbers: the Grid popup's are item numbers (routerids.js). A route of Capture status
// (gridcapture.js) can have `ties` and `via`, the tie lines it goes through.
export function gridPlan(routes, warnings, ends = { src: (n) => srcItem(n), dst: (n) => dstItem(n) }) {
  const mixed = routes.some((r) => r.box);
  const by = new Map();
  for (const r of routes) {
    if (!by.has(r.dst)) by.set(r.dst, []);
    const g = { src: ends.src(r.src), levels: r.levels, ...(r.ties ? { ties: r.ties, via: r.via } : {}) };
    by.get(r.dst).push(mixed ? { ...g, staged: !r.box } : g);
  }
  const plan = { verb: 'grid', warnings, items: [...by].map(([dst, groups]) => routeItem(ends.dst(dst), groups)) };
  return mixed ? { ...plan, mixed } : plan;
}

export const patchPlan = (src, dsts, levels) => ({
  verb: 'patch',
  items: dsts.map((dst) => routeItem(dst, [{ src, levels }])),
});

// The patch the boxes hold, as preset saving wants it: null until Source and a destination are set.
export const boxPatch = (src, dsts, lvl) => (src && dsts.length ? { src, dsts, levels: lvl.empty() ? [] : lvl.levels() || [] } : null);

// What the routers do not have is left out and listed in warnings. Validated at save
// (presetProblem), not here. defaults: the first router's default levels; another router's come from its own
// settings. A route across routers keeps its stored tie lines (ties on its group), so the tie confirm page opens on
// them (tieflow.js).
export function presetPlan(preset, defaults) {
  // The shown names keep a gone number's old name, so the server's Broken mark decides. A mark of a router names it.
  const uidOf = (router) => routerData(router).uid;
  const marked = (kind, n, router = '') =>
    (preset.broken || []).some(
      (m) => m?.kind === kind && (kind === 'tie' ? m?.tie === n : m?.ref?.n === n && (!m?.ref?.router || !router || m.ref.router === uidOf(router))),
    );
  // A router that the page does not have, or that the server marks, gives no route: its UID is not the first router.
  const routerMarked = (router) => !!router && (preset.broken || []).some((m) => m?.kind === 'router' && m.ref?.router === router);
  const routerGone = (router) => !routerKnown(router) || routerMarked(router);
  const tieIds = new Set((S.cfg?.tieLines || []).map((t) => t.id));
  const r = resolvePreset(
    preset,
    {
      src: (n, router) => !routerGone(router) && routerData(router).srcBy.has(n) && !marked('source', n, router),
      dst: (n, router) => !routerGone(router) && routerData(router).dstBy.has(n) && !marked('destination', n, router),
      level: (u, router) => !routerGone(router) && routerData(router).levelBy.has(u),
      tie: (id) => tieIds.has(id) && !marked('tie', id),
    },
    (router) => (isDefaultRouter(routerData(router)) ? defaults : parseLevels('', false, router) || []),
  );
  // The Broken banner (brokenbanner.js) names a marked part with these words too.
  const what = (m) => {
    if (m.kind === 'level') return `Level ${m.n}`;
    if (m.kind === 'tie') return 'A route across routers: its tie line';
    const it = m.kind === 'source' ? srcItem(m.n, '', m.router) : dstItem(m.n, '', m.router);
    return `${m.kind[0].toUpperCase()}${m.kind.slice(1)} ${numText(it)}`;
  };
  // A part the server marks Broken is left out too, and the preview says so (the Broken banner also names it).
  const why = (m) => {
    if (routerMarked(m.router)) return 'A route on a router that is Broken';
    if (marked(m.kind, m.n, m.router)) return `${what(m)}: Broken`;
    return routerKnown(m.router) ? `${what(m)}: not on the router` : 'A route on a router that is not in Sode';
  };
  const warnings = [...new Set(r.missing.map(why))];
  // The preview names each destination a missing part takes away from (missingDsts), so a destination with a route
  // too counts once. A part with no destination keeps a row of its own.
  const out = [];
  const seen = new Set();
  for (const m of r.missing) {
    const dsts = missingDsts(preset, m);
    if (!dsts.length) out.push({ reason: why(m) });
    for (const d of dsts) {
      const dst = dstItem(d.dst, '', routerOfItem({ router: d.router }));
      const key = `${routerOfItem(dst)} ${dst.n}`;
      const reason = why(m);
      if (seen.has(`${key}|${reason}`)) continue;
      seen.add(`${key}|${reason}`);
      out.push({ dst, key, dstShow: labelNode(dst), reason });
    }
  }
  return {
    out,
    verb: 'preset',
    preset: preset.name,
    presetId: preset.id,
    title: `Preset: ${preset.name}`,
    warnings,
    items: r.routes.map((t) =>
      routeItem(
        dstItem(t.dst, '', routerOfItem({ router: t.dstRouter })),
        t.groups.map((g) => ({ src: srcItem(g.src, '', routerOfItem({ router: g.router })), levels: g.levels, ...(g.ties ? { ties: g.ties } : {}) })),
      ),
    ),
  };
}
// Follows are left out of an undo unless extra.on (shared by copies of the plan). A destination
// followed more than once goes back to before the oldest follow: one undo each, not several
// that race.
function withFollows(plan, follows) {
  const oldest = new Map();
  for (const f of follows) {
    const key = `${f.router || ''} ${f.dst}`;
    if (!oldest.has(key) || f.id < oldest.get(key).id) oldest.set(key, f);
  }
  return oldest.size ? { ...plan, extra: { items: [...oldest.values()].map(undoItem), on: false } } : plan;
}
export const restorePlan = (then, at) => ({ verb: 'undo', items: [undoItem(then)], at });
export const undoPlan = (e) => withFollows({ verb: 'undo', items: [undoItem(e)] }, e.follows || []);
// A take's plans; a Protect row's Undo is its own (protects.js PROTECT_ENTRY, PROTECT_GROUP). The Group of a tie take
// can hold a Protect entry (tieprotect.go): its routes undo, and its Protect stays.
// The Undo of a tie take puts back the destinations asked for, never a tie line, so hop entries (tie) are out.
export const groupUndoPlan = (f) =>
  withFollows(
    { verb: 'undo', items: f.entries.filter((e) => !e.protect && !(e.tie && !e.ext)).map(undoItem) },
    f.entries.flatMap((e) => e.follows || []),
  );
// A Group with Failed takes that no Retry resolved retries only those; otherwise it redoes every redoable take. Empty
// items = nothing to offer. ofUndo marks a redo of an undo row, which leaves Last alone.
// Tie takes: the Retry of the destination entry (origin) runs the hops again on the server. Thus a hop entry (tie)
// gets no Retry of its own. Redo of a tie take is a route from the typed source with its tie lines (tieAgainItem), so
// the confirm opens the picker on it.
export function againPlan(row) {
  const es = (row.f ? row.f.entries : [row.e]).filter((e) => e && !e.tie && !e.protect);
  const failed = es.filter(isOpenFailure);
  const use = (failed.length ? failed : es).filter((e) => (e.origin && !isOpenFailure(e) ? e.levels.length > 0 : canRedo(e)));
  const plan = { verb: failed.length ? 'retry' : 'redo', items: use.map(againItem) };
  return use.some((e) => e.undo) ? { ...plan, ofUndo: true } : plan;
}

// The one table of verb wording. busy: banner while it sends; resets: whether a send clears the
// patch boxes (only a new patch does).
export const VERBS = {
  patch: { word: 'take', ask: 'take', busy: 'Taking…', resets: true },
  undo: { word: 'undo', ask: 'undo', busy: 'Undoing…', resets: false },
  // Put a tie line back: the Undo of a hop entry (historyrows.js putBacks).
  putback: { word: 'put back', ask: 'put back', busy: 'Putting back…', resets: false },
  retry: { word: 'retry', ask: 'retry the take of', busy: 'Retrying…', resets: false },
  redo: { word: 'redo', ask: 'redo the take of', busy: 'Redoing…', resets: false },
  preset: { word: 'take', ask: 'take', busy: 'Taking…', resets: false },
  // The Grid popup's staged routes (gridpopup.js). They are not the patch boxes, so a send leaves the boxes alone.
  grid: { word: 'take', ask: 'take', busy: 'Taking…', resets: false },
  // A Protect is no take: protects.js sends it (plan.protect).
  protect: { word: 'protect', ask: 'protect', busy: 'Protecting…', resets: false },
  unprotect: { word: 'free protect', ask: 'free the Protect on', busy: 'Freeing…', resets: false },
};
export const planVerb = (plan) => VERBS[plan.verb].word;
// How many routes the plan sends, as the head line of its preview counts them. 0 for a plan that is no take.
export const planTakes = (plan, prot = new Map()) =>
  planVerb(plan) === 'take' ? plan.items.filter((i) => refusedGroups(i.groups, prot.get(i)).length < i.groups.length).length : 0;
export const planEmpty = (plan) => !plan.protect && !plan.items.some((i) => i.groups.length);

function routeText(t, already = []) {
  const uid = routerOfItem(t.dst);
  return (
    `${t.g.src.label} → ${t.dst.label} (${levelsPhrase(t.g.levels, uid)}` +
    (already.length ? `; ${levelText(already, uid)} ${already.length === 1 ? 'was' : 'were'} already on ${t.g.src.label}` : '') +
    ')'
  );
}

function capped(list, n = 3) {
  return list.length <= n ? list.join('; ') : `${list.slice(0, n).join('; ')}; and ${list.length - n} more`;
}

// uniqueEnds: each source or destination one time. A number on two routers is two ends.
const uniqueEnds = (its) => [...new Map(its.map((it) => [`${routerOfItem(it)} ${it.n}`, it])).values()];
const countEnds = (its) => uniqueEnds(its).length;

const failTopic = (kind) => (kind === 'error' ? 'fixFailed' : '');

function takeResult(m) {
  const b = takes.get(m.id);
  if (!b) return;
  takes.delete(m.id);
  noteOwn([m.entry], S.hist);
  b.results.push({ id: m.id, ...b.byId.get(m.id), ok: m.ok, err: m.err, entry: m.entry, already: m.already || [] });
  if (b.results.length < b.byId.size) return;
  const undo = b.verb === 'undo';
  const dsts = countEnds(b.results.map((r) => r.dst));
  // Answers come in any order; the banner has the order of the Confirm.
  b.results.sort((x, y) => x.id - y.id);
  const failed = b.results.filter((r) => !r.ok);
  if (!failed.length) {
    const many = dsts > 1 ? ` ${dsts} destinations` : '';
    const title = undo ? `Undone${many && ' on' + many}` : b.verb === 'putback' ? 'Put back' : resultText(b.results.length);
    showResult('ok', title, capped(b.results.map((r) => routeText(r, r.already))));
    return;
  }
  // The banner follows the failed takes' entries, so it shrinks as they are confirmed late or
  // retried (refreshResult).
  const track = { verb: b.verb, total: b.results.length, items: failed.map((r) => ({ entry: r.entry, dst: r.dst, err: r.err })) };
  const banner = failureBanner(track);
  track.key = banner.key;
  showResult(banner.kind, banner.title, banner.text, track, failTopic(banner.kind));
}

// The levels that a failed take changed all the same. Its other confirmed levels had the source before it.
const changedLevels = (e) => (e ? confirmed(e).filter((u) => !e.already?.includes(u)) : []);

// Every level of a failed take by its outcome ("levels 1–4 changed; levels 5–17 no answer"), so the reader knows what is on
// now. Entries without outcomes give a clipped err.
export function outcomeText(e, err) {
  const why = e ? failureGroups(e) : [];
  if (why.length) {
    const say = (levels, text) => (levels.length ? [`${levelsPhrase(levels, e.router)} ${text}`] : []);
    const there = e.already || [];
    return [
      ...say(changedLevels(e), 'changed'),
      ...say(there, there.length === 1 ? 'was already there' : 'were already there'),
      ...why.flatMap((g) => say(g.levels, g.text)),
    ].join('; ');
  }
  const t = e?.err || err || 'failed';
  return t.length > 90 ? `${t.slice(0, 87)}…` : t;
}

// The banner's title for n failed routes of total. entries: those of the failed routes, since one can have changed some of
// its levels. The tie take has it too (tieflow.js).
export const failTitle = (what, n, total, entries, still = false) =>
  `${what} ${n < total || entries.some((e) => changedLevels(e).length) ? 'partly failed' : 'failed'}${total > 1 ? ` (${n} of ${total}${still ? ' still' : ''})` : ''}`;

// One line per distinct outcome. A take is resolved after its entry is ok (confirmed late) or a
// retry went through; with none left the banner turns into a confirmation.
export function failureBanner(t, hist = S.hist) {
  const byId = new Map(hist.map((e) => [e.id, e]));
  const retried = new Set(hist.filter((e) => e.ok && e.retry != null).map((e) => e.retry));
  const open = t.items.filter((it) => {
    const e = byId.get(it.entry);
    return !(e && (e.ok || retried.has(e.id)));
  });
  const what = t.verb === 'undo' ? 'Undo' : 'Take';
  if (!open.length) {
    const n = t.items.length;
    const title = `${what} resolved: ${n === 1 ? 'the take' : `all ${n} takes`} confirmed`;
    return { kind: 'ok', title, key: title, text: 'Late Result, or a retry went through.' };
  }
  const lines = new Map();
  for (const it of open) {
    const k = outcomeText(byId.get(it.entry), it.err);
    if (!lines.has(k)) lines.set(k, []);
    lines.get(k).push(it.dst.label);
  }
  const rows = [...lines].map(([k, dsts]) => `${dsts.slice(0, 3).join(', ')}${dsts.length > 3 ? ` +${dsts.length - 3}` : ''}: ${k}`);
  const shown = rows.slice(0, 3);
  if (rows.length > 3) shown.push(`and ${rows.length - 3} more; see History`);
  const title = failTitle(
    what,
    open.length,
    t.total,
    open.map((it) => byId.get(it.entry)),
    open.length < t.items.length,
  );
  return { kind: 'error', title, key: [title, ...shown].join('\n'), text: () => el('div', null, ...shown.map((l) => el('div', null, l))) };
}

function refreshResult() {
  const r = S.result;
  if (!r?.track) return;
  const next = failureBanner(r.track);
  if (next.key === r.track.key) return;
  r.track.key = next.key;
  setResult({ kind: next.kind, title: next.title, text: next.text, track: r.track, topic: failTopic(next.kind) });
}
on('history', refreshResult);

const crosses = (i) => i.groups.some((g) => routerOfItem(g.src) !== routerOfItem(i.dst));

// The Protects of items. A route across routers has its own once its tie lines are chosen (keptItems, tietakerules.js).
function protOf(items) {
  const prot = new Map();
  for (const i of items) {
    if (!i.groups.length) continue;
    const levels = i.groups.flatMap((g) => g.levels);
    if (crosses(i)) {
      const held = i.path && tieHeld(i.dst, levels, i.path, i.names);
      if (held) prot.set(i, held);
      continue;
    }
    const p = holdsAt(i.dst.n, levels, routerOfItem(i.dst));
    if (p.levels.length) prot.set(i, p);
  }
  return prot;
}

// planNow reads the ends of an open Confirm's plan again (keyconfirm.js now), so it shows the names of now. It gives the
// plan's prot of now. It changes the items in place: copies of the plan and prot share them. The numbers, levels and
// routers stay, so the plan sends the same.
export function planNow(plan) {
  const src = (it) => srcItem(it.n, it.name, routerOfItem(it));
  const dst = (it) => dstItem(it.n, it.name, routerOfItem(it));
  for (const i of [...plan.items, ...(plan.extra?.items || [])]) {
    i.dst = dst(i.dst);
    for (const g of i.groups) g.src = src(g.src);
  }
  for (const d of plan.protect?.dsts || []) d.dst = dst(d.dst);
  // A new node each time: the one before is in the page.
  for (const o of plan.out || []) if (o.dst) o.dstShow = labelNode((o.dst = dst(o.dst)));
  return protOf(plan.items);
}

const outsideOf = (plan) => planOutside(S.myRights, plan, off(), levelLabel, rightsRouter);

// rightsNote is the words of planBlocked for a plan that Rights stop now, or null. An open Confirm shows them, since the
// Rights can change after it opened. Its Take is then off (confirmlive.js NO_TAKE).
export function rightsNote(plan) {
  const outside = !plan.protect && outsideOf(plan);
  if (!outside) return null;
  return el('div', tone('error', 'alert'), el('div', null, el('div', 'bl-alert__title', 'Outside your Rights'), outside));
}

// A plan whose every route is refused (refusedGroups) sends nothing: planBlocked does not open its Confirm, and an open
// Confirm stops.
const allHeld = (items, prot) => items.length > 0 && items.every((i) => refusedGroups(i.groups, prot.get(i)).length === i.groups.length);
const taken = (plan) => plan.items.filter((i) => i.groups.length);

// stopWords says why an open Confirm has nothing to send now, or ''. prot is planNow's. The Rights have their own words
// (rightsNote).
export const stopWords = (plan, prot) => (!plan.protect && allHeld(taken(plan), prot) ? `Nothing to ${planVerb(plan)}: each destination is protected.` : '');
export const planStopped = (plan, prot) => !!rightsNote(plan) || !!stopWords(plan, prot);

// prot: each protected item's protection, keyed by the item itself, so copies of the plan must
// stay shallow. Blocks only when every destination is protected; otherwise those are refused
// and the rest go.
export function planBlocked(plan) {
  let prot = new Map();
  // An item of a router that the page no longer has must not go to the first router (routerOfItem).
  const gone = plan.items.find((i) => !itemsKnown(i.dst, ...i.groups.map((g) => g.src)));
  if (gone) return { block: { kind: 'error', title: 'Router not in Sode', text: `${gone.dst.label}: its router is not in Sode now.` }, prot };
  const down = notLinked(plan);
  if (down != null) {
    // With two or more routers the text names the router, the first one too.
    const server = !!S.ws && S.wsState === 'up';
    const router = S.routers.length > 1 ? `Router ${routerData(down).prefix}` : 'the router';
    const text = server ? `Sode is not connected to ${router}.` : 'This browser is not connected to Sode.';
    return { block: { kind: 'error', title: 'Not connected', text, topic: 'fixNotSent', server }, prot };
  }
  if (plan.protect) return { block: null, prot };
  const outside = outsideOf(plan);
  if (outside) return { block: { kind: 'error', title: 'Outside your Rights', text: outside, topic: 'fixRights' }, prot };
  const live = taken(plan);
  // A take sends each route to the router of its destination, with the source number of that router.
  const across = live.find(crosses);
  // Routes across routers open the Tie line picker for each (tieflow.js). A take with plain routes too then opens the
  // confirm. An item across routers has one route; undo, retry and put-back items go another way.
  const tie = !!across && !plan.extra?.on && live.every((i) => !i.undo && !i.retry && !i.putBack) && live.filter(crosses).every((i) => i.groups.length === 1);
  if (across && !tie) {
    return {
      block: { kind: 'error', title: 'Route across routers', text: `${across.dst.label}: a route across routers needs a tie line.`, topic: 'tieLines' },
      prot,
    };
  }
  prot = protOf(live);
  const hit = live.filter((i) => prot.has(i));
  if (tie) return { block: null, prot, tie };
  if (!allHeld(live, prot)) return { block: null, prot };
  if (hit.length === 1) {
    const [i] = hit;
    const p = prot.get(i);
    return {
      block: {
        kind: 'error',
        title: 'Destination protected',
        text: `${i.dst.label}: ${protectedText(p)}.`,
        topic: 'fixProtect',
      },
      prot,
    };
  }
  return {
    block: {
      kind: 'error',
      title: 'Destinations protected',
      text: `All ${hit.length} destinations are protected: ${hit.map((i) => i.dst.label).join(', ')}.`,
      topic: 'fixProtect',
    },
    prot,
  };
}

// showBlocked says why a take did not start.
export function showBlocked(block, plan) {
  const kept = block.server === false && plan.verb === 'patch' ? ' The boxes keep the route.' : '';
  return showResult(block.kind, block.title, `${block.text} Nothing was sent.${kept}`, null, block.topic);
}

// notLinked gives the router of the plan that has no link ('' when the page has no socket), or null when every one has.
function notLinked(plan) {
  if (!S.ws || S.wsState !== 'up') return '';
  const uids = plan.items.length ? new Set(plan.items.map((i) => routerOfItem(i.dst))) : new Set(['']);
  for (const uid of uids) if (routerData(uid).link !== 'up') return uid;
  return null;
}

// The source that the take of History entry e asked for. A tie take keeps it as its origin, on the router of that source.
const takenSrc = (e) => (e.origin ? srcItem(e.origin.n, e.origin.name || '', e.origin.router) : srcItem(e.src, e.srcName, e.router));

function planQuestion(plan) {
  const to = destPart(plan.items.map((i) => i.dst));
  if (plan.at) {
    return el(
      'div',
      null,
      'Go back to ',
      strong(labelNode(srcItem(plan.at.src, plan.at.srcName, plan.at.router))),
      ' on ',
      ...to,
      `, as at ${fmtClock(plan.at.time)}?`,
    );
  }
  const stack = plan.items.length === 1 && plan.items[0].undo?.chain;
  if (stack) {
    return el('div', null, `Undo ${stack.length} changes on `, ...to, `, back to before ${fmtClock(stack[stack.length - 1].time)}?`);
  }
  if (plan.verb === 'undo') {
    const srcs = uniqueEnds(plan.items.map((i) => takenSrc(i.undo)));
    return el('div', null, 'Undo the take of ', srcs.length === 1 ? strong(labelNode(srcs[0])) : `${srcs.length} sources`, ' to ', ...to, '?');
  }
  const srcs = uniqueEnds(plan.items.flatMap((i) => i.groups.map((g) => g.src)));
  // A mixed plan names the destinations in the order the preview shows them (takePreview): the boxes' destinations first.
  const boxed = (i) => i.groups.some((g) => !g.staged);
  const order = plan.mixed ? [...plan.items.filter(boxed), ...plan.items.filter((i) => !boxed(i))] : plan.items;
  return takeQuestion(
    VERBS[plan.verb].ask,
    srcs,
    order.map((i) => i.dst),
  );
}

// Levels an undo would overwrite besides the take's own: those restored where dst no longer has
// the take's source. Levels the take never confirmed cannot tell, so only the rest are checked;
// an entry without recorded failures checks none.
export function changedSince(item) {
  const e = item.undo;
  if (!e || (!e.ok && !e.failed?.length)) return [];
  const uid = routerOfItem(item.dst);
  const t = routerData(uid).tally.get(e.dst);
  const failed = new Set(e.ok ? [] : e.failed);
  const levels = item.groups.flatMap((g) => g.levels).filter((u) => !failed.has(u) && t?.has(u) && t.get(u) !== e.src);
  return bySource(
    e.dst,
    levels.sort((a, b) => a - b),
    uid,
  );
}

// A non-undo item that changes nothing: dst already has the source on every level (the router
// sends no reply).
export function alreadyThere(item) {
  if (item.undo) return false;
  const t = routerData(routerOfItem(item.dst)).tally.get(item.dst.n);
  return !!t && item.groups.length > 0 && item.groups.every((g) => g.levels.length > 0 && g.levels.every((u) => t.get(u) === g.src.n));
}

// The Undo confirm's notes on levels it leaves as they are, in the levels of the destination's router.
export function undoNotes(item) {
  const uid = routerOfItem(item.dst);
  const lv = (l) => `Level${l.length === 1 ? '' : 's'} ${levelText(l, uid)}`;
  return [
    item.untouched?.length ? `${lv(item.untouched)}: the take did not change ${item.untouched.length === 1 ? 'it' : 'them'}, left as is.` : '',
    item.skipped?.length ? `${lv(item.skipped)}: nothing was routed before, left as is.` : '',
  ].filter(Boolean);
}

const levelsOf = (groups) => [...new Set(groups.flatMap((g) => g.levels))].sort((a, b) => a - b);

function itemSummary(item, boxed, prot, since) {
  const all = levelsOf(item.groups);
  const uid = routerOfItem(item.dst);
  const before = bySource(item.dst.n, all, uid).map((r) => srcRow(r.levels, tallyText(r.src, uid), null, null, uid));
  return [
    ...item.groups.map((g) => routeRow(g.levels, labelNode(g.src), labelNode(item.dst), uid)),
    item.via ? el('div', 'sode__route', el('span', 'bl-badge', `Via ${item.via}`)) : null,
    ...(since ? changedSince(item) : []).map((r) =>
      el(
        'div',
        'sode__route',
        levelBar(r.levels, uid),
        el('span', tone('warn', 'badge'), 'Changed since'),
        `now ${tallyText(r.src, uid)}; undo will replace it`,
      ),
    ),
    alreadyThere(item) ? el('div', 'sode__route', el('span', 'bl-badge', 'Already there')) : null,
    prot ? el('div', 'sode__route', levelBar(levelsOf(refusedGroups(item.groups, prot)), uid), ...prot.holds.map(holdBadge), 'will be refused') : null,
    ...undoNotes(item).map((t) => el('div', 'bl-text-muted sode__hist-note', t)),
    ...(!before.length
      ? []
      : boxed
        ? [el('div', 'sode__plan-before', el('div', 'bl-label sode__label', 'Replacing'), ...before)]
        : [el('div', 'bl-label sode__label', 'Replacing'), ...before]),
  ].filter(Boolean);
}

// What a destination of router uid has now on levels, as a preview route's now. With tie true, a source through a tie
// line is not known here (the tie confirm reads the destination's own router).
export const nowOf = (n, levels, uid, tie = false) =>
  nowRows(
    bySource(n, levels, uid),
    (r) => (tie && r.via ? null : `${uid} ${r.src}`),
    (r) => tallyText(r.src, uid),
  );

// The left-out parts of a plan as preview rows. A preset or the Grid popup gives its own (out), which name each
// destination. Else each warning is a row.
const leftOutParts = (plan) => (plan.out ? plan.out.map((o) => ({ ...o })) : (plan.warnings || []).map((reason) => ({ reason })));

// A take as the preview table wants it (preview.js): the plan's warnings and its refused routes are left out, the rest are
// its routes. A mixed plan lists the boxes' destinations first, as planQuestion names them; a staged group says so.
export function takePreview(plan, prot = new Map()) {
  const boxed = (i) => i.groups.some((g) => !g.staged);
  const items = plan.mixed ? [...plan.items.filter(boxed), ...plan.items.filter((i) => !boxed(i))] : plan.items;
  const out = leftOutParts(plan);
  const routes = [];
  for (const i of items) {
    const uid = routerOfItem(i.dst);
    const key = `${uid} ${i.dst.n}`;
    const p = prot.get(i);
    const held = refusedGroups(i.groups, p);
    if (held.length) out.push({ dst: i.dst, key, dstShow: labelNode(i.dst), levels: levelsOf(held), uid, reason: p.text || protectedText(p) });
    const will = i.groups
      .filter((g) => !held.includes(g))
      .map((g) => ({
        id: `${routerOfItem(g.src)} ${g.src.n}`,
        levels: g.levels,
        show: labelNode(g.src),
        badge: g.staged
          ? el('span', `${tone('staged', 'badge')} sode__plan-staged`, 'Staged')
          : g.via || i.via
            ? el('span', 'bl-badge', `Via ${g.via || i.via}`)
            : null,
      }));
    if (!will.length) continue;
    const all = levelsOf(will);
    routes.push({
      dst: i.dst,
      key,
      dstShow: labelNode(i.dst),
      will,
      now: plan.asNow ? will.map((g, k) => ({ ...g, show: labelNode(i.groups[k].src), badge: null })) : nowOf(i.dst.n, all, uid),
      uid,
    });
  }
  return { routes, out };
}

// A router with one level has its routes on all levels, so the cell is words, as in levelBar.
export function previewLevels(levels, uid) {
  const rd = routerData(uid);
  if (rd.levels.length === 1) return el('span', null, 'All levels');
  const rt = S.routers.length > 1 ? `${rd.prefix}: ` : '';
  return levelSwatches(levels.map((u) => rd.levelBy.get(u)).filter(Boolean), `Levels ${rt}${levelText(levels, uid)}`);
}

// How the main page draws a preview's levels; the tie confirm (tieconfirm.js) uses it too.
export const PREVIEW_DRAW = {
  bar: (levels, row) => previewLevels(levels, row.uid),
  words: (levels, row) => `Level${levels.length === 1 ? '' : 's'} ${levelText(levels, row.uid)}`,
};

// The preview table of a take plan, with no question: the Save as preset dialog shows it (presetsave.js). It reads the
// same protected levels as the take Confirm (planBlocked), so the two tables are the same for the same plan.
// A plan with asNow set holds what the destinations have now (Capture status), so a Protect leaves nothing out.
export const planPreview = (plan) => previewNodes(takePreview(plan, plan.asNow ? new Map() : planBlocked(plan).prot), PREVIEW_DRAW);

// planRoutes: the routes of a plan with what each destination has now, for the words of a change (confirmlive.js changeNote).
export const planRoutes = (plan, prot) => (plan.protect ? [] : takePreview(plan, prot).routes);

export function planSummary(plan, { prot = new Map(), spaceHint = false } = {}) {
  if (plan.protect) return protectSummary(plan);
  const title = plan.title ? el('div', 'bl-label sode__label', plan.title) : null;
  // A take shows the preview table, which lists what it leaves out; an undo keeps its own items and notes.
  if (plan.verb !== 'undo')
    return [rightsNote(plan), title, planQuestion(plan), ...previewNodes(takePreview(plan, prot), PREVIEW_DRAW), extraBox(plan, spaceHint)].filter(Boolean);
  // Restore goes back past newer changes on purpose; other undos warn.
  const since = !plan.at;
  const undone = plan.items.map((i) => i.undo).filter(Boolean);
  const whoseWords = whoseText(undone, { own: ownTakes(), me: profileName(), users: S.userNames, keyOf: entryKey });
  const whose = whoseWords ? el('div', 'bl-text-strong', whoseWords) : null;
  const head = [
    rightsNote(plan),
    title,
    plan.warnings?.length
      ? el(
          'div',
          tone('warn', 'alert'),
          el('div', null, el('div', 'bl-alert__title', `${plan.warnings.length} left out`), ...plan.warnings.map((l) => el('div', null, l))),
        )
      : null,
  ];
  if (plan.items.length === 1)
    return [...head, planQuestion(plan), whose, ...itemSummary(plan.items[0], false, prot.get(plan.items[0]), since), extraBox(plan, spaceHint)].filter(
      Boolean,
    );
  return [
    ...head,
    planQuestion(plan),
    whose,
    ...plan.items.map((i, n) => planItemBox(i, `${n + 1}/${plan.items.length}`, prot.get(i), since)),
    extraBox(plan, spaceHint),
  ].filter(Boolean);
}

function planItemBox(item, count, prot, since) {
  return el('section', 'sode-role sode-role--dst sode__plan-item', planItemHead(count, item.dst), ...itemSummary(item, true, prot, since));
}

function extraBox(plan, spaceHint) {
  const x = plan.extra;
  if (!x) return null;
  const n = x.items.length;
  const names = x.items.map((i) => i.dst.label);
  // label: the put-back offer of a tie take's Undo (tieundorules.js), else the External follow entries.
  const text = x.label || `Also undo ${n} External follow ${n === 1 ? 'entry' : 'entries'}: ${names.slice(0, 3).join(', ')}${n > 3 ? ', …' : ''}`;
  const c = el('input', 'bl-check__input');
  c.type = 'checkbox';
  c.checked = x.on;
  c.addEventListener('change', () => {
    x.on = c.checked;
  });
  return el('label', 'bl-check sode__plan-extra', c, el('span', 'bl-check__label', `${text}${spaceHint ? ' (Space)' : ''}`));
}

// This browser's last patch as numbers, so names stay current. Null until it makes one: History
// holds other people's takes and must not fill a box. Stored per browser (every tab and user
// shares it); memory answers only when storage is blocked or this tab's last write did not land.
const LAST_KEY = 'sode-last-take';
let lastPatch = null;
let lastWriteFailed = false;

// Another tab's take: its Last (and the Next built on it) shows here too.
globalThis.addEventListener?.('storage', (e) => {
  if (e.key === LAST_KEY || e.key === null) emit('last');
});

const isNum = (v) => Number.isInteger(v) && v >= 0;
const isPair = (v) => Array.isArray(v) && isNum(v[0]) && typeof v[1] === 'string';
const validLast = (t) =>
  !!t &&
  isPair(t.src) &&
  Array.isArray(t.dsts) &&
  t.dsts.length > 0 &&
  t.dsts.every(isPair) &&
  Array.isArray(t.levels) &&
  t.levels.every(isNum) &&
  (t.router === undefined || typeof t.router === 'string') &&
  (t.dstRouter === undefined || typeof t.dstRouter === 'string');

// A redo counts when all its routes share one source and one set of levels; Retry, Preset and
// undo never set Last. Null means leave Last as it is. lastOf is the patch inside a larger take that
// sets Last (the Grid popup's One Take, gridpopup.js).
export function lastFromPlan(p) {
  if (p.lastOf) return lastFromPlan(p.lastOf);
  if ((p.verb !== 'patch' && p.verb !== 'redo') || p.ofUndo) return null;
  const gs = p.items.flatMap((i) => i.groups.map((g) => ({ dst: i.dst, g })));
  if (!gs.length) return null;
  // Last names one router for its destinations.
  if (new Set(gs.map(({ dst }) => routerOfItem(dst))).size > 1) return null;
  const { src, levels } = gs[0].g;
  const sorted = (l) => [...l].sort((x, y) => x - y);
  const lv = sorted(levels);
  if (p.verb === 'redo' && !gs.every(({ g }) => sameEnd(g.src, src) && sameList(sorted(g.levels), lv))) return null;
  const last = { src: [src.n, src.name], dsts: gs.map(({ dst }) => [dst.n, dst.name]), levels: lv };
  // Last names its router, the first router too, so a reorder of the routers cannot move it. A route across routers
  // (Tie line picker) also names the router of its destinations; Last keeps the typed ends, not the hops.
  const uid = routerOfItem(src);
  const dstUid = routerOfItem(gs[0].dst);
  return { ...last, ...(uid ? { router: uid } : {}), ...(dstUid !== uid ? { dstRouter: dstUid } : {}) };
}

// A stored value that fails to parse is no Last, not a cue to fall back to memory.
function readLast() {
  let raw;
  try {
    raw = localStorage.getItem(LAST_KEY);
  } catch {
    return lastPatch;
  }
  if (raw == null) return lastWriteFailed ? lastPatch : null;
  try {
    const t = JSON.parse(raw);
    return validLast(t) ? t : null;
  } catch {
    return null;
  }
}

export function lastTake() {
  const t = readLast();
  const uid = t?.router || '';
  const dstUid = t?.dstRouter ?? uid;
  // A router that this page no longer has gives no Last.
  if (!t || !routerKnown(uid) || !routerKnown(dstUid)) return null;
  if (!routerData(uid).srcBy.has(t.src[0]) || !t.dsts.every(([n]) => routerData(dstUid).dstBy.has(n))) return null;
  return {
    src: srcItem(...t.src, uid),
    dsts: t.dsts.map(([n, name]) => dstItem(n, name, dstUid)),
    // Levels are those of the destinations' router.
    levels: t.levels.filter((u) => routerData(dstUid).levelBy.has(u)),
  };
}

// Last take with source and every destination one number higher (Cam 1 → Rec 1 + Rec 5 then Cam
// 2 → Rec 2 + Rec 6). A side is null/empty when any number would run past the router's list.
// Levels are not carried. Repeats: while a box still holds what the last Next fill put there
// (run), the next step starts from that. A take, Clear or hand pick ends the run by itself.
let run = { src: null, dsts: null };

export function nextTake(state) {
  const t = lastTake();
  if (!t) return null;
  const src = run.src && sameEnd(state?.src, run.src) ? run.src : t.src;
  const base = run.dsts && state && run.dsts.every((d) => state.dsts.some((x) => sameEnd(x, d))) ? run.dsts : t.dsts;
  // Each end steps on its own router: a take through a tie line has its destinations on another one.
  const dsts = base.map((d) => nextOf(d, routerData(routerOfItem(d)).dstBy));
  return { src: nextOf(src, routerData(routerOfItem(src)).srcBy), dsts: dsts.every(Boolean) ? dsts : [], levels: [] };
}

export function usedNext(k, t) {
  if (k === 'src') run.src = t.src;
  else if (k === 'dst') run.dsts = t.dsts;
}

export function resetNext() {
  run = { src: null, dsts: null };
}

// The name search nextAfter (boxlist.js) uses for the Next match behavior setting: null for Next number. The Next chip
// and the next add both take it, so they use the one setting.
export function nextFind(items) {
  return pref('nextMode') === 'fuzzy' ? (q) => search(items, q, items.length) : null;
}

// armedAdd is the destination that the next add on an empty Destination box adds after the add of last. It is on the
// router of last, and skips those that the box has (chosen). The desktop and the phone both use it.
export function armedAdd(last, chosen) {
  const all = routerData(routerOfItem(last)).dsts;
  return nextAdd(last, all, chosen, nextFind(all));
}

// The next number, or with Next match of the name the next router-order match on the name's text.
function nextOf(it, by) {
  const all = [...by.values()];
  return nextAfter(it, all, { find: nextFind(all) });
}

const sameList = (a, b) => a.length === b.length && a.every((x, i) => x === b[i]);

// A Last or Next chip of box k is the small Sode chip with the role bar of its box. Levels have no role. It is also
// the kit's button for its hover and focus, as History's ends are.
const LAST_ROLE = { src: ' sode-chip--src', dst: ' sode-chip--dst', lvl: '' };
// value is what lastChip gives: false makes a disabled chip with its tag only, which keeps the chip's place.
// bar is lastChip's lvlBar: the color bar of the levels, along the bottom edge. The text says the same, so it is only for the eye.
export function lastButton(k, name, value, bar = null) {
  const b = el(
    'button',
    `bl-btn sode-chip sode-chip--sm${LAST_ROLE[k]} sode__last${name === 'Next' ? ' sode__next' : ''}`,
    el('span', 'sode__tag', name),
    el('span', 'sode__last-text', ...(value || [])),
  );
  if (value && bar && !oneLevel(bar.uid)) {
    const row = levelBar(bar.levels, bar.uid);
    row.setAttribute('aria-hidden', 'true');
    // The marks have no numbers, so the text of the chip is only its words.
    row.querySelectorAll('.sode-level__num').forEach((n) => n.remove());
    b.classList.add('sode__last--bar');
    b.append(row);
  }
  b.type = 'button';
  b.disabled = !value;
  return b;
}

// false when the box already has it. For levels, also false when they are the default.
export function lastChip(t, state) {
  if (!t) return { src: false, dst: false, lvl: false };
  // Levels are those of the destinations' router (lastTake).
  const uid = routerOfItem(t.dsts[0]);
  return {
    src: t.src && !sameEnd(state.src, t.src) && [labelNode(t.src)],
    dst: !t.dsts.every((d) => state.dsts.some((x) => sameEnd(x, d))) && [
      labelNode(t.dsts[t.dsts.length - 1]),
      t.dsts.length > 1 ? ` +${t.dsts.length - 1}` : '',
    ],
    lvl: t.levels.length > 0 && !sameList(state.levels, t.levels) && !sameList(t.levels, parseLevels('', false, uid) || []) && [levelText(t.levels, uid)],
    lvlBar: t.levels.length > 0 ? { levels: t.levels, uid } : null,
  };
}

// noteLast makes plan p this browser's Last, when lastFromPlan gives one. The Tie line picker calls it after a take
// succeeded, then emits 'last' so the chips show it.
export function noteLast(p) {
  const last = lastFromPlan(p);
  if (!last) return false;
  lastPatch = last;
  // A full storage keeps the older value, which would outrank memory.
  lastWriteFailed = !writeJSON(LAST_KEY, last);
  if (lastWriteFailed) writeStr(LAST_KEY, null);
  return true;
}

export function sendTakes(p) {
  if (p.protect) {
    const sent = sendProtect(p);
    if (sent) noteSent(p);
    return sent;
  }
  // A take with tie routes sends itself (tieflow.js).
  if (p.send) {
    const sent = p.send();
    if (sent) noteSent(p);
    return sent;
  }
  const take = { verb: p.verb, byId: new Map(), results: [] };
  const items = [];
  for (const it of [...p.items, ...(p.extra?.on ? p.extra.items : [])]) {
    for (const g of it.groups) {
      const id = ++takeSeq;
      const msg = { id, src: g.src.n, dst: it.dst.n, levels: g.levels };
      // The default router's UID too, so a reorder of the routers cannot move the route (blank only before a hello).
      const uid = routerOfItem(it.dst);
      if (uid) msg.router = uid;
      if (it.undo) msg.undo = it.undo.id;
      if (it.putBack) msg.putBack = true;
      if (it.retry) msg.retry = it.retry.id;
      items.push(msg);
      take.byId.set(id, { dst: it.dst, g });
    }
  }
  const out = { t: 'take', items };
  if (p.verb === 'preset' && p.preset) Object.assign(out, { preset: p.preset, presetId: p.presetId });
  if (!wsSend(out)) {
    showResult('error', 'Not sent', `${LINK_DOWN} Try again.`, null, 'fixNotSent');
    return false;
  }
  for (const id of take.byId.keys()) takes.set(id, take);
  noteSent(p);
  // The Grid popup drops its staged routes only once they went out.
  p.onSent?.();
  noteLast(p);
  const list = [...take.byId.values()];
  const dsts = countEnds(list.map((t) => t.dst));
  const text =
    dsts > 1 && countEnds(list.map((t) => t.g.src)) === 1
      ? `${list[0].g.src.label} → ${dsts} destinations (${levelsPhrase(list[0].g.levels, routerOfItem(list[0].dst))})`
      : capped(list.map((t) => routeText(t)));
  showResult('info', VERBS[p.verb].busy, text);
  return true;
}

// The signed-in user's own Rights (`myRights`, never in the hello). Null means nothing is greyed out;
// the server refuses a take outside them whatever this page thinks.
export const applyMyRights = (r) => {
  S.myRights = r || null;
  emit('myRights');
};
// rightsRouter: the UID that a Rights check compares for a route end; Rights store the first router's UID too.
export const rightsRouter = routerOfItem;
export const rightsOff = (kind, end) => !allowed(S.myRights, kind, end.n, rightsRouter(end));
// editorrights.js owns the message on every page, so the Palette reads the same Rights.
onMyRights(applyMyRights);

onMsg('takeResult', takeResult);
// The socket closed before the answer. The server still runs the take. Also for a tieTake (tieflow.js).
export const takeAnswerLost = () => showResult('warn', 'Connection lost', 'Take sent, Result unknown. Check History.');
on('wsclose', () => {
  if (!takes.size) return;
  takes.clear();
  takeAnswerLost();
});
