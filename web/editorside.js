// The panel editor's sidebar: Cell, Panel and Access tabs beside the grid, or beside a Grid panel's Sources and
// Destinations lists (#ed-lists). It opens on Panel and switches to Cell when the selection moves to new squares or
// rows. A Grid panel's Cell tab is named Artwork. It edits the rows selected in one list; a selection in the other
// list ends it.
// initSidebar(editor) takes what runEditor returns.
import { $, on, S, routerData } from './core.js';
import { makeTabs } from './tabs.js';
import { gridCommand } from './gridchords.js';
import { modalOpen } from './modal.js';
import { rectOf } from './gridmodel.js';
import { isGridPanel } from './gridpaneledges.js';
import { createCellTab } from './editorcell.js';
import { createPanelTab } from './editorpanel.js';
import { createAccessTab } from './editoraccess.js';
import { createEdgeList } from './editorgridlist.js';
import { createRowClip } from './editorrowclip.js';
import { glideTo } from './glide.js';

export function initSidebar(ed) {
  const host = $('ed-side');

  let active = null; // the list whose selection the Cell tab edits
  const picked = () => {
    const rows = active?.picked() || [];
    return rows.length ? { list: active, rows } : null;
  };
  const onPick = (list) => {
    const any = list.picked().length > 0;
    if (any && active !== list) {
      active?.clearPicks();
      active = list;
    }
    if (any) tabs.select('ed-cell');
    cell.update();
  };
  // A list's Artwork button: the Live Editor shows the Cell tab in its drawer (editorlive.js), else the Cell tab opens here.
  const onArt = () => {
    if (ed.openArt()) return;
    tabs.select('ed-cell');
    cell.openPicker();
  };
  let clip = null; // the rows clipboard, made once both lists exist
  const list = (key, rights, what, side) => createEdgeList(ed, { key, rights, what, side, onPick, onArt, clip: () => clip });
  const srcs = list('sources', 'sources', 'source', 'left to right on the top edge');
  const dsts = list('destinations', 'dsts', 'destination', 'top to bottom on the left edge');
  clip = createRowClip(ed, { sources: srcs, destinations: dsts });
  $('ed-lists').append(srcs.node, dsts.node);
  ed.useEdgeLists({ srcs, dsts, clip });

  const cell = createCellTab(ed, { picked });
  const panel = createPanelTab(ed);
  const access = createAccessTab(ed);
  // Ids are prefixed because the Share modal's tabs live on this page too.
  const tabs = makeTabs([
    { id: 'ed-cell', text: 'Cell', panel: cell.node },
    { id: 'ed-panel', text: 'Panel', panel: panel.node },
    { id: 'ed-access', text: 'Access', panel: access.node },
  ]);
  host.append(tabs.node, cell.node, panel.node, access.node);
  ed.useCellTab({ node: cell.node, openPicker: () => cell.openPicker() });
  tabs.select('ed-panel');

  // Levels come from the hello the page's socket gets (routerData(uid).levels), which carries each level's label and color.
  let seen = '';
  function readLevels() {
    const now = S.routers
      .flatMap((r) => routerData(r.uid).levels)
      .map((l) => `${l.ui}${l.label}${l.color || l.swatch}`)
      .join();
    if (now === seen) return;
    seen = now;
    cell.resetLevels();
    panel.resetLevels();
    paint();
  }

  const paint = () => {
    // A Grid panel has no cells, so its tab sets artwork and is named for it.
    tabs.rename('ed-cell', isGridPanel(ed.fields()) ? 'Artwork' : 'Cell');
    cell.update();
    panel.update();
    access.update();
    srcs.update();
    dsts.update();
  };

  let sel = '';
  ed.onChange((g) => {
    const q = rectOf(g);
    const now = q ? `${q.r1},${q.c1},${q.r2},${q.c2}` : '';
    if (now !== sel && now) tabs.select('ed-cell');
    sel = now;
    cell.update();
    panel.update();
  });
  ed.onFields(() => {
    paint();
    readLevels();
  });
  $('ed-name').addEventListener('input', () => panel.update());
  // Undo and redo with the focus on no text field. The grid, the lists and the Live Editor take their own keys first.
  document.addEventListener('keydown', (e) => {
    const cmd = gridCommand(e);
    if ((cmd !== 'undo' && cmd !== 'redo') || e.defaultPrevented || ed.readOnly() || modalOpen() || document.documentElement.dataset.sodeLock) return;
    e.preventDefault();
    ed.step(cmd === 'undo');
  });
  on('hello', readLevels);
  paint();
  readLevels();
  return {
    // The toolbar's Rename in sidebar (editorname.js): the Panel tab's Name field, where the name is edited. The kit's
    // focus ring and the selected text show where it is. The narrow layout has the sidebar under the grid.
    renameField() {
      tabs.select('ed-panel');
      const name = $('ed-side-name');
      name.focus({ preventScroll: true });
      name.select();
      glideTo(name, 'center');
    },
  };
}
