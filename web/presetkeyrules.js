// Preset key rules (GLOSSARY.md, Preset key): pure, so Node tests load them (keys.js imports nothing). A map links keys 1 to 9 to presets, as a
// list of { key, preset }. preset is the preset's Palette row key, preset:<scope>:<id>. Everyone's map is
// cfg.presetKeys, Me is Profile.presetKeys and This browser's is localStorage sode-preset-keys. The server checks the
// same things (internal/config/presetkeys.go); web/test/presetkey_cases.json holds the cases that both read.

import { isMacPlatform } from './keys.js';

// Keep in step with MaxPresetKeys in internal/config/presetkeys.go.
export const PRESET_KEYS_MAX = 9;

// The scope words that each owner's map can name.
const SCOPES = { global: ['global'], user: ['global', 'user'], local: ['global', 'user', 'local'] };

export const presetRef = (scope, id) => `preset:${scope}:${id}`;

// { scope, id } of a reference, or null when it names no preset.
export function refScope(ref) {
  const m = /^preset:([a-z]+):(.+)$/.exec(typeof ref === 'string' ? ref : '');
  return m && SCOPES[m[1]] ? { scope: m[1], id: m[2] } : null;
}

const byKey = (a, b) => a.key - b.key;

// A stored map, as Sode can use it: whole keys 1 to 9, the first entry on a key, in key order.
export function cleanPresetKeys(list) {
  const out = [];
  for (const k of Array.isArray(list) ? list : []) {
    const preset = typeof k?.preset === 'string' ? k.preset.trim() : '';
    if (!Number.isInteger(k?.key) || k.key < 1 || k.key > PRESET_KEYS_MAX || !refScope(preset)) continue;
    if (!out.some((x) => x.key === k.key)) out.push({ key: k.key, preset });
  }
  return out.sort(byKey);
}

// Why Sode refuses owner's map, or ''. The same words as the server. owner: global, user or local.
export function presetKeysProblem(owner, list) {
  if (list.length > PRESET_KEYS_MAX) return `at most ${PRESET_KEYS_MAX} preset keys`;
  const seen = new Set();
  for (const k of list) {
    if (!Number.isInteger(k.key) || k.key < 1 || k.key > PRESET_KEYS_MAX) return `a preset key is a number from 1 to ${PRESET_KEYS_MAX}`;
    if (seen.has(k.key)) return `key ${k.key} has two presets`;
    seen.add(k.key);
    const r = refScope(k.preset);
    if (!r) return 'a preset key needs a preset';
    if (!SCOPES[owner].includes(r.scope))
      return owner === 'global' ? "Everyone's keys can name only Everyone's presets" : "Me keys cannot name This browser's presets";
  }
  return '';
}

// The preset of each key, [0] for key 1, or '' for none. own is the person's own map (Me when signed in, else This
// browser) and wins per key. live(ref): its preset is there and in the person's Rights. An entry that does not
// resolve does not hide Everyone's.
export function resolveKeys(own, everyone, live) {
  const out = Array(PRESET_KEYS_MAX).fill('');
  for (const m of [everyone, own]) {
    for (const k of m || []) if (k.key >= 1 && k.key <= PRESET_KEYS_MAX && live(k.preset)) out[k.key - 1] = k.preset;
  }
  return out;
}

// A new preset takes the lowest key free in resolved, in the map of the scope it is saved to (list). A key is not
// free while list holds a preset there that exists (exists(ref)), also one outside the Rights. A preset that has a
// key in list keeps it; with no free key it gets none.
export function withNewKey(list, resolved, exists, ref) {
  if (list.some((k) => k.preset === ref)) return list;
  for (let n = 1; n <= PRESET_KEYS_MAX; n++) {
    const at = list.find((k) => k.key === n);
    if (resolved[n - 1] || (at && exists(at.preset))) continue;
    return [...list.filter((k) => k.key !== n), { key: n, preset: ref }].sort(byKey);
  }
  return list;
}

// A preset moved from one scope to another (from and to are its references). The own map's entries on it follow it.
// Everyone's keys on it go into the own map, unless the own map holds a preset that exists on that key. No other key
// changes.
export function followMove(own, everyone, exists, from, to) {
  const out = own.map((k) => (k.preset === from ? { ...k, preset: to } : k));
  for (const e of everyone) {
    if (e.preset !== from) continue;
    const at = out.findIndex((k) => k.key === e.key);
    if (at < 0) out.push({ key: e.key, preset: to });
    else if (out[at].preset !== to && !exists(out[at].preset)) out[at] = { ...out[at], preset: to };
  }
  return out.sort(byKey);
}

// A delete takes away the entries on the preset. No other key moves.
export const dropKeys = (list, ref) => list.filter((k) => k.preset !== ref);

// The chip of each key on the strip, [0] for key 1, or null for none: { key, preset, state }. state 'ok' is a preset
// that resolves (resolveKeys). Where no entry resolves, an entry outside the Rights (exists, not live) shows as
// 'noAccess'. The person's own comes first, else Everyone's. An entry whose preset is gone shows nothing.
export function stripKeys(own, everyone, live, exists) {
  const ok = resolveKeys(own, everyone, live);
  const at = (m, n) => (m || []).find((k) => k.key === n && exists(k.preset))?.preset || '';
  return ok.map((ref, i) => {
    const key = i + 1;
    if (ref) return { key, preset: ref, state: 'ok' };
    const locked = at(own, key) || at(everyone, key);
    return locked ? { key, preset: locked, state: 'noAccess' } : null;
  });
}

// The key of a preset in a map, or 0 for none.
export const keyOf = (list, ref) => list.find((k) => k.preset === ref)?.key || 0;

// The other preset on key in a map, which loses the key when ref takes it, or ''.
export const keyHolder = (list, key, ref) => list.find((k) => k.key === key && k.preset !== ref)?.preset || '';

// A key picked for a preset (the Key field): the preset has that key only, and the preset that had the key has none.
// Key 0 is None. No other entry changes.
export function setKey(list, ref, key) {
  const out = list.filter((k) => k.preset !== ref && k.key !== key);
  if (key) out.push({ key, preset: ref });
  return out.sort(byKey);
}

// Alt+1 to 9 (Option on a Mac), with Shift to fill the boxes: { key, fill, prevent } for chord (keys.js chord), else
// null. filled(n): key n has a chip. A Mac prevents only a key with a chip, so Option+digit on an empty key types its
// character. Windows and Linux prevent each one, since Firefox switches tabs on Alt+digit.
export function altDigit(chord, { isMac = isMacPlatform(), filled }) {
  const m = /^alt\+(shift\+)?([1-9])$/.exec(chord);
  if (!m) return null;
  const key = +m[2];
  return { key, fill: !!m[1], prevent: !isMac || filled(key) };
}
