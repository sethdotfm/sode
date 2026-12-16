// SPDX-License-Identifier: Unlicense
// Steps a .bl-number-wrap field when its drawn up/down pair is pressed, with
// hold-to-repeat. Keys and the wheel stay native. Load at the end of <body>;
// without it bl.css shows the native spinner instead of the drawn pair.
(() => {
  document.documentElement.dataset.blStepper = "";

  const DELAY = 400;  // ms before a held press starts repeating
  const REPEAT = 60;  // ms between repeats

  // The hit zone is the input's right padding, where bl.css draws the pair.
  function zone(input, e) {
    const r = input.getBoundingClientRect();
    const pad = parseFloat(getComputedStyle(input).paddingRight) || 0;
    if (e.clientX < r.right - pad) return 0;
    return e.clientY < r.top + r.height / 2 ? 1 : -1;
  }

  const target = (e) => {
    const input = e.target.closest?.(".bl-number-wrap > input[type=number]");
    return input && !input.disabled && !input.readOnly ? input : null;
  };

  function step(input, dir) {
    const before = input.value;
    try {
      dir > 0 ? input.stepUp() : input.stepDown();
    } catch {
      // step="any" throws: move by one.
      input.value = (parseFloat(input.value) || 0) + dir;
    }
    if (input.value !== before) input.dispatchEvent(new Event("input", { bubbles: true }));
    return input.value !== before;
  }

  let held = null;  // { input, timer, changed }

  function release() {
    if (!held) return;
    clearTimeout(held.timer);
    if (held.changed) held.input.dispatchEvent(new Event("change", { bubbles: true }));
    held = null;
  }

  document.addEventListener("pointerdown", (e) => {
    if (e.button !== 0) return;
    const input = target(e);
    const dir = input && zone(input, e);
    if (!dir) return;
    e.preventDefault();  // keep the caret and selection where they were
    input.focus();
    release();
    held = { input, changed: step(input, dir) };
    const again = () => {
      if (step(input, dir)) held.changed = true;
      held.timer = setTimeout(again, REPEAT);
    };
    held.timer = setTimeout(again, DELAY);
  });

  for (const type of ["pointerup", "pointercancel", "blur"]) {
    document.addEventListener(type, release, true);
  }

  // Can't style part of an input, so the pointer cursor is set by hand.
  document.addEventListener("pointermove", (e) => {
    const input = target(e);
    if (input) input.style.cursor = zone(input, e) ? "pointer" : "";
  });
})();
