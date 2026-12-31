// Routing views: who feeds a destination and what a source feeds.

import { el, S, routerData, routerOfItem, tallyText, endSrcLabel, viaByRouter, setTip, icon } from './core.js';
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

// uid: the router of the levels (routerData); blank is the first router. bar(levels, uid) draws the level grid.
export const srcRow = (levels, srcText, src = null, onPick = null, uid = '', bar = levelBar) =>
  el('div', 'sode__route', bar(levels, uid), srcEnd(src, srcText, onPick));

export function routeRow(levels, srcText, dstText, uid = '') {
  return el('div', 'sode__route', levelBar(levels, uid), endShow('src', srcText), el('span', 'sode__arrow', '→'), endShow('dst', dstText));
}

// The ends of a route: the Sode chip of its role (sodeparts.css), a role bar and no fill (O3). An end that a press uses
// is also the kit's button, for its hover and focus. The label goes in bl-truncate, so a long name ends in an ellipsis.
const CHIP = { src: 'sode-chip--src', dst: 'sode-chip--dst' };
export const endShow = (side, ...kids) => el('span', `sode-chip ${CHIP[side]} sode__end sode__end--${side}`, el('span', 'bl-truncate', ...kids));
export const endButton = (side, ...kids) =>
  el('button', `bl-btn sode-chip ${CHIP[side]} sode__end sode__end--${side} sode__end--pick`, el('span', 'bl-truncate', ...kids));

export function pickEnd(side, text, title, onPick) {
  const b = endButton(side, text);
  b.type = 'button';
  b.tabIndex = -1;
  setTip(b, title);
  b.addEventListener('mousedown', (e) => e.preventDefault());
  b.addEventListener('click', onPick);
  return b;
}

export const isDown = (uid) => routerData(uid).link !== 'up';
export const prefixOf = (uid) => (S.routers.length > 1 ? routerData(uid).prefix : '');
// The words of a destination whose router is down, or null. What Sode shows for it is the last answer of the router.
export const downNote = (uid) =>
  isDown(uid) ? el('div', 'bl-text-strong', `${prefixOf(uid) ? `Router ${prefixOf(uid)}` : 'The router'} is down. You cannot patch it now.`) : null;

// The badge of a heading whose routes are the last ones that the page read: the Server link or that router is down.
export const lastKnown = (uid) => (S.wsState !== 'up' || isDown(uid) ? el('span', 'bl-badge', 'Last known') : null);

// The heading of the routes under a patch box. up points at the box that the routes feed.
export function underHead(text, up, uid) {
  const arrow = icon(up ? 'arrow-up' : 'arrow-down', false);
  arrow.classList.add('sode__down-arrow');
  return el('div', 'sode__under-head', arrow, el('span', 'bl-label sode__label', text), lastKnown(uid));
}

// "Currently on 2 destinations": the heading of what a source feeds, on the desktop and on the phone.
export const onWords = (n) => (n ? `Currently on ${n} ${n === 1 ? 'destination' : 'destinations'}` : 'Currently on no destination');

// confirm: the route view of one destination with no source offers Protect or Free Protect through it. onPick gets the
// source number and the router of dst.
export function currentlyNodes(dst, onPick, confirm = null) {
  const uid = routerOfItem(dst);
  const all = allLevels(uid);
  const pick = onPick && ((s) => onPick(s, uid));
  const rows = bySource(dst.n, all, uid).flatMap((r) =>
    r.via ? viaRow(r.levels, r.via, onPick, uid) : [srcRow(r.levels, tallyText(r.src, uid), r.src, pick, uid)],
  );
  // A hold is first: a lock stops the take, so it must not be under a long list. The offer of a Protect is last.
  const nodes = protectNodes(dst, confirm);
  const isHold = (n) => n.classList.contains('sode__hold');
  return [
    underHead(`Currently on ${dst.label}`, true, uid),
    ...[downNote(uid)].filter(Boolean),
    ...nodes.filter(isHold),
    ...rows,
    ...nodes.filter((n) => !isHold(n)),
  ];
}
