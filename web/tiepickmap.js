// The map of the Tie line picker (tiepicker.js; docs/tielines-design.md, The Tie line picker). It shows the source,
// one column for each step, the destinations, and the cable through the chosen tie lines. A paint changes only what moved. A row
// is built again only when its sig changes. A new wire draws in, and a wire whose end changes slides to the new row. Each step's
// list scrolls on its own and holds its chosen row in the middle, with the glide of the Grid's Find
// (gridpanelview.js goTo).

import { el } from './core.js';
import { layout as pageLayout } from './layout.js';
import { glide, GLIDE_MS } from './glide.js';

const NS = 'http://www.w3.org/2000/svg';
function svg(tag, cls) {
  const n = document.createElementNS(NS, tag);
  if (cls) n.setAttribute('class', cls);
  return n;
}
// The phone stacks the steps in one scroll of the picker's body and shows no wires (tiepicker.css).
const stacked = () => pageLayout() === 'phone';
const calm = () => matchMedia('(prefers-reduced-motion: reduce)').matches;
function curve([x1, y1], [x2, y2]) {
  const m = (x1 + x2) / 2;
  return `M${x1},${y1} C${m},${y1} ${m},${y2} ${x2},${y2}`;
}
// The three strokes of one wire: the dark edge under it, the tie line color, and the moving signal.
const STROKES = ['sode-tiepick__under', 'sode-tiepick__cable', 'sode-tiepick__signal'];

