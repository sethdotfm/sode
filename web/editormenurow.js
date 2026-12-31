// The row of icon buttons at the top of the smart menu (editormenu.js): the actions that need no flyout. An action is
// { id, label, icon, run, chord? or keys?, why? }. chord is the letter that runs it with Ctrl, on a Mac too. keys is
// the key of a command that the page runs itself. why is the reason that it is off. An id keeps its button, so a new
// selection moves no button and takes no focus.
import { el, icon, setTip } from './core.js';
import { keyLabel, ariaKeys } from './keys.js';

export function createMenuRow(toGrid) {
  const node = el('div', { class: 'sode-ed__acts', role: 'group', 'aria-label': 'Edit' });
  const shown = new Map(); // id: { b, act }
  const enabled = () => [...shown.values()].filter((x) => !x.act.why).map((x) => x.b);

  function make(id) {
    const b = el('button', { class: 'bl-btn bl-btn--ghost bl-btn--icon', type: 'button', role: 'menuitem', 'data-menu-act': id });
    // The grid gets the focus first, so its keys work after a press and a button that turns off loses no focus.
    b.addEventListener('click', () => {
      toGrid();
      shown.get(id).act.run();
    });
    node.append(b);
    return { b, act: {} };
  }

  return {
    node,
    enabled,
    paint(acts) {
      for (const [id, x] of shown) if (!acts.some((a) => a.id === id)) x.b.remove(), shown.delete(id);
      for (const act of acts) {
        if (!shown.has(act.id)) shown.set(act.id, make(act.id));
        const x = shown.get(act.id);
        const keys = act.keys ?? `ctrl+${act.chord}`;
        if (x.act.icon !== act.icon) x.b.replaceChildren(icon(act.icon));
        x.act = act;
        x.b.disabled = !!act.why;
        x.b.setAttribute('aria-label', act.label);
        x.b.setAttribute('aria-keyshortcuts', ariaKeys(keys));
        setTip(x.b, act.why ? `${act.label}: ${act.why}` : `${act.label} (${keyLabel(keys)})`, 'top');
      }
    },
  };
}
