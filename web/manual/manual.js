// The manual's search and its page list on a phone. A classic script with no fetch, so it also runs from a folder on
// disk (file://). search.js holds the text of each page (web/test/manualframe.mjs makes it).
(() => {
  const $ = (id) => document.getElementById(id);

  // The kit's default is Auto, which grows a wide window. Sode has fixed steps only.
  if (window.blPrefs.get().scale === 'auto') window.blPrefs.set('scale', '100');

  // Only Sode gives a script an address with its build in it (internal/app/static.go). On GitHub Pages and from a
  // folder there is no Sode to open.
  if (/\/_b\//.test(document.currentScript.src)) $('manual-sode').hidden = false;

  // The bar has one to three rows. manual.css needs its height for the menus and for a link to a heading.
  const bar = document.querySelector('.sode-manual__bar');
  const measure = () => document.documentElement.style.setProperty('--sode-manual-bar', `${Math.ceil(bar.getBoundingClientRect().height)}px`);
  measure();
  new ResizeObserver(measure).observe(bar);

  const go = $('manual-go');
  const pages = $('manual-pages');
  const menu = $('manual-menu');
  const showPages = (open) => {
    menu.hidden = !open;
    pages.setAttribute('aria-expanded', String(open));
  };
  pages.addEventListener('click', () => showPages(menu.hidden));
  menu.addEventListener('click', (e) => e.target.closest('a') && showPages(false));
  go.addEventListener('keydown', (e) => {
    if (e.key !== 'Escape' || menu.hidden) return;
    e.preventDefault();
    showPages(false);
    pages.focus();
  });
  go.addEventListener('focusout', (e) => {
    if (e.relatedTarget && !go.contains(e.relatedTarget)) showPages(false);
  });

  const input = $('manual-search');
  const list = $('manual-found');
  const none = $('manual-none');
  const MOST = 8;
  let hits = [];
  let at = -1;

  // Each word must be in the entry. A word in a page name counts most, then one in a heading, then one in the text.
  function find(typed) {
    const words = typed.toLowerCase().split(/\s+/).filter(Boolean);
    if (!words.length) return [];
    const score = (e) => {
      let sum = 0;
      for (const w of words) {
        const page = e.page.toLowerCase().includes(w);
        const head = e.head.toLowerCase().includes(w);
        const text = e.text.toLowerCase().includes(w);
        if (!page && !head && !text) return 0;
        sum += (head ? 8 : 0) + (page ? (e.head ? 2 : 9) : 0) + (text ? 1 : 0);
      }
      return sum;
    };
    return window.sodeManual
      .map((e) => ({ e, n: score(e) }))
      .filter((x) => x.n)
      .sort((a, b) => b.n - a.n)
      .slice(0, MOST)
      .map((x) => x.e);
  }

  function mark(i) {
    at = i;
    [...list.children].forEach((a, k) => {
      a.classList.toggle('active', k === i);
      a.setAttribute('aria-selected', String(k === i));
    });
    if (i < 0) input.removeAttribute('aria-activedescendant');
    else {
      input.setAttribute('aria-activedescendant', list.children[i].id);
      list.children[i].scrollIntoView({ block: 'nearest' });
    }
  }

  function close() {
    list.hidden = none.hidden = true;
    input.setAttribute('aria-expanded', 'false');
    mark(-1);
  }

  function show() {
    hits = find(input.value);
    list.replaceChildren(
      ...hits.map((e, i) => {
        const a = document.createElement('a');
        a.className = 'bl-menu__item sode-manual__hit';
        a.href = e.href;
        a.id = `manual-hit-${i}`;
        a.setAttribute('role', 'option');
        a.tabIndex = -1;
        // Two spans: the outer one is a row of the menu item, and the inner one keeps the browser's underline off.
        const row = (cls, text) => {
          const outer = document.createElement('span');
          const inner = document.createElement('span');
          outer.className = cls;
          inner.className = 'sode-manual__name';
          inner.textContent = text;
          outer.append(inner);
          a.append(outer);
        };
        row('', e.head || e.page);
        if (e.head) row('bl-hint', e.page);
        return a;
      }),
    );
    list.hidden = !hits.length;
    none.hidden = !!hits.length || !input.value.trim();
    input.setAttribute('aria-expanded', String(!list.hidden));
    mark(hits.length ? 0 : -1);
  }

  input.addEventListener('input', show);
  input.addEventListener('focus', () => input.value && show());
  // A hit on this same page does not load a page, so the list closes here.
  list.addEventListener('click', close);
  document.addEventListener('pointerdown', (e) => {
    if (!$('manual-find').contains(e.target)) close();
    if (!go.contains(e.target)) showPages(false);
  });
  $('manual-find').addEventListener('focusout', (e) => {
    if (e.relatedTarget && !$('manual-find').contains(e.relatedTarget)) close();
  });
  input.addEventListener('keydown', (e) => {
    const step = { ArrowDown: 1, ArrowUp: -1 }[e.key];
    if (step && hits.length && !list.hidden) mark((at + step + hits.length) % hits.length);
    else if (e.key === 'Enter' && at >= 0) list.children[at].click();
    else if (e.key === 'Escape' && !(list.hidden && none.hidden)) close();
    else return;
    e.preventDefault();
  });
})();
