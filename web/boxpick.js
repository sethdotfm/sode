// What a Source or Destination box of the main page holds: a pick, a name that a person edits, or typed text. The two
// layouts use it. A wrong pick is a wrong take, so this module is the one owner. Only it writes the input's value. The
// layouts read the pick, the router and the matches from here.
//
// A pick shows its ID as a chip at the start of the box and only its name as text. The first change of the text drops
// the pick. What is left is a name, also when it starts with digits.
import { boxSearch, numText, queryRest, routerNamed, routerOfItem, sameEnd } from './core.js';
import { parseList } from './boxlist.js';

const DOTTED = /^\s*[a-z]{1,2}\./i;

export function boxHold() {
  // was: the text of the input. name: the router (a routerData UID) of the pick that the text was the name of, or null.
  const typed = (text) => ({ pick: null, name: null, was: text });
  let at = typed('');
  let before = at;
  const named = (it) => !!it?.name.trim();
  return {
    get pick() {
      return at.pick;
    },
    get text() {
      return at.was;
    },
    // The chip's text. A pick with no name has no chip: its ID is the text, so a box with a pick is never empty.
    get id() {
      return named(at.pick) ? numText(at.pick) : '';
    },
    // The box as one text: a pick's whole label.
    get label() {
      return at.pick ? at.pick.label : at.was;
    },
    // The router that the box names, as a routerData UID, or null when it names none.
    get router() {
      return at.pick ? routerOfItem(at.pick) : (at.name ?? routerNamed(at.was));
    },
    // True while the text is an edited name, so nothing in it names a router.
    get isName() {
      return at.name !== null;
    },
    put(it) {
      at = it ? { pick: it, name: null, was: named(it) ? it.name : numText(it) } : typed('');
    },
    type(text) {
      at = typed(text);
    },
    // The input's text changed. whole: the change replaced all of it.
    edit(text, whole = false) {
      if (text === at.was && !whole) return;
      before = at;
      const { was } = at;
      const kept = text && was && !whole && (text[0] === was[0] || text.at(-1) === was.at(-1));
      const name = named(at.pick) ? routerOfItem(at.pick) : at.name;
      // A router typed in front of the name ("B.Camera A") names that router, as in typed text.
      const moved = DOTTED.test(text) && !DOTTED.test(was) && routerNamed(text) !== null;
      at = kept && name !== null && !moved ? { pick: null, name, was: text } : typed(text);
    },
    // Phones send + as text. True when the last edit added one. A lone + leaves the box as it was before, a pick too.
    takePlus() {
      const { was } = at;
      if (was.split('+').length <= before.was.split('+').length) return false;
      const i = was.split('').findIndex((c, j) => c !== before.was[j]);
      at = was.slice(0, i) + was.slice(i + 1) === before.was ? before : typed(was.replace(/\+/g, ''));
      return true;
    },
    // The text to read as a list (boxlist.js), or ''. A range of router numbers cannot come from a name.
    get listText() {
      if (at.pick) return '';
      if (at.name === null) return queryRest(at.was);
      return parseList(at.was)?.parts.every((p) => p.stem) ? at.was : '';
    },
    // The matches for what the box holds, the best first (boxSearch).
    find(kind, { keep = () => true, ...opts } = {}) {
      const { pick, name, was } = at;
      if (!pick) return boxSearch(kind, was, { ...opts, keep, name });
      const rest = boxSearch(kind, was, { ...opts, keep: (it) => keep(it) && !sameEnd(it, pick), name: named(pick) ? routerOfItem(pick) : null });
      return Object.assign([pick, ...rest], { total: rest.total + 1 });
    },
  };
}

// pickBox puts a boxHold on an input and its chip button (in the same box of the markup). It is made before
// the layout's own input listener, so that one reads the state after the edit.
export function pickBox(input, chip) {
  const hold = boxHold();
  const id = chip.querySelector('.sode__box-id-n');
  let whole = false;
  const allSelected = () => input.selectionStart === 0 && input.selectionEnd === input.value.length;
  const paint = () => {
    if (input.value !== hold.text) input.value = hold.text;
    if (id.textContent !== hold.id) id.textContent = hold.id;
    chip.hidden = !hold.id;
    if (hold.id) {
      chip.setAttribute('aria-label', `ID ${hold.id}, change the ID`);
      input.setAttribute('aria-describedby', chip.id);
    } else input.removeAttribute('aria-describedby');
  };
  const changed = () => input.dispatchEvent(new Event('input', { bubbles: true }));
  const type = (text) => {
    hold.type(text);
    paint();
  };
  // The chip turns back into text, and the name goes, so one digit can change.
  function editId() {
    if (!hold.id) return;
    type(hold.id);
    input.focus();
    input.setSelectionRange(input.value.length, input.value.length);
    changed();
  }
  const atStart = () => !!hold.id && input.selectionStart === 0 && input.selectionEnd === 0;
  input.addEventListener('keydown', (e) => {
    if (e.key !== 'Backspace' || !atStart()) return;
    e.preventDefault();
    editId();
  });
  input.addEventListener('beforeinput', (e) => {
    // Phone keyboards often send no usable key code.
    if (e.inputType === 'deleteContentBackward' && atStart()) {
      e.preventDefault();
      return editId();
    }
    // An undo can leave the text as it was. The pick then stays, since another end can have the same name.
    whole = !!input.value && allSelected() && !e.inputType.startsWith('history');
  });
  input.addEventListener('input', () => {
    hold.edit(input.value, whole);
    whole = false;
    paint();
  });
  for (const ev of ['copy', 'cut'])
    input.addEventListener(ev, (e) => {
      if (!hold.id || !allSelected() || !e.clipboardData) return;
      e.preventDefault();
      e.clipboardData.setData('text/plain', hold.label);
      if (ev === 'copy') return;
      type('');
      changed();
    });
  // Focus stays in the box, and a phone keeps its keyboard.
  for (const ev of ['mousedown', 'pointerdown']) chip.addEventListener(ev, (e) => e.preventDefault());
  chip.addEventListener('click', editId);
  // The name starts after the chip, as wide as the ID is now.
  new ResizeObserver(() => input.parentElement.style.setProperty('--sode-box-id-w', `${chip.offsetWidth}px`)).observe(chip);
  return Object.assign(Object.create(hold), {
    input,
    put(it) {
      hold.put(it);
      paint();
    },
    type,
    takePlus() {
      const got = hold.takePlus();
      paint();
      return got;
    },
  });
}
