// What this browser keeps for each panel (localStorage, docs/persisted-names.md), so a reload or a rebooted tablet
// reopens it: the current Page (sode-panel-page-<panel id>) and the Multiview Page of the last pip press
// (sode-panel-multiview-<panel id>). Storage that throws or is empty reads as no Page.
const pageKey = (id) => `sode-panel-page-${id}`;
const multiviewKey = (id) => `sode-panel-multiview-${id}`;

const read = (key) => {
  try {
    return localStorage.getItem(key) || '';
  } catch {
    return '';
  }
};

export const savedPage = (id) => read(pageKey(id));
export const savedMultiview = (id) => read(multiviewKey(id));

// multiview is '' until a pip press, which is not kept.
export function keepPage(id, page, multiview = '') {
  try {
    localStorage.setItem(pageKey(id), page);
    if (multiview) localStorage.setItem(multiviewKey(id), multiview);
  } catch {
    // Private mode or full storage: the panel still works and reopens on the first enabled Page.
  }
}
