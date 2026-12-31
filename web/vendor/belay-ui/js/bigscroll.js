// SPDX-License-Identifier: Unlicense
// Big scroll bars for [data-bl-bigscroll] scrollers. Firefox cannot size a
// native bar and macOS hides overlay bars until a scroll, so the script draws
// a track and thumb next to the scroller and CSS hides the native bar. Load
// as a classic <script> at the end of <body>. Without it the native bar stays.
// The phone layout (data-bl-layout="phone" on <html>) keeps native bars.
(() => {
  const PAGE = 0.9;      // a track press pages by this much of the view, so a line stays in sight
  const HOLD_MS = 350;   // a held press starts to repeat after this
  const REPEAT_MS = 60;
  const LINE_PX = 40;    // wheel deltaMode 1 (lines)
  const SELECTOR = "[data-bl-bigscroll]";
  const root = document.documentElement;
  const bars = new WeakMap();   // scroller -> its handle
  const owners = new WeakMap(); // bar or corner -> its scroller
  const live = new Set();       // every handle, for a layout or scale change

  // Geometry. All lengths are px along the bar's axis.
  function thumbFor(view, content, track, min) {
    if (content <= view || track <= 0) return { len: track, travel: 0 };
    const len = Math.min(track, Math.max(min, Math.round((track * view) / content)));
    return { len, travel: track - len };
  }
  function thumbAt(pos, max, travel) {
    if (max <= 0 || travel <= 0) return 0;
    return Math.round((Math.min(max, Math.max(0, pos)) / max) * travel);
  }
  // Maps through travel, not track, so a long drag reaches both ends with a least-size thumb.
  function dragTo(from, moved, max, travel) {
    if (travel <= 0) return from;
    return Math.min(max, Math.max(0, from + (moved * max) / travel));
  }
  function pageDir(at, start, len) {
    if (at < start) return -1;
    if (at >= start + len) return 1;
    return 0;
  }
  // A sideways bar takes the vertical wheel too, so a mouse with one wheel can move it.
  function wheelPx(dx, dy, mode, axis, page) {
    const d = axis === "x" ? dx || dy : dy;
    if (mode === 1) return d * LINE_PX;
    if (mode === 2) return d * page;
    return d;
  }

  const phone = () => root.dataset.blLayout === "phone";
  const isPage = (el) => el === root || el === document.body || el === document.scrollingElement;

  // The scroller's padding box top left, in the containing block of node (its sibling).
  function origin(scroller, node) {
    let t = scroller.offsetTop + scroller.clientTop;
    let l = scroller.offsetLeft + scroller.clientLeft;
    const box = node.offsetParent;
    // A host with display: contents puts the bar's containing block elsewhere.
    if (box && box !== scroller.offsetParent) {
      const sr = scroller.getBoundingClientRect();
      const br = box.getBoundingClientRect();
      t = sr.top - br.top - box.clientTop + box.scrollTop + scroller.clientTop;
      l = sr.left - br.left - box.clientLeft + box.scrollLeft + scroller.clientLeft;
    }
    return [t, l];
  }

  function setStyle(s, prop, v) {
    if (s[prop] !== v) s[prop] = v;
  }

  // The scroller's inner corner radii in px. A native bar is clipped to them;
  // a drawn bar is a sibling, so it copies them or pokes out of a round corner.
  function radii(scroller) {
    const cs = getComputedStyle(scroller);
    const r = (corner, a, b) => `${Math.max(0, parseFloat(cs[`border${corner}Radius`]) - Math.max(parseFloat(cs[`border${a}Width`]), parseFloat(cs[`border${b}Width`])) || 0)}px`;
    return { tl: r("TopLeft", "Top", "Left"), tr: r("TopRight", "Top", "Right"), br: r("BottomRight", "Bottom", "Right"), bl: r("BottomLeft", "Bottom", "Left") };
  }
  const ROUND = { tl: "borderTopLeftRadius", tr: "borderTopRightRadius", br: "borderBottomRightRadius", bl: "borderBottomLeftRadius" };
  // Rounds the named corners of node to the scroller's and squares the rest.
  function round(node, rad, corners) {
    for (const k of Object.keys(ROUND)) setStyle(node.style, ROUND[k], corners.includes(k) ? rad[k] : "");
  }

  // One bar on one axis. decide() sets whether it shows and its gutter.
  // draw(other) places it, shorter by other's thickness while other shows.
  function track(scroller, axis, little, page, rtl) {
    const y = axis === "y";
    const thumb = document.createElement("div");
    thumb.className = "bl-bigscroll__thumb";
    const bar = document.createElement("div");
    // Literal class names: tools/classes.mjs looks for them in this file.
    bar.className = ["bl-bigscroll", y ? "bl-bigscroll--y" : "bl-bigscroll--x",
      page ? "bl-bigscroll--page" : "", little ? "bl-bigscroll--little" : ""].filter(Boolean).join(" ");
    // Pointer only: keys already scroll, so the bar stays out of tab order and screen readers.
    bar.setAttribute("aria-hidden", "true");
    bar.hidden = true;
    bar.append(thumb);
    if (page) document.body.append(bar);
    else scroller.after(bar);

    let geo = null; // { track, len, travel, max } from the last layout read
    let at = -1;
    let laid = false;
    const flip = !y && rtl; // RTL scrollLeft runs from 0 down to -max

    const view = () => (y ? scroller.clientHeight : scroller.clientWidth);
    const content = () => (y ? scroller.scrollHeight : scroller.scrollWidth);
    const pos = () => (y ? scroller.scrollTop : flip ? -scroller.scrollLeft : scroller.scrollLeft);
    // instant: the kit's smooth root scroll would make a drag lag behind the pointer.
    const setPos = (v) => scroller.scrollTo(y ? { top: v, behavior: "instant" } : { left: flip ? -v : v, behavior: "instant" });

    const part = { axis, bar, want: false, thick: 0, decide, draw, move, stop, repad };

    function place(cut, rad) {
      if (page) return;
      const [t, l] = origin(scroller, bar);
      const s = bar.style;
      const end = rtl ? "l" : "r";
      const start = rtl ? "r" : "l";
      if (y) round(bar, rad, cut ? [`t${end}`] : [`t${end}`, `b${end}`]);
      else round(bar, rad, cut ? [`b${start}`] : ["bl", "br"]);
      if (y) {
        setStyle(s, "top", `${t}px`);
        setStyle(s, "left", `${rtl ? l : l + scroller.clientWidth - part.thick}px`);
        setStyle(s, "height", `${scroller.clientHeight - cut}px`);
      } else {
        setStyle(s, "top", `${t + scroller.clientHeight - part.thick}px`);
        setStyle(s, "left", `${rtl ? l + cut : l}px`);
        setStyle(s, "width", `${scroller.clientWidth - cut}px`);
      }
    }

    // The gutter is the bar's own room, so the thumb never covers the end of a row.
    // The app's CSS keeps the room itself with data-bl-bigscroll-room.
    const side = y ? "paddingInlineEnd" : "paddingBlockEnd";
    const width = little ? "var(--bl-bigscroll-w-little)" : "var(--bl-bigscroll-w)";
    const ownRoom = () => page || scroller.hasAttribute("data-bl-bigscroll-room");
    // The own padding is read again each time: it is px here and changes with scale and density.
    function pad() {
      scroller.style[side] = "";
      scroller.style[side] = `calc(${getComputedStyle(scroller)[side]} + ${width})`;
    }
    function gutter(on) {
      if (on === laid) return;
      laid = on;
      if (ownRoom()) return;
      if (on) pad();
      else scroller.style[side] = "";
    }
    function repad() {
      if (laid && !ownRoom()) pad();
    }

    function decide(shown) {
      // overflow: visible lets the content out whole: no bar, no gutter.
      part.want = shown && content() - view() > 1 &&
        (page || getComputedStyle(scroller)[y ? "overflowY" : "overflowX"] !== "visible");
      gutter(part.want);
      if (bar.hidden !== !part.want) bar.hidden = !part.want;
      if (!part.want) geo = null;
    }

    // other can be drawn after this bar, so its thickness is read here.
    function draw(other, rad) {
      if (!part.want) return;
      part.thick = y ? bar.offsetWidth : bar.offsetHeight;
      place(other?.want ? (y ? other.bar.offsetHeight : other.bar.offsetWidth) : 0, rad);
      const len = y ? bar.clientHeight : bar.clientWidth;
      const min = parseFloat(getComputedStyle(thumb)[y ? "minHeight" : "minWidth"]) || 0;
      const t = thumbFor(view(), content(), len, min);
      setStyle(thumb.style, y ? "height" : "width", `${t.len}px`);
      geo = { track: len, len: t.len, travel: t.travel, max: content() - view() };
      at = -1;
      move();
    }

    function move() {
      if (!geo) return;
      const off = thumbAt(pos(), geo.max, geo.travel);
      if (off === at) return;
      at = off;
      thumb.style.transform = y ? `translateY(${off}px)` : `translateX(${flip ? -off : off}px)`;
    }

    // pointerdown and mousedown both keep focus where it is, so an open list stays open.
    let drag = null;
    let hold = 0;
    const along = (e) => {
      const r = bar.getBoundingClientRect();
      if (y) return e.clientY - r.top;
      return flip ? r.right - e.clientX : e.clientX - r.left;
    };
    function pageStep(pt) {
      if (!geo) return false;
      const d = pageDir(pt, at, geo.len);
      if (!d) return false;
      setPos(pos() + d * view() * PAGE);
      return true;
    }
    function stopHold() {
      clearTimeout(hold);
      hold = 0;
    }
    function onDown(e) {
      e.preventDefault();
      e.stopPropagation();
      if (e.button !== 0 || !geo) return;
      bar.setPointerCapture(e.pointerId);
      const pt = along(e);
      if (e.target === thumb) {
        drag = { from: pos(), start: pt, pt };
        bar.classList.add("bl-bigscroll--drag");
        return;
      }
      drag = { pt };
      if (!pageStep(pt)) return;
      const again = () => {
        if (drag && pageStep(drag.pt)) hold = setTimeout(again, REPEAT_MS);
      };
      hold = setTimeout(again, HOLD_MS);
    }
    function onMove(e) {
      if (!drag) return;
      drag.pt = along(e);
      if (drag.from !== undefined && geo) setPos(dragTo(drag.from, drag.pt - drag.start, geo.max, geo.travel));
    }
    function onUp() {
      drag = null;
      stopHold();
      bar.classList.remove("bl-bigscroll--drag");
    }
    const swallow = (e) => {
      e.preventDefault();
      e.stopPropagation();
    };
    // Over the window's edge the wheel reaches the page by itself; next to an element it does not.
    function onWheel(e) {
      // A pinch arrives as a wheel with ctrlKey: leave it to the browser's zoom.
      if (page || e.ctrlKey) return;
      e.preventDefault();
      setPos(pos() + wheelPx(e.deltaX, e.deltaY, e.deltaMode, axis, view()));
    }

    bar.addEventListener("pointerdown", onDown);
    bar.addEventListener("pointermove", onMove);
    bar.addEventListener("pointerup", onUp);
    bar.addEventListener("pointercancel", onUp);
    bar.addEventListener("lostpointercapture", onUp);
    bar.addEventListener("mousedown", swallow);
    bar.addEventListener("click", swallow);
    bar.addEventListener("wheel", onWheel, { passive: false });

    function stop() {
      stopHold();
      gutter(false);
      bar.remove();
    }
    return part;
  }

  // axis: "y" (default), "x" or "xy". size: "big" (default) or "little". watch:
  // an element to observe for size changes instead of a subtree observer, for
  // a scroller that redraws its rows at each scroll. The page is always big, y.
  function attach(el, { axis, size, watch } = {}) {
    const page = isPage(el);
    const scroller = page ? document.scrollingElement || root : el;
    const had = bars.get(scroller);
    if (had) return had;
    if (!page && !scroller.parentElement?.isConnected) return null;
    const ax = page ? "y" : ["x", "y", "xy"].includes(axis) ? axis : "y";
    const little = !page && size === "little";
    const rtl = getComputedStyle(scroller).direction === "rtl";
    scroller.setAttribute("data-bl-bigscroll-ready", "");
    if (!page && getComputedStyle(scroller.parentElement).position === "static") scroller.parentElement.classList.add("bl-bigscroll-host");

    // y first: its gutter can make the x axis overflow.
    const parts = (ax === "xy" ? ["y", "x"] : [ax]).map((a) => track(scroller, a, little, page, rtl));
    const py = parts.find((p) => p.axis === "y");
    const px = parts.find((p) => p.axis === "x");
    let corner = null;
    if (py && px) {
      corner = document.createElement("div");
      corner.className = "bl-bigscroll__corner";
      corner.setAttribute("aria-hidden", "true");
      corner.hidden = true;
      scroller.after(corner);
      owners.set(corner, scroller);
    }
    for (const p of parts) owners.set(p.bar, scroller);

    let raf = 0;
    let sized = "";
    function layout() {
      raf = 0;
      // Scale or density changed: the gutters hold an old px padding.
      const key = `${getComputedStyle(root).fontSize} ${getComputedStyle(scroller).fontSize} ${root.dataset.density}`;
      if (key !== sized) {
        if (sized) for (const p of parts) p.repad();
        sized = key;
      }
      const shown = !phone() && (page || scroller.getClientRects().length > 0);
      for (const p of parts) p.decide(shown);
      // The x gutter can make the y axis overflow in turn.
      if (corner) py.decide(shown);
      const rad = page ? null : radii(scroller);
      for (const p of parts) p.draw(p === py ? px : py, rad);
      if (!corner) return;
      const both = py.want && px.want;
      if (corner.hidden !== !both) corner.hidden = !both;
      if (!both) return;
      const [t, l] = origin(scroller, corner);
      const s = corner.style;
      round(corner, rad, [rtl ? "bl" : "br"]);
      setStyle(s, "top", `${t + scroller.clientHeight - px.thick}px`);
      setStyle(s, "left", `${rtl ? l : l + scroller.clientWidth - py.thick}px`);
      setStyle(s, "width", `${py.thick}px`);
      setStyle(s, "height", `${px.thick}px`);
    }
    const update = () => {
      if (!raf) raf = requestAnimationFrame(layout);
    };
    let moving = 0;
    const onScroll = () => {
      if (!moving) moving = requestAnimationFrame(() => {
        moving = 0;
        for (const p of parts) p.move();
      });
    };

    const target = page ? window : scroller;
    target.addEventListener("scroll", onScroll, { passive: true });
    // A sticky scroller moves with the page with no resize.
    const sticky = !page && getComputedStyle(scroller).position === "sticky";
    if (sticky) window.addEventListener("scroll", update, { passive: true });
    // The bars are rem, so a scale change resizes them and this sees it.
    const ro = new ResizeObserver(update);
    for (const p of parts) ro.observe(p.bar);
    let mo = null;
    if (page) {
      // The body is often one window high with the page overflowing it, so its children are watched.
      const look = () => {
        for (const c of document.body.children) ro.observe(c);
        update();
      };
      mo = new MutationObserver(look);
      mo.observe(document.body, { childList: true });
      look();
      window.addEventListener("resize", update);
    } else {
      ro.observe(scroller);
      ro.observe(scroller.parentElement);
      if (watch) ro.observe(watch);
      else {
        // Rows added to a capped list change scrollHeight with no resize of the list.
        mo = new MutationObserver(update);
        mo.observe(scroller, { childList: true, subtree: true, attributes: true, attributeFilter: ["style", "hidden"] });
      }
    }
    update();

    function stop() {
      if (bars.get(scroller) !== handle) return;
      bars.delete(scroller);
      live.delete(handle);
      cancelAnimationFrame(raf);
      cancelAnimationFrame(moving);
      ro.disconnect();
      mo?.disconnect();
      target.removeEventListener("scroll", onScroll);
      if (sticky) window.removeEventListener("scroll", update);
      if (page) {
        window.removeEventListener("resize", update);
        root.removeAttribute("data-bl-bigscroll-ready");
      }
      for (const p of parts) p.stop();
      corner?.remove();
      scroller.removeAttribute("data-bl-bigscroll-ready");
    }
    // room(): the px that the bars take inside the client box now.
    const room = () => ({ end: py?.want ? py.thick : 0, bottom: px?.want ? px.thick : 0 });
    // now() lays out at once, for a caller that reads room() next.
    const now = () => {
      cancelAnimationFrame(raf);
      layout();
    };
    const handle = { update, now, stop, room, bar: parts[0].bar };
    bars.set(scroller, handle);
    live.add(handle);
    return handle;
  }

  const fromAttr = (el) => {
    const [axis, size] = (el.getAttribute("data-bl-bigscroll") || "").trim().split(/\s+/);
    return attach(el, { axis: axis || "y", size });
  };
  const scan = (n) => {
    if (n.matches(SELECTOR)) fromAttr(n);
    if (n.firstElementChild) for (const m of n.querySelectorAll(SELECTOR)) fromAttr(m);
  };
  const drop = (n) => {
    bars.get(n)?.stop();
    if (n.firstElementChild) for (const m of n.querySelectorAll("[data-bl-bigscroll-ready]")) bars.get(m)?.stop();
  };

  function start() {
    if (root.matches(SELECTOR) || document.body.matches(SELECTOR)) attach(root);
    scan(document.body);
    // The page bar, the phone layout, scale and density: each bar lays out again.
    new MutationObserver(() => {
      for (const h of live) h.update();
      if (root.matches(SELECTOR)) attach(root);
      else if (!document.body.matches(SELECTOR)) bars.get(document.scrollingElement || root)?.stop();
    }).observe(root, { attributes: true, attributeFilter: ["data-bl-bigscroll", "data-bl-layout", "data-density", "data-scale", "style"] });
    new MutationObserver((list) => {
      for (const r of list) {
        if (r.type === "attributes") {
          if (r.target.matches(SELECTOR)) fromAttr(r.target);
          else bars.get(r.target)?.stop();
          continue;
        }
        for (const n of r.removedNodes) {
          if (n.nodeType !== 1 || n.isConnected) continue;
          // A host that redraws its children can take the bar and keep the scroller.
          const s = owners.get(n);
          if (s?.isConnected && bars.has(s)) {
            s.after(n);
            bars.get(s).update();
          } else drop(n);
        }
        for (const n of r.addedNodes) {
          if (n.nodeType === 1 && n.isConnected && !owners.has(n)) scan(n);
        }
      }
    }).observe(document.body, { childList: true, subtree: true, attributes: true, attributeFilter: ["data-bl-bigscroll"] });
  }

  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", start);
  else start();

  window.blBigScroll = { attach, get: (el) => bars.get(isPage(el) ? document.scrollingElement || root : el) || null };
})();
