// Says when a color that a person picks (Role colors, the Cell tab's Color) looks like a status. The pickers warn and never
// refuse. Pure, Node-tested. hexes are the kit's own, both themes (test/statuscolor.test.mjs keeps them in step). Blue is
// not here: it is the kit's selection, and Sode shows no status in it.
import { isHex } from './hexcolor.js';

export const STATUS_HUES = [
  { hue: 'red', says: 'a failure', hexes: ['#8c1d18', '#ff7b7f', '#ef3b3b', '#ff5257'] },
  { hue: 'yellow', says: 'Take, and what waits for it', hexes: ['#7e5e01', '#facc15'] },
  { hue: 'green', says: 'the current source', hexes: ['#11643b', '#5ccf8f', '#22c55e', '#1e9e50'] },
  { hue: 'orange', says: 'a staged route', hexes: ['#c2410c', '#e8673c'] },
  { hue: 'royal', says: 'an override', hexes: ['#1d4ed8', '#7ea2ff', '#3b6ff6', '#6f95ff'] },
  { hue: 'purple', says: 'no data', hexes: ['#6d28b8', '#c59bff', '#a855f7', '#b57bff'] },
];

const MIN_CHROMA = 0.07; // under it a color reads as a gray or a pale tint, as the kit's own role colors do
const NEAR = 16; // degrees of hue

// OKLCh: the chroma and the hue in degrees.
function chromaHue(hex) {
  const [r, g, b] = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255).map((v) => (v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4));
  const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
  const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
  const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);
  const x = 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s;
  const y = 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s;
  return { c: Math.hypot(x, y), h: (Math.atan2(y, x) * 180) / Math.PI };
}

const apart = (a, b) => Math.abs(((a - b + 540) % 360) - 180);

// '' or the warning. kind 'take' is the Take color, which is allowed to look like Take.
export function statusWarning(hex, kind = '') {
  if (!isHex(hex)) return '';
  const { c, h } = chromaHue(hex);
  if (c < MIN_CHROMA) return '';
  const [near] = STATUS_HUES.map((s) => ({ s, d: Math.min(...s.hexes.map((x) => apart(chromaHue(x).h, h))) })).sort((a, b) => a.d - b.d);
  if (near.d > NEAR || (kind === 'take' && near.s.hue === 'yellow')) return '';
  return `This color looks like ${near.s.says}.`;
}
