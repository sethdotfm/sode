// The panel editor when the stored panel changed after the editor read it (a save of another user, a Push). It says
// what each side changed, by part, and which edits stay on the new copy. Pure.
import { edgeKey, sorted } from './editorrules.js';
import { createGrid, saved } from './gridmodel.js';
import { pagesOf } from './panelpages.js';
import { isGridPanel } from './gridpaneledges.js';
import { tiesKey } from './paneltierules.js';

export const CHANGED = 'This panel changed elsewhere. Not saved.';
export const CHANGED_NOTE = 'This panel changed elsewhere. A save keeps both changes, or asks you first.';
export const BOTH_KEPT = 'This panel changed elsewhere. Both changes are saved.';

// The parts of a panel, in the order the dialog names them, and the sidebar fields of each. What acts, clientRights
// and hideFromDirectory do depends on each other, so they are one part.
const PARTS = {
  name: { word: 'Name', fields: [] },
  layout: { word: 'Pages and cells', fields: [] },
  sources: { word: 'Sources', fields: ['sources'] },
  destinations: { word: 'Destinations', fields: ['destinations'] },
  settings: { word: 'Settings', fields: ['settings'] },
  access: { word: 'Authentication mode', fields: ['acts', 'clientRights', 'hideFromDirectory'] },
  slug: { word: 'Short name', fields: ['slug'] },
  tieLines: { word: 'Tie lines', fields: ['tieLines'] },
};

// The server fills the router's name of a source or destination at each save, so the name is not an edit.
const cellKey = (c) => {
  const out = sorted(c);
  if (c.kind === 'source' || c.kind === 'destination') delete out.name;
  return out;
};
const cellsKey = (rows, cols, cells) => saved(createGrid({ rows, cols, cells })).cells.map(cellKey);

const keysOf = ({ name, rows, cols, pages, fields: f }) => {
  const grid = isGridPanel(f);
  const j = JSON.stringify;
  return {
    name: name.trim(),
    layout: grid ? '' : j([rows, cols, pages.map((p) => [p.id, p.name || '', p.enabled !== false, p.defaultArt !== false, cellsKey(rows, cols, p.cells)])]),
    sources: grid ? j(edgeKey(f.sources)) : '',
    destinations: grid ? j(edgeKey(f.destinations)) : '',
    settings: j(sorted(f.settings || {})),
    access: j([f.acts || 'session', f.clientRights ? sorted(f.clientRights) : null, !!f.hideFromDirectory]),
    slug: f.slug || '',
    tieLines: tiesKey(f.tieLines),
  };
};
const stored = (p) => ({ name: p.name, rows: p.rows, cols: p.cols, pages: pagesOf(p), fields: p });

// was is the copy the editor read and fresh the copy stored now. now is the editor as it stands: { name, rows, cols,
// pages, edits }. mine and theirs are the parts that each side changed, and both the parts where the two differ. A part
// that both sides changed to the same value is not mine.
export function compareCopies(was, fresh, now) {
  const base = keysOf(stored(was));
  const news = keysOf(stored(fresh));
  const edits = Object.fromEntries(Object.entries(now.edits).filter(([, v]) => v !== undefined));
  const here = keysOf({ ...now, fields: { ...was, ...edits } });
  const parts = Object.keys(PARTS);
  const mine = new Set(parts.filter((k) => here[k] !== base[k] && here[k] !== news[k]));
  const theirs = new Set(parts.filter((k) => news[k] !== base[k]));
  return { mine, theirs, both: parts.filter((k) => mine.has(k) && theirs.has(k)) };
}

// The sidebar edits that stay on the new copy. Only a field with an edit goes, since each field here counts as an edit.
// The one exception is a change of acts: it takes the Rights that the user saw with it.
export function editsOn(mine, was, edits) {
  const out = {};
  for (const [k, { fields }] of Object.entries(PARTS)) {
    if (!mine.has(k)) continue;
    for (const f of fields) if (edits[f] !== undefined) out[f] = edits[f];
    if (k === 'access' && out.acts !== undefined && was.clientRights) out.clientRights ??= was.clientRights;
  }
  return out;
}

export const partWords = (parts) => parts.map((k) => PARTS[k].word).join(', ');
