// A Grid panel's take confirm. It is the main page's churning-letter confirm (keyconfirm.js) over the #confirm markup
// in panel.html. A take asks "Take 2 routes?" over the preview table (preview.js) that every take Confirm shows, in
// destination number order.
// An Undo reads as Home's Confirm (planSummary in plans.js): the same question and item heads (confirmtext.js),
// numbered ends and Replacing. Levels and labels come from the adapter's GET /tally,
// since the panel page reads no levels from the hello. Its lockout and Enter come from the panel read. The socket's hello fills
// S.cfg late, or never when the socket is blocked.
import { el, S, labelNode } from './core.js';
import { bigScroll, SCROLLERS } from './bigscroll.js';
import { strong, takeQuestion, planItemHead } from './confirmtext.js';
import { previewNodes, levelSwatches } from './preview.js';
import { nowRows as previewNow } from './previewrules.js';
import { keyConfirm } from './keyconfirm.js';
import { levelSlot } from './levelbox.js';
import { levelTextOf } from './levels.js';
import { tone } from './tones.js';

// The main page's level bar (levelview.js levelBar) with the levels passed in: a fixed slot per level.
function levelBar(tally, on) {
  const levels = tally.levels;
  const set = new Set(on);
  const row = el(
    'span',
    'sode__bar',
    ...levels.map((l) => {
      const slot = levelSlot(l, set.has(l.level));
      slot.dataset.hint = `Level ${l.label}`;
      return slot;
    }),
  );
  const odd = levels.length % 2;
  if (odd) row.classList.add('sode__bar--odd');
  row.style.setProperty('--sode-bar-cols', Math.floor(levels.length / 2) + odd);
  row.setAttribute('role', 'img');
  row.setAttribute('aria-label', `Levels ${levelTextOf(on, levels, tally.levelNumbering)}`);
  return row;
}

// An end as Home's Confirm shows it: number and name, or the plain name for an end with no label item.
const endText = (label, name) => (label ? labelNode(label) : name);
// The main page's route end (routes.js endShow): the Sode chip of its role.
const end = (k, kid) => el('span', `sode-chip sode-chip--${k} sode__end sode__end--${k}`, el('span', 'bl-truncate', kid));

function routeRow(tally, g, item) {
  return el(
    'div',
    'sode__route',
    levelBar(tally, g.levels),
    end('src', endText(g.srcLabel, g.srcName)),
    el('span', 'sode__arrow', '→'),
    end('dst', endText(item.dstLabel, item.dstName)),
  );
}

// What each destination has before the take, as the main page's confirm shows it under Replacing (itemSummary in
// plans.js). A plan made without the tally has no now.
function nowRows(tally, item, boxed) {
  if (!item.now?.length) return [];
  const rows = [
    el('div', 'bl-label sode__label', 'Replacing'),
    ...item.now.map((r) => el('div', 'sode__route', levelBar(tally, r.levels), end('src', endText(r.srcLabel, r.srcName)))),
  ];
  return boxed ? [el('div', 'sode__plan-before', ...rows)] : rows;
}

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
  const n = plan.items.length;
  const label = (lbl, name) => lbl || { num: '', name };
  const srcs = new Map();
  for (const g of plan.items.flatMap((i) => i.groups)) if (!srcs.has(g.src)) srcs.set(g.src, label(g.srcLabel, g.srcName));
  // As Home's Confirm asks: "Take Source 13 CAM 1 to 4 destinations: 61 MV 1 PIP 1, ...?". An Undo asks as Home's Retry.
  const question = takeQuestion(
    plan.verb === 'undo' ? 'undo the take of' : 'take',
    [...srcs.values()],
    plan.items.map((i) => label(i.dstLabel, i.dstName)),
  );
  // As the main page's planSummary (plans.js) shows what an undo leaves out. A take lists it in the preview table.
  const left =
    plan.warnings?.length && plan.verb === 'undo'
      ? [
          el(
            'div',
            tone('warn', 'alert'),
            el('div', null, el('div', 'bl-alert__title', `${plan.warnings.length} left out`), ...plan.warnings.map((l) => el('div', null, l))),
          ),
        ]
      : [];
  if (plan.verb === 'undo') left.push(el('div', null, "Undo of this instance's last take."));
  // A take across routers names its Reserved tie lines and the Affected destinations (docs/tielines-design.md, Panels).
  if (plan.also?.length) left.push(el('div', 'sode__plan-also', el('div', 'bl-label sode__label', 'Tie lines'), ...plan.also.map((l) => el('div', null, l))));
  if (plan.verb !== 'undo') return [...left, ...takeRows(tally, plan)];
  if (n === 1) return [...left, question, ...plan.items[0].groups.map((g) => routeRow(tally, g, plan.items[0])), ...nowRows(tally, plan.items[0], false)];
  return [
    ...left,
    question,
    ...plan.items.map((item, i) =>
      el(
        'section',
        'sode-role sode-role--dst sode__plan-item',
        planItemHead(`${i + 1}/${n}`, label(item.dstLabel, item.dstName)),
        ...item.groups.map((g) => routeRow(tally, g, item)),
        ...nowRows(tally, item, true),
      ),
    ),
  ];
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
    prompt: (key, plan) => ['Press ', key, cfg()?.confirmEnter ? ' or Enter' : '', ` to ${plan?.verb === 'undo' ? 'confirm' : 'take'}. Press Esc to cancel.`],
    onTake: (plan) => onTake(plan),
    onClose: (plan) => onClose(plan),
  });
}
