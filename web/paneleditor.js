// Runs /panels/editor as the signed-in user. runEditor returns the seams the other editor modules use (see the end).
import { $, on, S, routerData } from './core.js';
import { selfReload } from './leaveguard.js';
import { focusHome } from './dialogkeys.js';
import { newPanelActs, actsSavedNote } from './panelsrules.js';
import { sessionFetch, jsonCall, startSession } from './sessionkey.js';
import { namesFrom, NO_NAMES, cellNamesFrom, fixedDestsOf, artLeftOut } from './panelrules.js';
import { multiviewOn } from './multiviewrules.js';
import { defaultsBy } from './panellook.js';
import {
  createGrid,
  cellsLost,
  resize,
  select,
  deselect,
  selectAll,
  rectOf,
  selCells,
  clearSelection,
  setAside,
  putBack,
  heldThatFit,
  saved,
} from './gridmodel.js';
import { editorTarget, newPanel, saveBody, isDirty, menuArea, saveChord, openFailNote, editorAccess } from './editorrules.js';
import { copyText, itemLink } from './panellinkrow.js';
import { createEditorGrid } from './editorview.js';
import { editorSignIn } from './editorsignin.js';
import { drawPicker, paintToolbar } from './editortoolbar.js';
import { menuActs, menuItems } from './editormenuitems.js';
import { createArt } from './panelart.js';
import { createSmartMenu } from './editormenu.js';
import { createFactsLine } from './editorfacts.js';
import { factsLine } from './cellfacts.js';
import { gridCommand } from './gridchords.js';
import { createLive } from './editorlive.js';
import { copyBlock, blockText, readBlock, pastePlan, applyPaste, pasteNote } from './gridclip.js';
import { writeClip, createPasteReader } from './editorclip.js';
import { emptyUndo, record, undo, redo, sameCells, pageSnap, samePages, restorePages, edgeSnap, edgesBack, sameEdges } from './gridundo.js';
import { compareCopies, editsOn, CHANGED, CHANGED_NOTE, BOTH_KEPT } from './editorchangedrules.js';
import { askChanged } from './editorchanged.js';
import { edgeChoices, edgeNote } from './gridedge.js';
import { askPasteEdge } from './editorpasteedge.js';
import { pagesAfterSave, pagesOf, pageView, fitPages, defaultsOn } from './panelpages.js';
import { addPage, movePage, renamePage, enablePage, deletePage, copyPage, openClick, settle } from './editorpagerules.js';
import { createPageBar } from './editorpagebar.js';
import { createPageView } from './editorpageview.js';
import { askCopyTo } from './editorpagecopy.js';
import { isGridPanel } from './gridpaneledges.js';
import { edgesIn, UNKNOWN_ROUTER } from './gridedgerefs.js';
import { makePlaces } from './routerids.js';
import { readRouterNames } from './routernames.js';
import { panelsBar } from './panelsbar.js';
import { say, noteRoom } from './editorstatus.js';
import { unroutedCells, unroutedText, saveRefusal, notSaved, needsTake } from './editorsaverules.js';
import { askNoTake } from './editornotake.js';
import { createLeave } from './editorleave.js';
import { copyPanel, holdEditor } from './editorhold.js';
import { modalOpen } from './modal.js';

const GRID_EDGE = Object.freeze({ members: 'all' });

const LEFT = 'Signed out. Not saved.';
const ROUTERS_UNKNOWN = 'Sode did not give its router list. The panel is not open. Sode tries again in 5 seconds.';
const ROUTERS_RETRY_MS = 5000;

// One call whose failures read "<what> (status)" unless the server says why; down words a dead network.
const RECHECK_MS = 15000;
const edCall = (what, down) => jsonCall(sessionFetch, { failed: (s) => `${what} (${s})`, down });

