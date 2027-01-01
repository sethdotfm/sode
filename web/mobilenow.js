// What a destination has now, over the phone's composer: the source first, on one line when all levels agree. And the line
// over Take, which says before the press why the take stops (docs/agents/web-layout.md, Phone main page).
import { el, S, routerOfItem, tallyText, endSrcLabel } from './core.js';
import { allLevels, levelsPhrase } from './levelview.js';
import { bySource, endShow, isDown, prefixOf, downNote, lastKnown } from './routes.js';
import { originText, viaText } from './viarules.js';
import { viaMark } from './viaview.js';
import { planBlocked } from './plans.js';
import { protectState, holdBadge, protectButton } from './protects.js';
import { holdShort, refusedGroups } from './protectrules.js';
import { nowRows, nowLine, goStop } from './mobilenowrules.js';

export const levelWords = (levels, uid) => (levels.length === allLevels(uid).length ? 'all levels' : levelsPhrase(levels, uid));

const groupsOf = (dst) => bySource(dst.n, allLevels(routerOfItem(dst)), routerOfItem(dst));

function sourceRow(g, uid) {
  const text = g.via ? originText(g.via, endSrcLabel) : tallyText(g.src, uid);
  return el(
    'div',
    'sode-m__now-row',
    text ? endShow('src', text) : null,
    g.via ? viaMark(g.via) : null,
    el('span', 'bl-text-muted sode-m__now-levels', levelWords(g.levels, uid)),
  );
}

// more: the other picked destinations. confirm: opens the Confirm of a Protect or a Free Protect; none offers neither.
// open, onToggle: all sources of a destination with many.
export function nowCard(dst, { more = 0, confirm = null, open = false, onToggle } = {}) {
  const uid = routerOfItem(dst);
  const { rows, more: hidden } = nowRows(groupsOf(dst), open);
  const [first, ...rest] = rows;
  const head = el(
    'div',
    'sode-m__now-head',
    el(
      'span',
      'bl-label sode__label sode-m__now-dst',
      el('span', null, 'Currently on '),
      el('span', 'sode-m__now-name', `${dst.label}${more ? ` (+${more} more)` : ''}${first ? ': ' : ''}`),
    ),
    // The match list can cover the rows under the heading, so the heading holds the source.
    first && sourceRow(first, uid),
    lastKnown(uid),
    confirm && protectButton(dst, confirm, 'bl-btn sode-m__now-protect'),
  );
  const out = el('div', 'sode-m__now-card', head, ...rest.map((g) => sourceRow(g, uid)));
  if (hidden || (open && rows.length > nowRows(rows, false).rows.length)) {
    const b = el('button', 'bl-btn bl-btn--ghost bl-btn--sm', hidden ? `and ${hidden} more sources` : 'Show less');
    b.type = 'button';
    b.setAttribute('aria-expanded', String(!hidden));
    b.addEventListener('pointerdown', (e) => e.preventDefault());
    b.addEventListener('click', onToggle);
    out.append(b);
  }
  for (const h of protectState(dst.n, uid).holds)
    out.append(el('div', 'sode-m__now-row', holdBadge(h), el('span', 'bl-text-muted sode-m__now-levels', levelWords(h.levels, uid))));
  out.append(...[downNote(uid)].filter(Boolean));
  return out;
}

export function nowWords(dst) {
  const uid = routerOfItem(dst);
  return nowLine(groupsOf(dst).map((g) => ({ text: g.via ? viaText(g.via, endSrcLabel) : tallyText(g.src, uid), levels: levelWords(g.levels, uid) })));
}

// One source and no protect: the line over Take says it all.
export const plainNow = (dst) => groupsOf(dst).length === 1 && !protectState(dst.n, routerOfItem(dst)).holds.length;

// The rules of the Confirm (planBlocked): a route with one protected level is left out on all its levels. This only says it
// first. The server decides.
export function stopOf(plan) {
  const { block, prot } = planBlocked(plan);
  const uids = [...new Set(plan.items.map((i) => routerOfItem(i.dst)))];
  const out = plan.items.filter((i) => i.groups.length && refusedGroups(i.groups, prot.get(i)).length);
  const text = block ? block.text[0].toUpperCase() + block.text.slice(1) : '';
  const stop = goStop({
    title: text,
    server: !!S.ws && S.wsState === 'up',
    down: uids.filter(isDown).map(prefixOf),
    holds: out.map((i) => ({ label: i.dst.label, text: prot.get(i).holds.map(holdShort).join(', ') })),
    total: plan.items.length,
  });
  return { ...stop, prot, topic: stop.off ? block?.topic || '' : '' };
}
