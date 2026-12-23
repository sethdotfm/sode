// The panel chips on /panels and /panels/public: built-in properties that Sode reads from a panel's settings. Pure.
// Keep in step with directorySettings in internal/app/paneldirectory.go, which sends only what these read.
import { wantsFullscreen } from './panelfeel.js';
import { isGridPanel } from './gridpaneledges.js';

export const PANEL_CHIPS = Object.freeze([
  { id: 'kiosk', label: 'Kiosk mode', has: (p) => p.settings?.kiosk === true },
  // Keep the page in landscape also goes to full screen (panelfeel.js).
  { id: 'fullscreen', label: 'Full screen', has: (p) => wantsFullscreen(p.settings) },
  { id: 'landscape', label: 'Landscape', has: (p) => p.settings?.landscape === true },
  { id: 'wake', label: 'Stays awake', has: (p) => p.settings?.wake === true },
  { id: 'instant', label: 'Instant', has: (p) => p.settings?.mode === 'instant' },
  { id: 'grid', label: 'Grid panel', has: (p) => isGridPanel(p) },
]);

export const chipsOf = (panel) => PANEL_CHIPS.filter((c) => c.has(panel));

// Each pressed chip narrows the list: a panel shows when it has all of them.
export const withChips = (panels, pressed) => {
  const need = PANEL_CHIPS.filter((c) => pressed.includes(c.id));
  return need.length ? panels.filter((p) => need.every((c) => c.has(p))) : panels;
};

export const pressChip = (pressed, id) => (pressed.includes(id) ? pressed.filter((x) => x !== id) : [...pressed, id]);

// A chip that no panel has is disabled and keeps its room. A pressed one stays on, so a person can always turn it off.
// It reads every panel, not the filtered list, so a press never changes another chip.
export const chipStates = (panels, pressed) =>
  PANEL_CHIPS.map((c) => {
    const on = pressed.includes(c.id);
    return { id: c.id, label: c.label, on, disabled: !on && !panels.some(c.has) };
  });

// The empty line when the Find box or the chips leave no panel; '' when neither is in use.
export function noMatchText(find, pressed) {
  const q = String(find || '').trim();
  const names = PANEL_CHIPS.filter((c) => pressed.includes(c.id)).map((c) => c.label);
  const chips = names.length > 1 ? `${names.slice(0, -1).join(', ')} and ${names.at(-1)}` : names[0] || '';
  if (q && chips) return `No panel has "${q}" in its name and also ${chips}.`;
  if (chips) return `No panel has ${chips}.`;
  return q ? `No panel has "${q}" in its name.` : '';
}