export async function runEditor() {
  noteRoom($('ed-status'), 'bl-note sode__hint');
  focusHome(() => ($('ed-live-view').hidden ? $('ed-grid') : document.querySelector('#ed-live-view .sode-gridpanel__scroll')));
  let g = createGrid();
  let loaded = null; // the stored panel being edited; null for a new one
  // The panel's Pages. g is the focused Page (focus, its id), so that entry's cells here are stale: livePages() has
  // them fresh. open is the ids of the Pages shown side by side. blank is what a new panel starts as.
  let blank = newPanel();
  let pages = blank.pages;
  let focus = pages[0].id;
  let open = [focus];
  let list = [];
  let names = namesFrom(NO_NAMES);
  let routerNames = {}; // GET /names as read, for the Grid panel's list tabs
  let places = makePlaces(); // the routers of item numbers (routerids.js), from GET /routers.
  let leaving = false; // the access the editor opened with is gone (leaveEditing): nothing more is saved.
  const menuSections = []; // (grid) => items: Find adds its items here.
  const keyHooks = []; // (event) => true when a grid key was handled (Find handles typed text and Enter).
  const changeWatchers = [];
  const fieldWatchers = [];
  let art = null; // createArt for the loaded panel: blob URLs of its uploaded artwork.
  let defaults = new Map(); // Default artwork by item (defaultsBy): drawn only, never put into g.
  let edits = {}; // the sidebar's unsaved panel fields: {settings, acts, clientRights}, each after its first edit.
  // The save's state for the toolbar: busy while a save runs, failed holds why the last save failed until one works.
  const saveState = { busy: false, failed: '' };
  const paintWatchers = []; // (grid, selection box) after every repaint, for things that sit over the squares
  let waits = !!editorTarget(location.search).id; // editorhold.js
  const readOnly = () => !!loaded && !loaded.canEdit;
  const fields = () => ({
    settings: edits.settings ?? (loaded || blank).settings ?? {},
    acts: edits.acts ?? loaded?.acts ?? newPanelActs(S.cfg),
    slug: edits.slug ?? loaded?.slug ?? '',
    clientRights: edits.clientRights,
    // A Grid panel's type is chosen once, before the first save; the server keeps a stored one.
    type: edits.type ?? loaded?.type ?? 'buttons',
    sources: edits.sources ?? loaded?.sources ?? GRID_EDGE,
    destinations: edits.destinations ?? loaded?.destinations ?? GRID_EDGE,
    // The tie line setting (editorties.js): beside the layout, so Push and templates leave it out.
    tieLines: edits.tieLines ?? loaded?.tieLines,
    hideFromDirectory: edits.hideFromDirectory ?? loaded?.hideFromDirectory ?? false,
  });
  const fieldsChanged = () => fieldWatchers.forEach((fn) => fn());

  // While Fixed destination is on, Destination cells live in held, out of every grid edit, and go back into the
  // grid when it turns off. whole() is the grid as stored; saves and the dirty check use it. A held cell whose
  // squares get filled or that no longer fits is dropped at once and counted, as resize drops a visible cell.
  let held = [];
  const fixedOn = () => fixedDestsOf({ settings: fields().settings }).length > 0;
  const holdOrPutBack = (next) => {
    const all = held;
    if (!fixedOn()) {
      held = [];
      return { shown: putBack(next, all), dropped: all.length - heldThatFit(next, all).length };
    }
    const aside = setAside(next, 'destination');
    held = heldThatFit(aside.grid, [...all, ...aside.held]);
    return { shown: aside.grid, dropped: all.length + aside.held.length - held.length };
  };
  const droppedNote = (n) => (n ? `Removed ${n} Destination cell${n > 1 ? 's' : ''}: other cells fill their squares.` : '');
  const sayDropped = (n) => n && say('ed-status', droppedNote(n));
  const whole = () => putBack(g, held);
  const fi = () =>
    Math.max(
      0,
      pages.findIndex((p) => p.id === focus),
    );
  const livePages = () => pages.map((p, i) => (i === fi() ? { ...p, cells: saved(whole()).cells } : p));
  // Page 1 as stored, which saves, the dirty check and templates read beside the Page list.
  const firstGrid = () => createGrid({ rows: g.rows, cols: g.cols, cells: livePages()[0].cells });
  // g from the focused Page's stored cells. held starts empty so holdOrPutBack sets its Destination cells aside again.
  const showFocused = () => {
    held = [];
    g = holdOrPutBack(createGrid({ rows: g.rows, cols: g.cols, cells: pages[fi()].cells })).shown;
  };
  const changed = () => {
    refresh();
    for (const fn of changeWatchers) fn(g);
  };

  const nameBox = $('ed-name');
  const dirty = () => !waits && isDirty(loaded || blank, nameBox.value, firstGrid(), edits, livePages());

  // Every cell edit, on any Page, passes here, so this is where undo records (gridundo.js): one stack for the
  // panel. what names the step on the status line. join makes a run of edits one step. list marks a step that
  // replaces the Page list (a template). A selection move or a Page op changes no cells, so it records nothing.
  let steps = emptyUndo();
  const snap = (list = false) => pageSnap(livePages(), g.rows, g.cols, { list, focus, sel: g.sel });
  function edit(what, run, { join, list = false } = {}) {
    const before = snap(list);
    const out = run();
    if (!samePages(before, snap())) steps = record(steps, { what, before, join });
    return out;
  }
  // An edit of the focused Page. Returns how many held cells it dropped.
  // page: a patch of the Page itself, in the same step.
  const setGrid = (next, { what = 'edit', join, page } = {}) => {
    const was = g;
    const dropped = edit(
      what,
      () => {
        if (page) pages = pages.map((p) => (p.id === focus ? { ...p, ...page } : p));
        const { shown, dropped } = holdOrPutBack(next);
        sayDropped(dropped);
        g = shown;
        return dropped;
      },
      { join },
    );
    if (g !== was || page) changed();
    return dropped;
  };
  // A Grid panel's list edit (editorgridlist.js): the same stack, with a snapshot of the two lists. The Mode of the
  // Panel tab is a step too; its other fields and Follow the router go through setFields and make none.
  function editEdges(patch, what) {
    const keys = Object.keys(patch);
    const before = edgeSnap(fields(), keys);
    // First the step, since the lists that setFields paints read lastStep.
    if (!sameEdges(before, edgeSnap({ ...fields(), ...patch }, keys))) steps = record(steps, { what, before });
    setFields(patch);
  }
  // The Live Editor's bar shows the status line too, since the editor's own is hidden while it runs.
  const tell = (text, failed = false) => {
    say('ed-status', text, failed);
    live.note(text, failed);
  };

  // Not through edit, which would record the step back. Cells go back by Page id, so Page names, order and
  // deletions stay as they are, and so does the focused Page. A list step puts the list back and opens the Page that was open.
  function step(back) {
    const top = (back ? steps.past : steps.future).at(-1);
    if (!top) return tell(back ? 'Nothing to undo.' : 'Nothing to redo.');
    if (top.grid.edges) {
      const s = (back ? undo : redo)(steps, edgeSnap(fields(), Object.keys(top.grid.edges)));
      steps = s.undo;
      setFields(edgesBack(s.grid, fields()));
      return tell(`${back ? 'Undid' : 'Redid'} ${s.what}.`);
    }
    const s = (back ? undo : redo)(steps, snap(!!top.grid.list));
    steps = s.undo;
    ({ pages, focus, open } = settle({ pages: restorePages(livePages(), s.grid), focus: s.grid.list ? s.grid.focus : focus, open }));
    g = createGrid({ rows: s.grid.rows, cols: s.grid.cols });
    showFocused();
    if (s.grid.focus === focus && s.grid.sel) g = { ...g, sel: s.grid.sel };
    changed();
    tell(`${back ? 'Undid' : 'Redid'} ${s.what}.`);
  }

  // Only Copy to is an undo step (editorpagebar.js).

  function focusPage(id) {
    if (id === focus) return;
    ({ pages, focus, open } = settle({ pages: livePages(), focus: id, open }));
    showFocused();
    menuAway = false;
  }
  const pageActs = {
    open(id, multi) {
      const next = openClick(open, id, multi);
      const added = !open.includes(id);
      open = next;
      if (!multi || added) focusPage(id);
      else if (!open.includes(focus)) focusPage(open[0]);
      changed();
    },
    add() {
      const next = addPage(livePages());
      if (next.length === pages.length) return;
      pages = next;
      focusPage(next.at(-1).id);
      open = [focus];
      changed();
      say('ed-status', `Added Page ${next.length}.`);
    },
    rename(i, text) {
      pages = renamePage(livePages(), i, text);
      refresh();
    },
    enable(i, on) {
      const live = livePages();
      pages = enablePage(live, i, on);
      refresh();
      if (pages !== live || on) return true;
      say('ed-status', 'At least one Page stays on, so the panel always has a Page to show.');
      return false;
    },
    move(i, to) {
      pages = movePage(livePages(), i, to);
      refresh();
    },
    remove(i) {
      const live = livePages();
      const gone = live[i].id;
      pages = deletePage(live, i);
      if (pages === live) return say('ed-status', 'Nothing deleted: at least one Page stays on, so turn another Page on first.');
      const left = open.filter((id) => id !== gone);
      const next = focus !== gone ? focus : (left.length ? pages.find((p) => left.includes(p.id)) : pages[Math.min(i, pages.length - 1)]).id;
      ({ pages, focus, open } = settle({ pages, focus: next, open: left }));
      showFocused();
      changed();
      say('ed-status', `Deleted Page ${i + 1}.`);
    },
    async copyTo(i) {
      const to = await askCopyTo(livePages(), i, document.activeElement);
      if (to === null || readOnly()) return;
      edit('Copy to', () => {
        const c = copyPage(livePages(), i, to);
        if (!c) return;
        pages = c.pages;
        if (to === fi()) showFocused();
      });
      changed();
      say('ed-status', `Copied Page ${i + 1} to Page ${to + 1}.`);
    },
  };
  const bar = createPageBar($('ed-pages'), pageActs);
  // A press on another open Page focuses it, then acts as a press on #ed-grid, which now draws that Page.
  const openView = createPageView($('ed-frame'), $('ed-frame-title'), {
    focus(id, r, c) {
      if (readOnly()) return;
      focusPage(id);
      setGrid(select(g, r, c));
      changed();
      $('ed-grid').focus({ preventScroll: true });
    },
    key(id, e) {
      if (readOnly()) return;
      focusPage(id);
      changed();
      $('ed-grid').focus({ preventScroll: true });
      onKey(e);
    },
  });

  const grid = createEditorGrid($('ed-grid'), {
    select(r, c, extend) {
      if (readOnly()) return;
      menuAway = false;
      setGrid(select(g, r, c, extend)); // always a new grid, so the menu comes back
    },
    key: onKey,
  });
  let cellTab = null; // the sidebar's Cell tab, { node, openPicker } (editorside.js)
  let edgeLists = null; // the Sources and Destinations lists, { srcs, dsts } (editorgridlist.js)
  const live = createLive($('ed-live-view'), document.querySelector('.sode-ed__body'), $('ed-live'), {
    save: () => save(),
    dirty: () => !readOnly() && dirty(),
    readOnly,
    edges: () => ({ sources: fields().sources, destinations: fields().destinations, rev: loaded?.rev }),
    lists: () => [$('ed-sources-col'), $('ed-destinations-col')],
    cellTab: () => cellTab,
    edgeLists: () => edgeLists,
    leave: (href) => leaver.link(href),
    editor: () => seams,
  });
  fieldWatchers.push(() => live.changed());
  const facts = createFactsLine();
  // The menu and its flyouts keep off the sidebar while there is a place beside the grid (menuArea).
  const menu = createSmartMenu($('ed-grid'), {
    facts: facts.node,
    toGrid: () => $('ed-grid').focus({ preventScroll: true }),
    drop: () => setGrid(deselect(g)),
    box: () => grid.selectionBox(),
    area: () =>
      menuArea(
        { w: document.documentElement.clientWidth, h: document.documentElement.clientHeight },
        $('ed-side').getBoundingClientRect(),
        $('ed-grid').getBoundingClientRect(),
      ),
  });

  // A click or Tab outside the grid, the menu and the sidebar drops the selection; a click in the sidebar only hides
  // the menu. Not blur: the menu rebuilds on every change and drops focus. The event path, not the target: a repaint
  // detaches the target.
  let menuAway = false;
  const leave = (e) => {
    if (!g.sel) return;
    const path = e.composedPath();
    // A dialog goes back to the grid or acts on the selection, and a toast or the Lost link banner is about something
    // else. So a press or focus in one does not leave the grid. A press on another open Page moves the selection there
    // itself.
    if ([$('ed-open-pages'), $('conn-down'), menu.root].some((n) => path.includes(n)) || path.some((n) => n.matches?.('.bl-modal-backdrop, .sode-toasts')))
      return;
    if (path.includes($('ed-side'))) {
      if (menuAway) return;
      menuAway = true;
      return refresh();
    }
    setGrid(deselect(g));
  };
  document.addEventListener('pointerdown', leave);
  document.addEventListener('focusin', leave);

  async function copyCells() {
    const block = copyBlock(g, loaded?.id);
    if (!block) return say('ed-status', 'Nothing copied: no cells selected.');
    const n = block.cells.length;
    const ok = await writeClip(blockText(block));
    say('ed-status', ok ? `Copied ${n} cell${n > 1 ? 's' : ''}.` : 'Nothing copied: the browser did not let Sode use the clipboard.');
    return ok;
  }

  // Copy, then one setGrid removes the selection, the step an undo wraps. Held Destination cells are not in g, so
  // they are neither copied nor removed. A failed copy or a grid that moved during the write keeps every cell.
  async function cutCells() {
    const snap = g;
    const n = copyBlock(g, loaded?.id)?.cells.length;
    if (!(await copyCells())) return;
    if (g !== snap) return say('ed-status', 'Copied. Nothing removed: the grid changed.');
    setGrid(clearSelection(g), { what: 'cut' });
    say('ed-status', `Cut ${n} cell${n > 1 ? 's' : ''}.`);
  }

  // One paste is one setGrid, the step an undo wraps. Text that is not a Sode block changes nothing.
  function pasteText(text) {
    if (readOnly()) return;
    if (text === null) return say('ed-status', 'Nothing pasted: the browser did not let Sode read the clipboard.');
    const block = readBlock(text);
    if (!block) return say('ed-status', 'Nothing pasted: no Sode cells on the clipboard.');
    const plan = pastePlan(g, block, { panel: loaded?.id, fixed: fixedOn(), many: places.many });
    if (!plan) return say('ed-status', 'Nothing pasted: select a square first.');
    if (!plan.fits) return void pasteOverflow(plan);
    const dropped = setGrid(applyPaste(g, plan.placed), { what: 'paste' });
    say('ed-status', `${pasteNote(plan)} ${droppedNote(dropped)}`.trim());
  }
  // A paste that runs past the grid's edge asks Clip, Wrap or Cancel; a choice is one setGrid, so one undo step.
  // The fill order is read at paste time (fillOrder, set by Find).
  let fillOrder = () => 'across';
  async function pasteOverflow(plan) {
    const snap = whole();
    const before = livePages();
    const choices = edgeChoices(g, plan, fillOrder(), { pages: before, from: fi() });
    const answer = await askPasteEdge(choices, plan.outside, $('ed-grid'));
    if (!answer) return say('ed-status', 'Nothing pasted.');
    if (readOnly() || !sameCells(snap, whole()) || !samePages(pageSnap(before, g.rows, g.cols), pageSnap(livePages(), g.rows, g.cols)))
      return say('ed-status', 'Nothing pasted: the grid changed.');
    const choice = choices[answer];
    // A cascade onto later Pages and the paste here are one undo step, so the Page list changes inside the same edit.
    const dropped = edit('paste', () => {
      for (const o of choice.onto || []) pages = pages.map((p, i) => (i === o.index ? { ...p, cells: o.cells } : p));
      const out = holdOrPutBack(applyPaste(g, choice.placed));
      sayDropped(out.dropped);
      g = out.shown;
      return out.dropped;
    });
    changed();
    say('ed-status', `${edgeNote(plan, choice)} ${droppedNote(dropped)}`.trim());
  }
  const paste = createPasteReader($('ed-grid'), pasteText);

  // The command names of gridchords.js GRID_CHORDS, and what the menu's buttons and the Delete key run. One that returns false leaves its key to the browser.
  const gridCommands = {
    selectAll: () => setGrid(selectAll(g)),
    copy: () => void copyCells(),
    cut: () => void cutCells(),
    paste: () => (paste.key(), false),
    pasteAsk: () => void paste.ask(),
    delete: () => setGrid(clearSelection(g), { what: 'Delete' }),
    undo: () => step(true),
    redo: () => step(false),
  };

  function onKey(e) {
    if (readOnly()) return;
    if (e.key === 'Enter' && e.repeat) return; // still held from a pick in the menu
    if (menuAway) {
      menuAway = false;
      refresh();
    }
    if (menu.run(e)) return void e.preventDefault();
    const run = gridCommands[gridCommand(e)];
    if (run) {
      if (run() !== false) e.preventDefault();
      return;
    }
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    if (keyHooks.some((fn) => fn(e))) return;
    const arrow = { ArrowUp: [-1, 0], ArrowDown: [1, 0], ArrowLeft: [0, -1], ArrowRight: [0, 1] }[e.key];
    const q = rectOf(g);
    if (arrow) {
      e.preventDefault();
      if (!q) return void setGrid(select(g, 1, 1));
      const [dr, dc] = arrow;
      const h = g.sel.head;
      // From the selection's edge in the direction of travel, so a merged cell is stepped over, not stuck on.
      const r = dr > 0 ? q.r2 : dr < 0 ? q.r1 : h.r;
      const c = dc > 0 ? q.c2 : dc < 0 ? q.c1 : h.c;
      setGrid(select(g, Math.max(1, Math.min(g.rows, r + dr)), Math.max(1, Math.min(g.cols, c + dc)), e.shiftKey));
    } else if (e.key === 'Delete' || e.key === 'Backspace') {
      e.preventDefault();
      gridCommands.delete();
    } else if (e.key === 'Enter' && q) {
      e.preventDefault();
      menu.focus();
    }
  }

  function setFields(patch) {
    edits = { ...edits, ...patch };
    const { shown, dropped } = holdOrPutBack(g);
    sayDropped(dropped);
    if (shown !== g) {
      g = shown;
      for (const fn of changeWatchers) fn(g);
    }
    refresh();
    fieldsChanged();
  }

  // A key without the panels scope, or a failed read, leaves the defaults as they were.
  async function loadDefaults() {
    const r = await sessionFetch('api/v1/default-artwork').catch(() => null);
    const got = r?.ok ? await r.json().catch(() => null) : null;
    if (!got) return;
    defaults = defaultsBy(got.defaults, routerData('').uid);
    refresh();
  }

  function refresh() {
    const ro = readOnly();
    // Grid panels have no cells, size or Pages: CSS hides the grid, the Pages bar and Templates.
    document.querySelector('.sode-ed').dataset.type = isGridPanel(fields()) ? 'grid' : 'buttons';
    const live = livePages();
    const panel = { ...fields(), pages: live };
    grid.paint(g, names, { readOnly: ro, art, defaults, panel, page: focus });
    openView.paint(live, open, focus, { rows: g.rows, cols: g.cols, names, fixed: fixedOn(), readOnly: ro, art, defaults, panel });
    bar.paint({ panel, pages: live, open, focus, readOnly: ro });
    const box = ro ? null : grid.selectionBox();
    facts.update(factsLine(selCells(g), { names, pages: live }));
    menu.show(
      menuAway ? null : box,
      menuActs(() => g, gridCommands, setGrid),
      menuItems(() => g, { fixed: fixedOn(), multiview: multiviewOn(fields()) }, menuSections, setGrid),
    );
    for (const fn of paintWatchers) fn(g, box);
    paintToolbar(ro, saveState, dirty, loaded);
  }

  // The Panel tab's Rows and Columns call this; a bad value keeps the current size.
  function setSize(which, value) {
    const rows = which === 'rows' ? value : g.rows;
    const cols = which === 'cols' ? value : g.cols;
    const next = resize(g, rows, cols);
    // Every Page at once, one undo step.
    const lost = edit('resize', () => {
      const f = fi();
      const here = cellsLost(g, rows, cols); // held cells that no longer fit come in kept.dropped
      const fit = fitPages(
        pages.map((p, i) => (i === f ? { ...p, cells: [] } : p)),
        next.rows,
        next.cols,
      );
      pages = fit.pages.map((p, i) => (i === f ? pages[i] : p));
      const kept = holdOrPutBack(next);
      g = kept.shown;
      return here + fit.lost + kept.dropped;
    });
    say('ed-status', lost ? `Removed ${lost} cell${lost > 1 ? 's' : ''} that no longer fit.` : '');
    changed();
  }
  nameBox.addEventListener('input', refresh);

  async function loadList() {
    list = (await edCall('The panel list could not be read', 'Sode did not answer. Reload.')('api/v1/panels')).panels || [];
    drawPicker(list, loaded);
  }

  let shows = 0; // counts the panels shown, so an answer knows that its panel is still the open one
  function show(panel) {
    shows++;
    live.stop();
    loaded = edgesIn(panel, places);
    if (!panel) blank = newPanel();
    const base = panel || blank;
    edits = {};
    art?.revoke();
    art = panel ? createArt(sessionFetch, panel.id) : null;
    held = [];
    steps = emptyUndo();
    const first = pagesOf(base);
    ({ pages, focus, open } = settle({ pages: first, focus: first[0].id, open: [] }));
    g = holdOrPutBack(createGrid(pageView(base))).shown;
    nameBox.value = base.name;
    toldRev = 0;
    // The new copy is on screen, so an earlier refusal is over.
    saveState.busy = false;
    saveState.failed = '';
    say('ed-status', '');
    $('ed-pick').value = panel?.id || '';
    document.title = panel ? `${panel.name} (editor)` : 'Sode Panel Editor';
    refresh();
    for (const fn of changeWatchers) fn(g);
    fieldsChanged();
  }

  // Only the newest open counts: a slow answer for a panel picked earlier must not replace a later pick. A save that is
  // out ends first, here and before the new panel shows. boot: the page's own first open. It leaves a new panel that the
  // user already edits or saves.
  let opening = 0;
  async function openPanel(id, push, boot = false) {
    const mine = ++opening;
    while (saving) await saving;
    if (mine !== opening) return;
    // Without the router list, the items of another router would read as the first router's (gridedgerefs.js).
    if (!(await routersKnown())) {
      if (mine !== opening) return;
      say('ed-status', ROUTERS_UNKNOWN);
      setTimeout(() => mine === opening && openPanel(id, push, boot), ROUTERS_RETRY_MS);
      return;
    }
    if (mine !== opening) return;
    if ($('ed-status').textContent === ROUTERS_UNKNOWN) say('ed-status', '');
    if (!id) {
      if (boot && (loaded || dirty())) {
        // The edits came before the router names, so the lists still show none.
        refresh();
        return fieldsChanged();
      }
      if (push) leaver.push('panels/editor?new');
      return show(null);
    }
    let panel;
    try {
      panel = await edCall('The panel could not be opened', '')(`api/v1/panels/${id}`);
    } catch (e) {
      if (mine !== opening) return;
      if (e.status === undefined) throw e;
      say('ed-status', openFailNote(e));
      drawPicker(list, loaded);
      return;
    }
    while (saving) await saving;
    if (mine !== opening) return;
    if (push) leaver.push(`panels/editor?panel=${id}`);
    show(panel);
  }

  // editorleave.js: the picker, the bar's links and Back and Forward ask before unsaved edits go.
  const leaver = createLeave({
    clean: () => readOnly() || !dirty(),
    name: () => (loaded ? nameBox.value.trim() || loaded.name : ''),
    saving: () => saving,
    save: () => save(),
    gone: () => leaving,
    url: () => (loaded ? `panels/editor?panel=${loaded.id}` : 'panels/editor'),
    open: openPanel,
  });
  $('ed-pick').addEventListener('change', async (e) => {
    const id = e.target.value;
    if (!readOnly() && dirty()) {
      e.target.value = loaded?.id || '';
      if (!(await leaver.may())) return;
    }
    openPanel(id, true);
  });
  panelsBar(document.querySelector('.sode-ed > .sode-panels__head'), { leave: leaver.link });

  // One save at a time. A second Save, Ctrl+S or Live Editor press during a save gets the same answer. So a new panel is
  // never made twice.
  let saving = null;
  // asked: the user already answered the question about the Take button for this save.
  function save(asked = false) {
    if (leaving || waits) return Promise.resolve(LEFT);
    saving ??= checkedSave(asked).finally(() => {
      saving = null;
    });
    return saving;
  }

  // Says why nothing is saved. The edits stay. Returns the text, which the callers of save read as a refusal.
  function refused(why) {
    const text = notSaved(why);
    saveState.busy = false;
    saveState.failed = text;
    tell(text, true);
    refresh();
    return text;
  }

  // What the editor can see for itself is said before it sends: the server's refusal names no cell. '' when each cell
  // has its router.
  function refuseUnrouted() {
    const lost = isGridPanel(fields()) ? [] : unroutedCells(livePages(), places.many);
    if (!lost.length) return '';
    const { id, cell } = lost[0];
    if (id !== focus) pageActs.open(id, false);
    menuAway = false;
    setGrid(select(g, cell.r, cell.c));
    $('ed-grid').focus({ preventScroll: true });
    return refused(unroutedText(lost, names.of));
  }
  async function checkedSave(asked) {
    const text = refuseUnrouted();
    if (text) return text;
    const { type, settings } = fields();
    if (!asked && needsTake({ type, settings, rows: g.rows, cols: g.cols, pages: livePages() })) {
      const yes = await askNoTake(document.activeElement);
      if (leaving) return LEFT;
      if (!yes) {
        tell(notSaved(''));
        return notSaved('');
      }
    }
    return saveNow();
  }

  // A PUT that got no answer or a server error tries once more by itself. A PUT sends the whole panel, so a second
  // one is safe. A POST does not try again: a lost answer can hide a panel that it made.
  const RETRY_MS = 1000;
  async function saveNow() {
    saveState.busy = true;
    refresh();
    let sentEdits, sentName, sentPages, body, stored;
    let joined = false; // a change made elsewhere is in the copy that this save sends
    // Nothing opens a panel while a save is out (openPanel). If one shows all the same, the answer is not put on it: its
    // cells would then go onto the panel that this save sent.
    const mine = shows;
    const made = !loaded;
    const path = made ? 'api/v1/panels' : `api/v1/panels/${loaded.id}`;
    const send = () =>
      edCall('The panel was not saved', 'Sode did not answer. Not saved.')(path, {
        method: made ? 'POST' : 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body,
        // Signed out, a save is refused at once: waiting would send it under the next sign-in, maybe someone else's.
        noWait: true,
      });
    for (let tries = 1; !stored; tries++) {
      // Again on each try: a copy joined with a change made elsewhere is new here, and so is an edit made in the meantime.
      const text = tries > 1 && refuseUnrouted();
      if (text) return text;
      sentEdits = edits;
      sentName = nameBox.value;
      sentPages = livePages();
      try {
        if (!(await routersKnown())) throw new Error(UNKNOWN_ROUTER);
        if (shows !== mine) return notSaved('');
        body = JSON.stringify(
          saveBody(loaded || { ...blank, acts: fields().acts }, sentName, firstGrid(), sentEdits, sentPages, places.many ? places : routerData('').uid),
        );
        stored = await send().catch(async (e) => {
          if (made || (e.status !== 0 && !(e.status >= 500))) throw e;
          await new Promise((ok) => setTimeout(ok, RETRY_MS));
          return send();
        });
      } catch (e) {
        const news = shows === mine && e.status === 409 ? await changedCopy() : null;
        if (shows !== mine) return notSaved(saveRefusal(e));
        if (news && !news.both.length && tries < JOIN_TRIES) {
          rebase(news);
          joined = true;
          continue;
        }
        const text = refused(news ? CHANGED : saveRefusal(e));
        if (news?.both.length) settleChanged(news);
        return text;
      }
    }
    if (shows !== mine) {
      await loadList().catch(() => {});
      return '';
    }
    loaded = edgesIn(stored, places);
    // Pages edited during the save stay as they are now; the rest take the stored copy.
    ({ pages, focus, open } = settle({ pages: pagesAfterSave(sentPages, livePages(), pagesOf(stored)), focus, open }));
    // The server fills router references (internal/app/panelrefs.go). A focused Page not edited during the save takes
    // them, or it reads as Unsaved changes.
    if (pagesOf(stored).includes(pages[fi()])) {
      const sel = g.sel;
      showFocused();
      g = { ...g, sel };
    }
    // A field changed while the save was in flight is a newer edit: it stays, and the editor says Unsaved changes.
    edits = Object.fromEntries(Object.entries(edits).filter(([k, v]) => v !== sentEdits[k]));
    if (made) leaver.replace(`panels/editor?panel=${loaded.id}`);
    if (nameBox.value === sentName) nameBox.value = loaded.name;
    if (saveState.failed) say('ed-status', '');
    if (joined) tell(BOTH_KEPT);
    // A new Public panel asks no Confirm, since it ends no keys, so its first save says who can open it.
    if (made && loaded.acts === 'public') say('ed-status', actsSavedNote('public'));
    saveState.busy = false;
    saveState.failed = '';
    await loadList().catch(() => {});
    refresh();
    fieldsChanged();
    return '';
  }
  $('ed-save').addEventListener('click', () => save());

  // The stored copy after a save was refused, with what each side changed (compareCopies). null when it is still the
  // copy the editor read, or when it cannot be read: then the refusal stands as it is.
  const JOIN_TRIES = 3; // saves in a row that another save can beat
  const compare = (fresh) => ({ fresh, ...compareCopies(loaded, fresh, { name: nameBox.value, rows: g.rows, cols: g.cols, pages: livePages(), edits }) });
  async function changedCopy() {
    const was = loaded;
    if (!was) return null;
    const p = await edCall('', '')(`api/v1/panels/${was.id}`, { noWait: true }).catch(() => null);
    return p && loaded === was && p.rev !== was.rev ? compare(edgesIn(p, places)) : null;
  }

  // Puts my changed parts on the new copy, which becomes the copy that the next save is made on.
  function rebase({ fresh, mine, theirs }) {
    const all = livePages();
    const { rows, cols, sel } = g;
    const ownLayout = mine.has('layout');
    if (!mine.has('name')) nameBox.value = fresh.name;
    edits = editsOn(mine, loaded, edits);
    loaded = fresh;
    // A step back would bring back the layout from before their change.
    if (['layout', 'sources', 'destinations'].some((k) => theirs.has(k) && !mine.has(k))) steps = emptyUndo();
    ({ pages, focus, open } = settle({ pages: ownLayout ? all : pagesOf(fresh), focus, open }));
    g = ownLayout ? createGrid({ rows, cols }) : createGrid({ rows: fresh.rows, cols: fresh.cols });
    showFocused();
    if (ownLayout || !theirs.has('layout')) g = { ...g, sel };
    changed();
    fieldsChanged();
  }

  // Not awaited by the save: its callers wait for an answer now, and the edits stay whatever the user does.
  async function settleChanged({ fresh, both }) {
    const was = loaded;
    const v = await askChanged(both, $('ed-save'));
    if (!v || leaving || loaded !== was) return;
    if (v === 'new') return openPanel(was.id, false);
    rebase(compare(fresh));
    save(true);
  }
  // Capture, so it also works with focus in a field; the browser's own Save page never opens here.
  document.addEventListener(
    'keydown',
    (e) => {
      if (!saveChord(e)) return;
      e.preventDefault();
      // A question on screen can be about these very edits.
      if (!$('ed-save').disabled && !modalOpen()) save();
    },
    true,
  );

  // The live panel is the saved panel, and it leaves unassigned cells out (panelrules.js cellsIn), so unsaved
  // edits are saved first. Open panels follow a save by themselves.
  $('ed-live').addEventListener('click', async () => {
    if (live.on()) return live.stop();
    // A second click while the save runs waits for the same save.
    const mine = shows;
    if (!readOnly() && (saving || dirty())) await save();
    if (shows === mine && loaded && !dirty() && !live.on()) live.start(loaded.id, focus, isGridPanel(loaded));
  });

  $('ed-copylink').addEventListener('click', async () => {
    say('ed-status', (await copyText(itemLink(loaded))) ? 'Link copied.' : 'Copy failed: use Share > Link.');
  });

  $('ed-copy').addEventListener('click', async () => {
    const mine = ++opening;
    let copy;
    try {
      copy = await copyPanel(edCall, loaded.id);
    } catch (e) {
      return say('ed-status', e.message);
    }
    await loadList().catch(() => {});
    if (mine !== opening) return; // the user opened another panel in the meantime
    leaver.push(`panels/editor?panel=${copy.id}`);
    show(copy);
    say('ed-status', `Saved a copy. You own it. ${artLeftOut(copy.artSkipped)}`.trim());
  });

  const bootFailed = editorSignIn(say);
  // What is open belongs to the user who opened it: a sign-out, another user or another Role starts the page again.
  // The edits go with it, so the unsaved-changes prompt must not hold the page in the editor.
  let owner = null;
  on('access', (a) => {
    const next = editorAccess(owner, a);
    owner = next.owner;
    if (next.leave) leaveEditing();
    else recheckEdit();
  });
  // A new owner keeps the user and the Role, and no message says so. So the page reads the open panel again when
  // access or Settings change, when the tab shows again, and every RECHECK_MS. The server refuses a save in any case.
  let toldRev = 0;
  async function recheckEdit() {
    if (leaving || !loaded?.id || !loaded.canEdit) return;
    const was = loaded;
    const r = await sessionFetch(`api/v1/panels/${loaded.id}`, { noWait: true }).catch(() => null);
    if (!r || r.status === 401) return; // offline, or a sign-out, which the access rule handles
    const now = r.ok ? await r.json().catch(() => null) : r.status === 403 || r.status === 404 ? {} : null;
    if (now && !now.canEdit) return leaveEditing();
    // Once for each new copy. An answer from before the editor's own save has an older rev.
    if (!now || saving || loaded !== was || !(now.rev > Math.max(was.rev, toldRev))) return;
    toldRev = now.rev;
    if (compare(edgesIn(now, places)).theirs.size) tell(CHANGED_NOTE);
  }
  on('helloCfg', recheckEdit);
  document.addEventListener('visibilitychange', () => document.visibilityState === 'visible' && recheckEdit());
  setInterval(recheckEdit, RECHECK_MS);
  function leaveEditing() {
    if (leaving) return;
    leaving = true;
    live.stop();
    document.querySelector('.sode-ed').hidden = true;
    selfReload();
  }
  // Names come from the REST read, which applies the user's Rights. The socket says when the router's names change,
  // so the cells and the Grid lists show a rename at once, as an open panel does.
  // Returns false when the read was refused; the names already shown stay.
  // With two or more routers, routerNames holds the items of every router on item numbers (routerids.js). names reads
  // a cell on its own router (cellNamesFrom).
  async function readNames() {
    const next = await readRouterNames((path) => sessionFetch(path).then((r) => (r.ok ? r.json() : null)), places);
    if (!next) return false;
    places = next.places;
    routerNames = next.names;
    names = cellNamesFrom(next.names, next.places);
    return true;
  }
  const namesFailed = () => say('ed-status', 'Router names did not load. Old names shown.');
  // routersKnown is false while GET /routers has not answered and Sode has other than one router (the hello's list),
  // after one more read. Then the editor neither opens nor saves a panel.
  async function routersKnown() {
    const known = () => places.routers.length > 0 || S.routers.length === 1;
    return known() || ((await readNames().catch(() => false)) && known());
  }
  on('names', () =>
    readNames()
      .then((ok) => {
        if (!ok) return namesFailed();
        refresh();
        fieldsChanged();
      })
      .catch(namesFailed),
  );
  // A blank new panel's mode comes from the hello's config, which can come after the first paint.
  on('helloCfg', () => !loaded && fieldsChanged());
  startSession();
  show(null);
  const hold = holdEditor(nameBox, waits);
  // Not awaited: the seams below must exist while the page still waits for a sign-in. Then the sidebar and Find
  // get built, and nothing is left half drawn.
  (async () => {
    try {
      await loadList();
      await readNames();
      await loadDefaults();
      if (!opening) await openPanel(editorTarget(location.search).id, false, true);
    } catch (err) {
      bootFailed(err);
    }
    waits = false;
    hold.end((loaded || blank).name);
  })();

  // Seams: Find adds menu items; the sidebars and live update read and replace the grid.
  const seams = {
    // The focused Page's grid; Find, the grip, the art tool and the Cell tab work on it.
    grid: () => g,
    // Page 1 as stored, with any Destination cells Fixed destination set aside, for templates and the Cell tab's
    // Go to Page warning beside pages().
    storedGrid: firstGrid,
    setGrid,
    // The Page list with every Page's cells as they stand.
    pages: livePages,
    // The id of the focused Page.
    focus: () => focus,
    // The whole Page list and the size at once, one undo step that brings the old list back. It opens the Page show.
    replacePages(list, { what, rows, cols, show = list[0].id }) {
      edit(
        what,
        () => {
          ({ pages, focus, open } = settle({ pages: list, focus: show, open: [] }));
          g = createGrid({ rows, cols });
          showFocused();
        },
        { list: true },
      );
      changed();
    },
    setSize,
    panel: () => loaded,
    readOnly,
    // Saves now; answers '' when stored, else the refusal text.
    save,
    names: () => names,
    routerNames: () => routerNames,
    // The routers of the Grid lists' item numbers.
    places: () => places,
    addMenuSection: (fn) => menuSections.push(fn),
    addKeyHook: (fn) => keyHooks.push(fn),
    // The fill order (editorfind.js), which Wrap follows.
    useFillOrder: (fn) => (fillOrder = fn),
    fillOrder: () => fillOrder(),
    // The sidebar's Cell tab, which the Live Editor shows in its drawer; openArt is true when the drawer showed it.
    useCellTab: (t) => (cellTab = t),
    useEdgeLists: (l) => (edgeLists = l),
    openArt: () => live.openArt(),
    onChange: (fn) => changeWatchers.push(fn),
    // The sidebar's panel fields. onFields runs when the panel loads, saves or a field changes.
    fields,
    art: () => art,
    defaults: () => defaultsOn(pages[fi()], defaults),
    allDefaults: () => defaults,
    loadDefaults,
    setFields,
    // A Grid panel's list edit, one undo step named what.
    editEdges,
    // Editor undo (true) or redo (false), for the Grid lists and the Live Editor.
    step,
    // What the next undo takes back: one object for each step.
    lastStep: () => steps.past.at(-1),
    fixedOn,
    // A panel stored elsewhere (the Share modal). My unsaved parts stay. When someone else changed one of them too, only
    // the new sharing comes in and the old rev stays, so the next save asks. A save that is out ends first. An answer for
    // another panel, or from before that save, says nothing about the open copy.
    async replaceLoaded(panel) {
      while (saving) await saving;
      if (panel.id !== loaded?.id || panel.rev < loaded.rev) return;
      const news = compare(edgesIn(panel, places));
      if (news.both.length) loaded = { ...loaded, share: panel.share };
      else rebase(news);
      loadList().catch(() => {});
      refresh();
      fieldsChanged();
    },
    onFields: (fn) => fieldWatchers.push(fn),
    onPaint: (fn) => paintWatchers.push(fn),
    refresh,
    status: tell,
  };
  return seams;
}
