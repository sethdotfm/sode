// The search tools of History, held in place. They are sticky while a search runs. A press on one of them moves none
// (AGENTS.md, Buttons stay in place), since the list goes to its match under the tools. The rules are in
// historystickrules.js.
import { on, onFirst } from './core.js';
import { searchActive, narrowed } from './history.js';
import { stepScroll, homeScroll } from './historystickrules.js';

const CALM = matchMedia('(prefers-reduced-motion: reduce)');
// The kit panel's fill, only while something that comes after the tools is under them.
const FILL = ['bl-panel', 'bl-panel--flush'];
// For a browser without the scrollend event. Keep in step with historyfound.js.
const SCROLL_MAX_MS = 1000;
const SLACK = 1; // px: a scroll position is a whole pixel, and a place in the page is not

export function stickTools(tools) {
  const box = tools.parentElement;
  const thread = tools.closest('.sode-m__thread');
  const scroller = () => thread || document.scrollingElement;
  const shown = () => tools.getClientRects().length > 0;
  // Pixels. top is the sticky place in the scroller, null for its top.
  let top = null;

  // The scroll that a step is on its way to. It needs its room until it is there.
  let goal = null;
  let goalTimer = 0;

  // The least height of the section, so that a shorter list does not move the page.
  let room = null;

  const view = () => {
    const r = thread?.getBoundingClientRect();
    return r
      ? { from: r.top, end: r.height, base: 0 }
      : { from: 0, end: innerHeight, base: parseFloat(getComputedStyle(document.documentElement).getPropertyValue('--sode-down-h')) || 0 };
  };
  const placeOf = (n) => n.getBoundingClientRect().top - view().from;
  // The tools' own place with no scroll. Sticky does not change their size, so nothing else moves while it is off.
  const natural = () => {
    const was = tools.hasAttribute('data-stick');
    tools.removeAttribute('data-stick');
    const y = placeOf(tools) + scroller().scrollTop;
    tools.toggleAttribute('data-stick', was);
    return y;
  };
  const setTop = (px) => {
    top = px;
    if (px === null) tools.style.removeProperty('--sode-stick-top');
    else tools.style.setProperty('--sode-stick-top', `${px}px`);
  };
  const setRoom = (px) => {
    room = px;
    if (px === null) box.style.removeProperty('--sode-stick-room');
    else box.style.setProperty('--sode-stick-room', `${px}px`);
  };
  // The section's height that lets the scroller stay at scroll.
  const roomFor = (scroll) => scroll + view().end - (placeOf(box) + scroller().scrollTop);

  function paint() {
    if (!shown()) return;
    const { bottom } = tools.getBoundingClientRect();
    const all = [...box.children];
    const under = all.slice(all.indexOf(tools) + 1).some((n) => n.getClientRects().length && n.getBoundingClientRect().top < bottom - 1);
    for (const c of FILL) tools.classList.toggle(c, under && tools.hasAttribute('data-stick'));
  }

  // Before a change of the search is drawn: the tools hold where they show now, and the page keeps its height.
  let settling = false;
  onFirst('search', () => {
    if (settling || !shown()) return;
    const y = placeOf(tools);
    const { base, end } = view();
    if (y >= base && y < end) setTop(y);
    setRoom(Math.max(room ?? 0, roomFor(scroller().scrollTop)));
    settling = true;
    // After the list is drawn, and before the next frame.
    queueMicrotask(settle);
  });
  const lastBottom = () => Math.max(...[...box.children].filter((n) => n !== tools && n.getClientRects().length).map((n) => n.getBoundingClientRect().bottom));
  function home() {
    scroller().scrollTo({ top: homeScroll({ natural: natural(), y: placeOf(tools) }), behavior: 'instant' });
  }
  function settle() {
    settling = false;
    if (!shown()) return;
    // The list of a Filter or of no search starts again under the tools. So does one that is all over them.
    if (!searchActive() || narrowed() || lastBottom() <= tools.getBoundingClientRect().bottom) home();
    // At their own place they need no hold, so a scroll by hand takes them to the top.
    if (goal === null && natural() - scroller().scrollTop >= placeOf(tools) - SLACK) setTop(null);
    follow();
  }

  // The scroll of a person, or of a step. The room gets smaller as the page scrolls up, which moves nothing. The height of
  // the list does not say when it can go: rowguard.js can hold back the draw of a shorter list.
  function follow() {
    if (room !== null) {
      const need = roomFor(Math.max(scroller().scrollTop, goal ?? 0));
      if (scroller().scrollTop <= 0 && !goal) setRoom(null);
      else if (need < room) setRoom(need);
    }
    // With no search, the tools let go when they are at their own place, so they do not jump.
    if (!searchActive() && tools.hasAttribute('data-stick') && natural() - scroller().scrollTop >= placeOf(tools) - SLACK) {
      tools.removeAttribute('data-stick');
      setTop(null);
    }
    paint();
  }
  // Capture, since the phone scrolls its thread and not the page.
  document.addEventListener('scroll', () => (tools.hasAttribute('data-stick') || room !== null) && follow(), { capture: true, passive: true });
  // A wheel or a finger stops a scroll that is on its way, and that gives a scrollend too.
  const arrived = () => {
    clearTimeout(goalTimer);
    if (goal === null) return;
    goal = null;
    follow();
  };
  document.addEventListener('scrollend', arrived, { capture: true, passive: true });
  // A lower window can end over the tools.
  addEventListener('resize', () => {
    if (top === null || !shown()) return;
    const { base, end } = view();
    setTop(Math.max(base, Math.min(top, end - tools.offsetHeight)));
    paint();
  });
  on('find', () => {
    if (searchActive()) tools.setAttribute('data-stick', '');
    paint();
  });

  // Scrolls to row, which is out of view or under the tools. keep: a box that must stay in view. The phone's boxes are in
  // the list's scroller, so a letter typed in one could scroll that box away. False when keep stops it.
  return function show(row, keep) {
    const { base, end } = view();
    const h = tools.offsetHeight;
    // A list that got shorter can be all over the tools. The scroll then starts at its first row, not in the empty room.
    if (lastBottom() <= tools.getBoundingClientRect().bottom) home();
    const at = scroller().scrollTop;
    const to = stepScroll({ y: placeOf(tools), h, base, end, natural: natural(), rowTop: placeOf(row) + at, rowH: row.offsetHeight });
    if (keep && to.scroll - at > keep.getBoundingClientRect().top - tools.getBoundingClientRect().bottom) return false;
    goal = Math.abs(to.scroll - at) > SLACK ? to.scroll : null;
    setTop(to.top);
    setRoom(Math.max(roomFor(at), roomFor(to.scroll)));
    scroller().scrollTo({ top: to.scroll, behavior: CALM.matches ? 'instant' : 'smooth' });
    clearTimeout(goalTimer);
    if (goal !== null) goalTimer = setTimeout(arrived, SCROLL_MAX_MS);
    return true;
  };
}
