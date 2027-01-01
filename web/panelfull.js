import { emit, icon, on, setTip } from './core.js';
import { followPanels, whoNow } from './panelshref.js';
import { headHidden, fullscreenWords, withKiosk, mayShape } from './panelchromerules.js';
import { kioskOf } from './panelrules.js';
import { enterFullscreen, exitFullscreen } from './panelfeel.js';
import { guardNext } from './pressguard.js';

// Remembered per browser. No value is Full width.
const KEY = 'sode-panel-full';

function setIcon(button, { icon: name, label }) {
  button.replaceChildren(icon(name));
  button.setAttribute('aria-label', label);
  setTip(button, label, 'end');
}

// paint is apply() in initChrome, which forces Full width where the button cannot show. stored() is the choice.
function initWidth(button, paint) {
  const set = (on) => {
    button.setAttribute('aria-pressed', String(on));
    paint();
  };
  // Its name is what it is while it is pressed.
  setIcon(button, { icon: 'chevrons-left-right', label: 'Full width' });
  let on = true;
  try {
    on = localStorage.getItem(KEY) !== '0';
  } catch {
    // Blocked storage only costs the memory of the choice.
  }
  button.addEventListener('click', (e) => {
    // Each cell changes its size, and a cell can come under the pointer.
    guardNext(e);
    on = !on;
    set(on);
    try {
      localStorage.setItem(KEY, on ? '1' : '0');
    } catch {
      // See above.
    }
  });
  return { stored: () => on, set: () => set(on) };
}

// A Buttons panel's grid is never higher than the window (panels.css). --sode-panel-chrome is the page height that is
// not the grid: all above it plus the page's bottom padding. Nothing above the grid takes its size from the grid, so
// the measure does not loop. Returns the measure, for a change that moves the grid without a resize.
function fitHeight(main, grid) {
  if (!grid) return () => {};
  const measure = () => {
    // A Grid panel's height does not come from this property, and on main it would restyle every crosspoint.
    if (grid.classList.contains('sode-gridpanel')) return;
    const top = grid.getBoundingClientRect().top - document.documentElement.getBoundingClientRect().top;
    const pad = parseFloat(getComputedStyle(main).paddingBottom) || 0;
    main.style.setProperty('--sode-panel-chrome', `${Math.ceil(top + pad)}px`);
  };
  const seen = new ResizeObserver(measure);
  for (const n of main.children) if (n !== grid) seen.observe(n);
  addEventListener('resize', measure);
  return measure;
}

// Follows the browser's own state: Esc leaves without a click here. Returns its stop.
export function initScreen(button) {
  if (!document.fullscreenEnabled) {
    button.hidden = true; // iOS Safari and embedded frames refuse it
    return () => {};
  }
  const sync = () => {
    const on = !!document.fullscreenElement;
    button.setAttribute('aria-pressed', String(on));
    setIcon(button, fullscreenWords(on));
  };
  sync();
  document.addEventListener('fullscreenchange', sync);
  button.addEventListener('click', () => (document.fullscreenElement ? exitFullscreen(document) : enterFullscreen(document)));
  return () => document.removeEventListener('fullscreenchange', sync);
}

// A Buttons panel's header holds the Lock bar after the Panels link (lock.js dockChip).
function holdLockBar(ui, on) {
  ui.head.classList.toggle('sode-panels__head--chip', on);
  emit('barMade');
}

// The header of a page whose panel cannot open. It has no panel, so no kiosk mode and no width.
export function refusedChrome(ui) {
  ui.head.prepend(ui.home);
  holdLockBar(ui, true);
}

// The panel's setting or #kiosk=1 in the address turns kiosk mode on, and nothing on the page turns it off (owner). The
// Kiosk button puts the flag in the address.
// apply() alone hides the header, the Panels link and the Lock bar.
export function initChrome(ui) {
  const width = initWidth(ui.full, () => apply());
  const fit = fitHeight(ui.main, ui.grid);
  initScreen(ui.screen);
  let panel = null; // until it is read, there is no kiosk mode, so a refusal shows under the header
  let titleBar = true;
  let grid = false;
  const apply = () => {
    const kiosk = !!panel && kioskOf(location.hash, panel);
    ui.head.hidden = headHidden(kiosk, titleBar);
    ui.home.hidden = kiosk;
    // The Panels link is in the header while it shows, as on the other pages. On a Buttons panel it goes
    // first, on a Grid panel in ui.tools (gridpanelheadview.js). ui.toolsShown is set where that group can show with the
    // header hidden. With no header it is the fixed link at the bottom left.
    const box = ui.tools || ui.head;
    const inHead = grid && ui.toolsShown ? ui.toolsShown(kiosk) : !ui.head.hidden;
    if (inHead !== box.contains(ui.home)) {
      if (!inHead) ui.main.append(ui.home);
      else if (grid) box.append(ui.home);
      else ui.head.prepend(ui.home);
    }
    holdLockBar(ui, inHead && !grid);
    ui.head.toggleAttribute('data-sode-named', !!panel && !grid);
    document.documentElement.toggleAttribute('data-sode-kiosk', kiosk); // hides the Lock bar too (panels.css)
    const mine = mayShape(whoNow(), panel);
    ui.kiosk.hidden = ui.full.hidden = !mine;
    // Where the Full width button does not show, the page is full width.
    ui.main.classList.toggle('sode-panels--full', width.stored() || !mine || ui.head.hidden);
    fit();
    return kiosk;
  };
  width.set();
  setIcon(ui.kiosk, { icon: 'monitor', label: 'Kiosk mode: to leave, remove kiosk=1 from the address' });
  ui.kiosk.addEventListener('click', (e) => {
    // The header goes, so a cell can come under the pointer.
    guardNext(e);
    // Not a new history entry, so Back does not leave kiosk mode. The full path, since the page has a <base>.
    history.replaceState(history.state, '', location.pathname + location.search + withKiosk(location.hash));
    apply();
  });
  addEventListener('hashchange', apply);
  followPanels(ui.home.querySelector('a'));
  on('access', () => apply());
  return {
    show(p, titleBarOn, gridPanel = false) {
      panel = p;
      titleBar = titleBarOn;
      grid = gridPanel;
      return apply();
    },
  };
}
