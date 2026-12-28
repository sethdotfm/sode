// The slider that sends on a phone: every Take there needs a drag, so a tap never sends. The Confirm sheet
// (mobileconfirm.js) and the tie confirm page (tieconfirm.js) use it. The look is base.css sode__slide.

// track and handle: the nodes. ready(): the slider can start now. done(): it came to its end.
export function slider({ track, handle, ready, done }) {
  let x0 = null; // where the finger started

  const maxX = () => track.clientWidth - handle.offsetWidth;
  const at = (e) => Math.max(0, Math.min(maxX(), e.clientX - x0));

  function set(x) {
    handle.style.transform = `translateX(${x}px)`;
    track.style.setProperty('--slide', `${x + handle.offsetWidth}px`);
    handle.setAttribute('aria-valuenow', String(Math.round((x / maxX()) * 100)));
  }

  // reset puts the slider at its start. A finger that still holds it does nothing more.
  function reset(locked) {
    x0 = null;
    track.classList.toggle('sode__slide--locked', locked);
    track.classList.remove('sode__slide--drag');
    set(0);
  }

  handle.addEventListener('pointerdown', (e) => {
    if (!ready()) return;
    x0 = e.clientX;
    handle.setPointerCapture(e.pointerId);
    track.classList.add('sode__slide--drag');
  });
  handle.addEventListener('pointermove', (e) => {
    if (x0 != null) set(at(e));
  });
  handle.addEventListener('pointerup', (e) => {
    if (x0 == null) return;
    const x = at(e);
    x0 = null;
    track.classList.remove('sode__slide--drag');
    if (x < maxX() * 0.9) return set(0);
    set(maxX());
    done();
  });
  // The browser took the pointer: that is no answer.
  handle.addEventListener('pointercancel', () => x0 != null && reset(false));
  handle.addEventListener('keydown', (e) => {
    if (!ready() || (e.key !== 'ArrowRight' && e.key !== 'End')) return;
    e.preventDefault();
    set(maxX());
    done();
  });

  return { reset, enable: () => track.classList.remove('sode__slide--locked') };
}