// tieMap gives { node, paint(m), reset(), stop() }. m: { src, dst, steps, focus, user, quiet }.
//   src, dst: the nodes of the two ends. steps: [{ s, label, head: { sig, make }, rows: [{ key, sig, make, on, lit, held }] }].
//   focus: the step with the keys. user: the person moved the selection, so the lists glide. quiet: a live update, so
//   no wire draws in.
export function tieMap() {
  const wires = svg('svg', 'sode-tiepick__wires');
  wires.setAttribute('aria-hidden', 'true');
  const branchG = svg('g');
  const cableG = svg('g');
  wires.append(branchG, cableG);
  const end = (cls) => {
    const box = el('div', `sode-tiepick__end ${cls}`);
    return { box, col: el('div', 'sode-tiepick__endcol', el('div', 'sode-tiepick__endhead'), el('div', 'sode-tiepick__endmid', box)) };
  };
  const src = end('sode-tiepick__end--src');
  const dst = end('sode-tiepick__end--dst');
  const map = el('div', 'sode-tiepick__map', wires, src.col, dst.col);
  const scroll = el('div', 'sode-tiepick__scroll', map);
  // The bar's room is in the CSS, so the map keeps one height when the bar shows.
  scroll.toggleAttribute('data-bigscroll-room', true);

  // cols: step s gives { col, head, headSig, list, rows, on, lit, onKey, frame, branch }. rows: key gives { node, sig, held }.
  let cols = new Map();
  let order = []; // the shown steps, in order
  // segs: wire k is { paths, key }. It runs into order[k]; the last one runs into the destinations.
  let segs = [];
  let focus = -1;
  let frame = 0;
  // ro watches the scroller and every row. The first call for each one is its observe, and a layout then does nothing.
  const ro = new ResizeObserver(() => {
    if (!frame)
      frame = requestAnimationFrame(() => {
        frame = 0;
        layout();
      });
  });
  let watching = false;

  const mapBox = () => map.getBoundingClientRect();
  // settled: place n where it stops when its list's glide ends (c.target), not where it is in this frame.
  function anchor(n, side, clip, settled) {
    const box = mapBox();
    const r = n.getBoundingClientRect();
    let y = r.top + r.height / 2;
    const c = settled && clip ? [...cols.values()].find((x) => x.list === clip) : null;
    if (c?.target != null) y += clip.scrollTop - c.target;
    // A branch to a row out of view ends at the edge of its list, so it points to more rows that way.
    if (clip) {
      const c = clip.getBoundingClientRect();
      y = Math.min(Math.max(y, c.top + 4), c.bottom - 4);
    }
    return [(side === 'r' ? r.right : r.left) - box.left, y - box.top];
  }
  // An end's wire meets its pin (tiepicker.js), else the whole end.
  const pinOf = (e) => e.box.querySelector('.sode-tiepick__pin') || e.box;
  const litOf = (k) => (k < 0 ? pinOf(src) : k >= order.length ? pinOf(dst) : cols.get(order[k])?.lit);
  // A chosen row scrolled out of its list ends its wire at the list's edge, so no wire runs over a step's head.
  const clipOf = (k) => (k < 0 || k >= order.length ? null : cols.get(order[k])?.list);
  function ends(k, settled) {
    if (stacked()) return null;
    const a = litOf(k - 1);
    const b = litOf(k);
    return a && b ? [anchor(a, 'r', clipOf(k - 1), settled), anchor(b, 'l', clipOf(k), settled)] : null;
  }
  const still = (k) =>
    [clipOf(k - 1), clipOf(k)].every((l) => {
      const c = l && [...cols.values()].find((x) => x.list === l);
      return !c || c.target == null || Math.abs(l.scrollTop - c.target) <= 1;
    });

  // A wire whose end moves to another row slides its ends there (GLIDE_MS), from where it was drawn last. It aims
  // mostly at where the rows stop when their lists' glides end. It follows the moving rows by FOLLOW only, so it moves
  // a little and never chases a row. The ease is heavy (quintic out).
  const FOLLOW = 0.3;
  const mix = (p, q, t) => [p[0] + (q[0] - p[0]) * t, p[1] + (q[1] - p[1]) * t];
  let moving = 0;
  function moveAll() {
    moving = 0;
    let more = false;
    segs.forEach((seg, k) => {
      if (!seg.move) return;
      setSeg(k);
      if (seg.move) more = true;
    });
    if (more) moving = requestAnimationFrame(moveAll);
  }
  function slide(k) {
    const seg = segs[k];
    seg.move = { from: seg.last, t0: performance.now() };
    if (!moving) moving = requestAnimationFrame(moveAll);
  }

  function setSeg(k) {
    const seg = segs[k];
    if (!seg) return;
    let e = ends(k);
    if (e && seg.move) {
      const t = Math.min(1, (performance.now() - seg.move.t0) / GLIDE_MS);
      const ease = 1 - (1 - t) ** 5;
      const end = ends(k, true);
      const to = [mix(end[0], e[0], FOLLOW), mix(end[1], e[1], FOLLOW)];
      // A hand scroll during the slide moves the list off its target, so the slide gives up after a while.
      if (t >= 1 && (still(k) || performance.now() - seg.move.t0 > 4 * GLIDE_MS)) seg.move = null;
      else e = [mix(seg.move.from[0], to[0], ease), mix(seg.move.from[1], to[1], ease)];
    }
    seg.last = e;
    const d = e ? curve(...e) : '';
    for (const p of seg.paths) p.setAttribute('d', d);
    if (!d) return;
    for (const p of seg.paths.slice(0, 2)) {
      const len = p.getTotalLength();
      p.style.strokeDasharray = len;
      p.style.setProperty('--len', len);
    }
  }
  function drawSeg(k) {
    setSeg(k);
    if (!segs[k].last) return;
    for (const p of segs[k].paths.slice(0, 2)) {
      p.classList.remove('sode-tiepick__draw');
      void p.getBoundingClientRect();
      p.classList.add('sode-tiepick__draw');
    }
  }

  // Grey branches go only into the step with the keys: in every step they would hide the cable.
  function drawBranches(s) {
    const c = cols.get(s);
    if (!c) return;
    c.branch.replaceChildren();
    const k = order.indexOf(s);
    const from = s === focus && !stacked() ? litOf(k - 1) : null;
    if (!from) return;
    const a = anchor(from, 'r');
    for (const r of c.rows.values()) {
      const p = svg('path', r.held ? 'sode-tiepick__branch sode-tiepick__branch--held' : 'sode-tiepick__branch');
      p.setAttribute('d', curve(a, anchor(r.node, 'l', c.list)));
      c.branch.append(p);
    }
  }

  // follow: list s scrolled. Its wires and the branches next to it move with it.
  function follow(s) {
    const k = order.indexOf(s);
    if (k < 0) return;
    setSeg(k);
    setSeg(k + 1);
    drawBranches(s);
    if (order[k + 1] != null) drawBranches(order[k + 1]);
  }

  // pad lets the first and the last row come to the middle of the list.
  function pad(c) {
    const rows = c.list.children;
    if (stacked()) {
      c.list.style.removeProperty('padding-top');
      c.list.style.removeProperty('padding-bottom');
      return;
    }
    const h = c.list.clientHeight;
    const half = (row) => `${Math.max(0, (h - (row?.offsetHeight || 0)) / 2)}px`;
    c.list.style.paddingTop = half(rows[0]);
    c.list.style.paddingBottom = half(rows[rows.length - 1]);
    // The pad always lets the list scroll; when its rows fit, no big scroll bar shows (tiepicker.css).
    const last = rows[rows.length - 1];
    c.list.toggleAttribute('data-fits', !last || last.offsetTop + last.offsetHeight - rows[0].offsetTop <= h);
  }

  // spot names the layout that a center used. It changes when a row or the list changes size, not during a glide.
  const spot = (c, row) => `${c.list.clientHeight} ${c.list.style.paddingTop} ${row.offsetTop} ${row.offsetHeight}`;

  function center(s, now) {
    const c = cols.get(s);
    const row = c?.on || c?.list.firstElementChild;
    if (!row) return;
    if (stacked()) {
      // An open starts at the top of the steps. The Path box says what is chosen.
      if (!now) row.scrollIntoView({ block: 'nearest', behavior: 'instant' });
      return;
    }
    c.spot = spot(c, row);
    const top = row.offsetTop - (c.list.clientHeight - row.offsetHeight) / 2;
    c.target = Math.max(0, Math.min(top, c.list.scrollHeight - c.list.clientHeight));
    if (Math.abs(c.list.scrollTop - top) > 1) glide(c.list, () => c.list.scrollTo({ top, behavior: 'instant' }), { now });
  }

  // showStep brings column s into the sideways view, with the same glide.
  function showStep(s, now) {
    const col = cols.get(s)?.col;
    if (!col || stacked()) return;
    const l = col.offsetLeft;
    if (l >= scroll.scrollLeft && l + col.offsetWidth <= scroll.scrollLeft + scroll.clientWidth) return;
    glide(scroll, () => scroll.scrollTo({ left: l - (scroll.clientWidth - col.offsetWidth) / 2, behavior: 'instant' }), { now });
  }

  // layout follows a change of size: a window, or a row that grew when the fonts came. A list centers again only when
  // its layout moved, so a glide that runs goes on.
  function layout() {
    if (!scroll.isConnected || !scroll.offsetParent) return;
    wires.setAttribute('width', map.scrollWidth);
    wires.setAttribute('height', map.clientHeight);
    for (const s of order) {
      const c = cols.get(s);
      pad(c);
      const row = c.on || c.list.firstElementChild;
      if (row && spot(c, row) !== c.spot) center(s, true);
    }
    segs.forEach((_, k) => setSeg(k));
    for (const s of order) drawBranches(s);
  }

  function addCol(s) {
    const head = el('div', 'sode-tiepick__stephead');
    const list = el('div', 'sode-tiepick__choices');
    list.setAttribute('role', 'listbox');
    const c = { col: el('div', 'sode-tiepick__step', head, list), head, headSig: null, list, rows: new Map(), on: null, lit: null, onKey: undefined, frame: 0 };
    c.branch = branchG.appendChild(svg('g'));
    // A touch shows this step's scroll bar (tiepicker.css) until a touch on another step.
    c.col.addEventListener('pointerdown', (e) => {
      if (e.pointerType !== 'touch') return;
      for (const o of cols.values()) o.col.toggleAttribute('data-touch', o === c);
    });
    list.addEventListener(
      'scroll',
      () => {
        if (!c.frame)
          c.frame = requestAnimationFrame(() => {
            c.frame = 0;
            follow(s);
          });
      },
      { passive: true },
    );
    cols.set(s, c);
    return c;
  }

  function dropCol(s) {
    const c = cols.get(s);
    cancelAnimationFrame(c.frame);
    c.col.remove();
    c.branch.remove();
    cols.delete(s);
  }

  // paintRows builds again only the rows whose sig changed. It tells whether a row came, went or changed.
  function paintRows(c, rows) {
    let built = false;
    const keep = new Map();
    const nodes = rows.map((r) => {
      const old = c.rows.get(r.key);
      let node = old?.node;
      if (!old || old.sig !== r.sig) {
        node = r.make();
        if (old) {
          ro.unobserve(old.node);
          old.node.replaceWith(node);
        }
        ro.observe(node);
        built = true;
      }
      keep.set(r.key, { node, sig: r.sig, held: r.held });
      return node;
    });
    for (const [k, o] of c.rows) {
      if (keep.has(k)) continue;
      ro.unobserve(o.node);
      o.node.remove();
      built = true;
    }
    c.rows = keep;
    const kids = c.list.children;
    if (kids.length !== nodes.length || nodes.some((n, i) => kids[i] !== n)) {
      c.list.append(...nodes);
      built = true;
    }
    const on = rows.find((r) => r.on);
    const lit = rows.find((r) => r.lit);
    c.on = on ? keep.get(on.key).node : null;
    c.lit = lit ? keep.get(lit.key).node : null;
    return { built, onKey: on?.key ?? null };
  }

  function paint(m) {
    src.box.replaceChildren(...m.src);
    dst.box.replaceChildren(...m.dst);
    const want = m.steps.map((x) => x.s);
    let moved = false; // a column came or went: every list and wire is laid out again
    for (const s of [...cols.keys()]) {
      if (want.includes(s)) continue;
      dropCol(s);
      moved = true;
    }
    const glides = [];
    let prev = src.col;
    for (const x of m.steps) {
      let c = cols.get(x.s);
      if (!c) {
        c = addCol(x.s);
        moved = true;
      }
      if (prev.nextSibling !== c.col) prev.after(c.col);
      prev = c.col;
      if (c.headSig !== x.head.sig) {
        c.head.replaceChildren(...x.head.make());
        c.headSig = x.head.sig;
      }
      c.list.setAttribute('aria-label', x.label);
      c.col.classList.toggle('sode-tiepick__step--focus', x.s === m.focus);
      const { built, onKey } = paintRows(c, x.rows);
      if (built && !moved) pad(c);
      if (onKey !== c.onKey) {
        c.onKey = onKey;
        glides.push(x.s);
      }
    }
    order = want;
    while (segs.length > order.length + 1) for (const p of segs.pop().paths) p.remove();
    while (segs.length < order.length + 1) segs.push({ paths: STROKES.map((cls) => cableG.appendChild(svg('path', cls))), key: null });
    const was = focus;
    focus = m.focus;
    // Only the step that the person moved glides. A later step that follows it snaps, so its chosen row never jumps
    // away and glides back.
    if (moved) {
      wires.setAttribute('width', map.scrollWidth);
      wires.setAttribute('height', map.clientHeight);
      for (const c of cols.values()) pad(c);
      for (const s of order) center(s, true);
    } else for (const s of glides) center(s, !m.user || s !== m.focus);
    // A wire's key names its two ends, so it draws in only when one of them changes.
    const keyOf = (k) => (k < 0 ? 'src' : k >= order.length ? 'dst' : `${order[k]}:${cols.get(order[k]).lit ? cols.get(order[k]).onKey : ''}`);
    // A new wire draws in. A wire that had ends slides them to the new row.
    segs.forEach((seg, k) => {
      const key = `${keyOf(k - 1)}|${keyOf(k)}`;
      if (seg.key === key || m.quiet) setSeg(k);
      else if (seg.last && !calm()) slide(k);
      else drawSeg(k);
      seg.key = key;
    });
    if (focus !== was && focus >= 0) showStep(focus, !m.user);
    for (const s of order) drawBranches(s);
    // The grey branches move to the step with the keys: they fade in there, so the change does not flash.
    const fresh = focus !== was && m.user && cols.get(focus)?.branch;
    if (fresh && !calm()) {
      fresh.classList.remove('sode-tiepick__fade');
      void fresh.getBoundingClientRect();
      fresh.classList.add('sode-tiepick__fade');
    }
    if (!watching) {
      ro.observe(scroll);
      watching = true;
    }
  }

  function stop() {
    ro.disconnect();
    watching = false;
    cancelAnimationFrame(frame);
    frame = 0;
    cancelAnimationFrame(moving);
    moving = 0;
    for (const seg of segs) seg.move = null;
    for (const c of cols.values()) cancelAnimationFrame(c.frame);
  }

  // reset empties the map for the next open.
  function reset() {
    stop();
    for (const s of [...cols.keys()]) dropCol(s);
    for (const seg of segs) for (const p of seg.paths) p.remove();
    cols = new Map();
    order = [];
    segs = [];
    focus = -1;
    scroll.scrollLeft = 0;
  }

  return { node: scroll, paint, reset, stop, layout };
}
