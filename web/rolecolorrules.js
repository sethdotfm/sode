// Role colors: one Sode-wide color each for Source, Destination, Preset and Take (Settings > Look and feel > Role
// colors). Pure, Node-tested. rolecolors.js puts the result on <html>; sodecolors.css maps it onto the kit's tokens.

import { inkFor } from './levels.js';
import { isHex } from './hexcolor.js';

// kind: the name in the --sode-<kind>-* properties and the data-sode-<kind> mark; key: the config key.
export const ROLE_KINDS = Object.freeze([
  { kind: 'source', key: 'sourceColor' },
  { kind: 'destination', key: 'destinationColor' },
  { kind: 'preset', key: 'presetColor' },
  { kind: 'take', key: 'takeColor' },
]);

const rgb = (hex) => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16));
const lum = (hex) => {
  const [r, g, b] = rgb(hex).map((v) => (v / 255 <= 0.04045 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4));
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
};

// The WCAG 2 contrast ratio of two #rrggbb colors.
export function contrastRatio(a, b) {
  const [hi, lo] = [lum(a), lum(b)].sort((x, y) => y - x);
  return (hi + 0.05) / (lo + 0.05);
}

const full = (ink) => (ink === '#fff' ? '#ffffff' : '#000000');
// The level swatches' ink (levels.js inkFor, APCA), unless it reads under 4.5:1 there: then the other one, which
// always reads at 4.5:1 or more.
export function inkOn(hex) {
  const ink = inkFor(hex);
  if (contrastRatio(full(ink), hex) >= 4.5) return ink;
  return ink === '#fff' ? '#000' : '#fff';
}

// part of b mixed into a, in sRGB, as #rrggbb.
const mix = (a, b, part) =>
  '#' +
  rgb(a)
    .map((v, i) => Math.round(v + (rgb(b)[i] - v) * part))
    .map((v) => v.toString(16).padStart(2, '0'))
    .join('');

// {<kind>: {c, hover, ink}} for each set color; a blank or bad value keeps the kit's look, so it is not there. The
// hover shade moves away from the ink, so the ink reads at least as well on it.
export function roleColorVars(cfg) {
  const out = {};
  for (const { kind, key } of ROLE_KINDS) {
    const c = String(cfg?.[key] || '').toLowerCase();
    if (!isHex(c)) continue;
    const ink = inkOn(c);
    out[kind] = { c, hover: mix(c, ink === '#fff' ? '#000000' : '#ffffff', 0.15), ink };
  }
  return out;
}
