// SPDX-License-Identifier: Unlicense
// Arm-then-fire for [data-guard] (and its alias [data-agent-confirm]).
// The first press arms the control and says what it does; a second press
// within --bl-guard-window fires it. Escape, blur or a press elsewhere
// disarms. Without this script a guarded control fires on the first press
// and only shows its shield mark.
// Never arms or fires: a disabled or aria-disabled control. A link arms on
// the first click and follows its href on the second.
(() => {
  const SELECTOR = "[data-guard], [data-agent-confirm]";
  let armed = null;  // { el, msg, bar, timer, describedby }

  // One live region for the page. A region that is inserted already
  // holding its text is often not read, so this one exists first and
  // only its text changes.
  let live = null;
  function say(text) {
    if (!live) {
      live = document.createElement("div");
      live.className = "bl-sr-only";
      live.setAttribute("role", "status");
      document.body.append(live);
    }
    live.textContent = text;
  }

  const sentence = (el) => el.dataset.guard || el.dataset.agentConfirm || "";

  function windowMs(el) {
    const raw = getComputedStyle(el).getPropertyValue("--bl-guard-window").trim();
    const n = parseFloat(raw);
    if (!Number.isFinite(n)) return 3000;
    return raw.endsWith("ms") ? n : n * 1000;
  }

  // Minimum gap between arm and fire. A held key or a double tap lands
  // inside it; a person who has read the message does not.
  function delayMs(el) {
    const raw = getComputedStyle(el).getPropertyValue("--bl-guard-delay").trim();
    const n = parseFloat(raw);
    if (!Number.isFinite(n)) return 400;
    return raw.endsWith("ms") ? n : n * 1000;
  }

  const isBlocked = (el) => el.disabled || el.getAttribute("aria-disabled") === "true";

  const touch = matchMedia("(pointer: coarse)");

  function place(msg, el) {
    const r = el.getBoundingClientRect();
    const gap = 8;
    msg.style.left = `${Math.max(gap, Math.min(r.left, innerWidth - msg.offsetWidth - gap))}px`;
    const below = r.bottom + gap;
    const above = r.top - msg.offsetHeight - gap;
    // A finger covers the space below the control.
    const useAbove = touch.matches ? above >= 0 : below + msg.offsetHeight > innerHeight;
    msg.style.top = `${useAbove ? above : below}px`;
  }

  function disarm() {
    if (!armed) return;
    const { el, msg, bar, timer, describedby } = armed;
    armed = null;
    clearTimeout(timer);
    el.removeAttribute("data-guard-armed");
    if (describedby === null) el.removeAttribute("aria-describedby");
    else el.setAttribute("aria-describedby", describedby);
    say("");
    msg.remove();
    bar.remove();
  }

  function arm(el) {
    disarm();
    const msg = document.createElement("div");
    msg.className = "bl-tip";
    msg.id = `guard-msg-${Date.now()}`;
    msg.textContent = `Press again to confirm. ${sentence(el)}`;
    const bar = document.createElement("span");
    bar.dataset.guardBar = "";
    bar.setAttribute("aria-hidden", "true");
    document.body.append(msg);
    el.append(bar);
    const describedby = el.getAttribute("aria-describedby");
    el.setAttribute("data-guard-armed", "");
    el.setAttribute("aria-describedby", describedby ? `${describedby} ${msg.id}` : msg.id);
    place(msg, el);
    say(msg.textContent);
    armed = { el, msg, bar, timer: setTimeout(disarm, windowMs(el)), describedby, at: performance.now() };
  }

  // Capture phase, so the app's own click handler never sees the arming press.
  document.addEventListener("click", (e) => {
    const el = e.target.closest(SELECTOR);
    if (!el) { if (armed) disarm(); return; }
    if (isBlocked(el)) {
      // The app's handler must not see this click either.
      e.preventDefault();
      e.stopImmediatePropagation();
      if (armed) disarm();
      return;
    }
    if (armed && armed.el === el) {
      // A double-click, a key repeat or a fast second tap is not a deliberate
      // second press. Time alone decides: the OS counts a click 0.4 to 0.5 s
      // later as a double-click (detail 2), and that press is deliberate.
      if (performance.now() - armed.at < delayMs(el)) {
        e.preventDefault();
        e.stopImmediatePropagation();
        return;
      }
      disarm();
      return;
    }
    e.preventDefault();
    e.stopImmediatePropagation();
    arm(el);
  }, true);

  // Enter on a button or link clicks on every repeat. Stopping the repeat
  // keydown stops that click. Only Enter: a held Tab or arrow must still move.
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") disarm();
    else if (e.repeat && e.key === "Enter" && e.target.closest?.(SELECTOR)) { e.preventDefault(); e.stopImmediatePropagation(); }
  }, true);
  document.addEventListener("focusout", (e) => { if (armed && e.target === armed.el) disarm(); });
  addEventListener("scroll", () => armed && place(armed.msg, armed.el), true);
  addEventListener("resize", () => armed && place(armed.msg, armed.el));
})();
