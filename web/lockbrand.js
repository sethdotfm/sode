// The lock screen's site name: its flight from the page's own heading and its fit on a phone (lock.js).
import { layout } from './layout.js';
import { liftFrom, shouldFly, brandFrames } from './lockrules.js';

// A page header's title flies from its site name (panelsbar.js barTitle), not from the whole title.
const logo = () =>
  [...document.querySelectorAll('.sode-m__mark, .sode-bar__site, .sode-panels__title:not(:has(.sode-bar__site))')].find(
    (e) => e.getBoundingClientRect().width > 0,
  );
// The kit's arrival and exit times (0 under reduced motion) time the Lock's way in and its way out (lock.css).
const calmMotion = matchMedia('(prefers-reduced-motion: reduce)');
const token = (name) => (calmMotion.matches ? 0 : parseFloat(getComputedStyle(document.documentElement).getPropertyValue(name)) || 0);
export const motionMs = () => token('--bl-motion-enter');
export const exitMs = () => token('--bl-motion-exit');

// Every run starts from the brand at rest with its own keyframes, so it restarts reliably. A CSS transition
// measured during the last run does not. Flies only when shouldFly, else the logo fades with the overlay.
export function moveBrand(brand, dir) {
  for (const a of brand.getAnimations()) a.cancel();
  const ms = dir === 'in' ? motionMs() : exitMs();
  if (!ms || !brand.animate) return;
  const from = logo()?.getBoundingClientRect();
  const fly = !logo()?.closest('.sode-log__title') && shouldFly(from, window.scrollY, window.innerHeight); // /log's heading is text: it fades, not scales
  const t = fly ? liftFrom(from, brand.getBoundingClientRect()) : { x: 0, y: 0, scale: 1 };
  brand.animate(brandFrames(dir, fly, t), {
    duration: ms,
    easing: dir === 'in' ? 'cubic-bezier(0.2, 0, 0, 1)' : 'cubic-bezier(0.4, 0, 0.2, 1)',
    fill: dir === 'out' ? 'forwards' : 'none',
  });
}

// A site name wider than the screen scales down to one line (under 1.25rem it wraps instead).
// Phone only.
export function fitBrand(root, brand) {
  brand.style.fontSize = '';
  brand.style.whiteSpace = '';
  if (layout() !== 'phone') return;
  const cs = getComputedStyle(root);
  const room = root.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight);
  brand.style.whiteSpace = 'nowrap';
  const w = brand.getBoundingClientRect().width;
  if (w <= room) return;
  const size = (parseFloat(getComputedStyle(brand).fontSize) * (room - 1)) / w;
  const min = 1.25 * parseFloat(getComputedStyle(document.documentElement).fontSize);
  if (size >= min) brand.style.fontSize = `${size}px`;
  else {
    brand.style.whiteSpace = '';
    brand.style.fontSize = `${min}px`;
  }
}
