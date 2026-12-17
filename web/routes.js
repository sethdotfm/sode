// Routing views: who feeds a destination and what a source feeds.

import { el, routerData, routerOfItem, tallyText, endSrcLabel, viaByRouter, setTip } from './core.js';
import { protectNodes } from './protects.js';
import { levelBar, allLevels } from './levelview.js';
import { viaGroups, originText, fedThrough } from './viarules.js';
import { viaMark, pieRows } from './viaview.js';

// src null = unknown, -1 = nothing. `via`: the Via row of these levels when a tie line feeds src (viarules.js), else
// null. Levels with one source and two chains are two groups. uid: the router (routerData); blank is the first router.
export function bySource(dst, levels, uid = '') {
  const rd = routerData(uid);
  const t = rd.tally.get(dst) || new Map();
  const v = rd.via.get(dst);
  return viaGroups(
    levels,
    (u) => (t.has(u) ? t.get(u) : null),
    (u) => v?.get(u),
  );
}

export function fedBy(src, levels, uid = '') {
  const fed = [];
  for (const [d, t] of routerData(uid).tally) {
    if (levels.some((u) => t.get(u) === src)) fed.push(d);
  }
  return fed.sort((a, b) => a - b);
}

// fedThroughTies: what source item src feeds through tie lines, on every router: [{ router, dst, levels, row }]
// (viarules.js). router is the router's UID.
export const fedThroughTies = (src) => fedThrough({ router: routerOfItem(src), n: src.n }, viaByRouter());

// Button when onPick is given and src is routed (>= 0; null unknown, -1 nothing), else plain text.
export const srcEnd = (src, text, onPick) =>
  onPick && src != null && src >= 0 ? pickEnd('src', text, 'Use as source', () => onPick(src)) : endShow('src', text);

// viaRow: a source that tie lines feed, as its origin and the Via mark: "A.1 CAM 1 Via TIE 3". onPick(n, uid) picks
// the origin. A mixed chain adds its level pie under it.
export function viaRow(levels, via, onPick = null, uid = '') {
  const end = (o, text) => srcEnd(o ? o.n : null, text, o && onPick ? () => onPick(o.n, routerOfItem(o)) : null);
  const text = originText(via, endSrcLabel);
  return [el('div', 'sode__route', levelBar(levels, uid), ...(text ? [end(via.origin, text)] : []), viaMark(via)), ...pieRows(via, end)];
}

// uid: the router of the levels (routerData); blank is the first router.
export const srcRow = (levels, srcText, src = null, onPick = null, uid = '') => el('div', 'sode__route', levelBar(levels, uid), srcEnd(src, srcText, onPick));

export function routeRow(levels, srcText, dstText, uid = '') {
  return el('div', 'sode__route', levelBar(levels, uid), endShow('src', srcText), el('span', 'sode__arrow', '→'), endShow('dst', dstText));
}

// The ends of a route (base.css .sode__end), as the kit shows routing. An end that a press uses is the kit's crosspoint
// button of its role (bl-xpt). An end that only shows is the kit's static chip with no role: the arrow and the order
// tell source from destination. The kit puts its role bar only on a row, a panel or a field, never on a chip.
const XPT = { src: 'bl-xpt--source', dst: 'bl-xpt--dest' };
export const endShow = (side, ...kids) => el('span', `bl-chip bl-chip--static sode__end sode__end--${side}`, ...kids);
// The label goes in the kit's bl-truncate, so a long name ends in an ellipsis inside the button.
export const endButton = (side, ...kids) =>
  el('button', `bl-btn bl-xpt ${XPT[side]} sode__end sode__end--${side} sode__end--pick`, el('span', 'bl-truncate', ...kids));

export function pickEnd(side, text, title, onPick) {
  const b = endButton(side, text);
  b.type = 'button';
  b.tabIndex = -1;
  setTip(b, title);
  b.addEventListener('mousedown', (e) => e.preventDefault());
  b.addEventListener('click', onPick);
  return b;
}

// confirm: the route view of one destination with no source offers Protect or Free Protect through it. onPick gets the
// source number and the router of dst.
export function currentlyNodes(dst, onPick, confirm = null) {
  const uid = routerOfItem(dst);
  const all = allLevels(uid);
  const pick = onPick && ((s) => onPick(s, uid));
  const rows = bySource(dst.n, all, uid).flatMap((r) =>
    r.via ? viaRow(r.levels, r.via, onPick, uid) : [srcRow(r.levels, tallyText(r.src, uid), r.src, pick, uid)],
  );
  return [el('div', 'bl-label sode__label', `Currently on ${dst.label}`), ...rows, ...protectNodes(dst, confirm)];
}
