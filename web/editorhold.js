// How the editor opens a panel: the wait for the first one, and Save a copy.

// The editor while the panel of its address is not here yet. The panel replaces the whole page, so an edit from before
// it would go with no word. So the toolbar and the body take no press, and the name is empty.
export function holdEditor(nameBox, on) {
  const parts = on ? document.querySelectorAll('.sode-ed__bar, .sode-ed__body') : [];
  for (const n of parts) n.inert = true;
  if (on) nameBox.value = '';
  return {
    // name: of the panel that shows. The name box still has it, unless the panel did not open.
    end(name) {
      for (const n of parts) n.inert = false;
      if (on && !nameBox.value) nameBox.value = name;
    },
  };
}

// edCall is the editor's own call (paneleditor.js). Returns the copy, which the caller opens.
export const copyPanel = (edCall, id) =>
  edCall('The copy was not saved', 'Sode did not answer. No copy made.')(`api/v1/panels/${id}/copy`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: '{}',
    noWait: true,
  });
