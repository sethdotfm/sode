// A Grid panel's take confirm. It is the main page's churning-letter confirm (keyconfirm.js) over the #confirm markup
// in panel.html. A take asks "Take 2 routes?" over the preview table (preview.js) that every take Confirm shows, in
// destination number order.
// An Undo asks as Home's Confirm (planSummary in plans.js) and shows the same table. Levels and labels come from the adapter's GET /tally,
// since the panel page reads no levels from the hello. Its lockout and Enter come from the panel read. The socket's hello fills
// S.cfg late, or never when the socket is blocked.
import { el, S, labelNode } from './core.js';
import { bigScroll, SCROLLERS } from './bigscroll.js';
import { strong, takeQuestion, keySentence } from './confirmtext.js';
import { previewNodes, levelSwatches } from './preview.js';
import { nowRows as previewNow } from './previewrules.js';
import { keyConfirm } from './keyconfirm.js';
import { levelTextOf } from './levels.js';

// An end as Home's Confirm shows it: number and name, or the plain name for an end with no label item.
const endText = (label, name) => (label ? labelNode(label) : name);
const routesText = (n) => (n === 1 ? '1 staged route' : `${n} staged routes`);

// Every route of an open Confirm can stop applying, or the tie lines were planned for other routes (livePlan).
const stopText = (plan) => (plan.moved ? 'The staged routes changed. Press Esc, then Take again.' : 'Nothing to take: no staged route applies now.');
export const gridStopped = (plan) => !plan.replace && (!plan.items.length || !!plan.moved);

const routeCount = (n) => (n === 1 ? '1 route' : `${n} routes`);

// A take as the preview table wants it (preview.js), as the main page's takePreview (plans.js) gives it. A plan made
// without the tally has no Currently.
export function gridPreview(plan) {
  const routes = plan.items.map((item) => ({
    key: item.dst,
    dstShow: endText(item.dstLabel, item.dstName),
    will: item.groups.map((g) => ({ id: g.src, levels: g.levels, show: endText(g.srcLabel, g.srcName) })),
    now: previewNow(
      item.now,
      (r) => r.src,
      (r) => endText(r.srcLabel, r.srcName),
    ),
  }));
  // A left-out part (leftOutPart, gridpanelrights.js) names its destination; a plan with warnings only has no part.
  const out = plan.out
    ? plan.out.map((o) => ({ key: o.dst, dstShow: endText(o.dstLabel, o.dstName), levels: o.levels, reason: o.reason }))
    : (plan.warnings || []).map((reason) => ({ reason }));
  return { routes, out };
}

// The preview's swatches of the levels in on, from the tally's levels.
const gridSwatches = (tally, on) =>
  levelSwatches(
    tally.levels.filter((l) => on.includes(l.level)),
    `Levels ${levelTextOf(on, tally.levels, tally.levelNumbering)}`,
  );

// A route is one destination, so the question counts what the preview's head line counts.
export const takeTitle = (plan) => `Take ${routeCount(plan.items.length)}?`;

const gridWords = (tally, levels) => `${levels.length === 1 ? 'Level' : 'Levels'} ${levelTextOf(levels, tally.levels, tally.levelNumbering)}`;

// A take: "Take 2 routes?", then the preview table.
function takeRows(tally, plan) {
  const draw = {
    bar: (levels) => gridSwatches(tally, levels),
    words: (levels) => gridWords(tally, levels),
  };
  return [el('div', null, takeTitle(plan)), ...previewNodes(gridPreview(plan), draw)];
}

// plan is planOf (gridpanelplan.js); tally() is the last GET /tally answer. A plan with verb 'undo' is this instance's
// Undo; with replace set too, it only asks to drop that many staged routes for the Undo.
export function gridSummary(plan, tally) {
  if (plan.replace) return [el('div', null, 'Drop ', strong(routesText(plan.replace)), " and stage this panel's Undo?")];
  if (gridStopped(plan)) return [el('div', null, stopText(plan)), ...takeRows(tally, plan).slice(1)];
  const label = (lbl, name) => lbl || { num: '', name };
  const srcs = new Map();
  for (const g of plan.items.flatMap((i) => i.groups)) if (!srcs.has(g.src)) srcs.set(g.src, label(g.srcLabel, g.srcName));
  // As Home's Confirm asks: "Take Source 13 CAM 1 to 4 destinations: 61 MV 1 PIP 1, ...?". An Undo asks as Home's Retry.
  const question = takeQuestion(
    plan.verb === 'undo' ? 'undo the take of' : 'take',
    [...srcs.values()],
    plan.items.map((i) => label(i.dstLabel, i.dstName)),
  );
  const left = plan.verb === 'undo' ? [el('div', null, "Undo of this instance's last take.")] : [];
  // A take across routers names its Reserved tie lines and the Affected destinations (docs/tielines-design.md, Panels).
  if (plan.also?.length) left.push(el('div', 'sode__plan-also', el('div', 'bl-label sode__label', 'Tie lines'), ...plan.also.map((l) => el('div', null, l))));
  if (plan.verb !== 'undo') return [...left, ...takeRows(tally, plan)];
  return [...left, question, ...takeRows(tally, plan).slice(1)];
}

// onTake(plan) sends; onClose(plan) is a cancel. live(plan) reads an open plan again (livePlan, gridpanelplan.js). settings() is the panel read's confirm, or null before a read.
export function gridConfirm({ tally, settings, live, onTake, onClose }) {
  const cfg = () => {
    const c = settings();
    return c ? { confirmLockoutMs: c.lockoutMs, confirmEnter: c.enter } : S.cfg;
  };
  // A panel page runs no bigScrollAll (panelpage.js), so the preview's table gets its big scroll bar here, as SCROLLERS
  // gives it. The last one stops first, so a closed Confirm holds no observer.
  let bar = null;
  const [sel, axis, size] = SCROLLERS.find(([s]) => s === '.sode-preview__scroll');
  return keyConfirm({
    cfg,
    verb: (plan) => plan.verb,
    count: (plan) => (plan.replace ? 0 : plan.items.length),
    now: live,
    polled: true,
    routes: (plan) => (plan.replace ? [] : gridPreview(plan).routes),
    words: (levels) => gridWords(tally(), levels),
    stopped: gridStopped,
    summary: (plan) => gridSummary(plan, tally()),
    onOpen(body) {
      bar?.stop();
      const scroller = body.querySelector(sel);
      bar = scroller ? bigScroll(scroller, axis, size) : null;
    },
    // As on the main page (desktop.js): Enter also confirms when the setting says so.
    enter: () => !!cfg()?.confirmEnter,
    refocus: true,
    prompt: (key, plan) => keySentence(key, plan.verb, cfg()?.confirmEnter),
    onTake: (plan) => onTake(plan),
    onClose: (plan) => onClose(plan),
  });
}
