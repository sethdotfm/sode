// Pure rules for the Settings form (Node-tested).
import { parseFilter, routerTermsProblem } from './filter.js';

// entries come from the form's own inputs, not the built config. A blank Auto-lock time means 0 (never).
export function intProblem(entries) {
  for (const e of entries) {
    if (e.type !== 'int') continue;
    const v = String(e.value ?? '').trim();
    if (v === '' && e.key === 'autoLockMinutes') continue;
    if (v === '' || !Number.isInteger(Number(v))) return e;
  }
  return null;
}

// Go sends a zero time ("0001-…") for "never".
const realTime = (iso) => !!iso && new Date(iso).getFullYear() > 2000;

// The Router names time: a finished read wins over the saved names table (savedAt).
export function namesTimeText({ at, savedAt }, fmt) {
  if (realTime(at)) return `Last re-read ${fmt(at)}`;
  if (realTime(savedAt)) return `Names from ${fmt(savedAt)}`;
  return 'Not read yet';
}

// Level colors are one palette by position for every router (owner decision 7). The tip of a slot says which level of
// each router takes it, the router prefix first: "Position 1. A: 1, B: 0, C: V." routers: the hello's routers list. With
// one router the slot needs no tip.
export function positionTip(pos, routers) {
  if (routers.length < 2) return '';
  const uses = routers.map((r) => [r.prefix, (r.levels || []).find((l) => l.ui === pos)?.label]).filter(([, label]) => label !== undefined);
  if (!uses.length) return `Position ${pos}. No router has this many levels.`;
  return `Position ${pos}. ${uses.map(([p, label]) => `${p}: ${label}`).join(', ')}.`;
}

// The router select beside Hidden destinations in History, as {opts, hidden}. Blank is no router (filter.js), so with
// two or more routers the select shows and number terms need a router. With one router it stays hidden and keeps its
// value. A stored router that Sode does not have stays an option, so a save keeps it. name gives a router's shown name.
export function hiddenRouterChoice(value, routers, name) {
  const opts = [{ value: '', text: 'No router' }, ...routers.map((r) => ({ value: r.uid, text: name(r) }))];
  if (value && !routers.some((r) => r.uid === value)) opts.push({ value, text: value });
  return { opts, hidden: routers.length < 2 };
}

// Why Hidden destinations in History cannot be saved, or null. router: the problem is the router select's, not the
// text's. routers is the number of routers.
export function hiddenProblem(text, router, routers) {
  const p = parseFilter(text || '');
  if (p.error) return { text: `${p.error}.`, router: false };
  const noRouter = routerTermsProblem(text, router, routers);
  return noRouter ? { text: noRouter, router: true } : null;
}
