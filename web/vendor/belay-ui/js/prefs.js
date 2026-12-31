// SPDX-License-Identifier: Unlicense
// Viewer preferences: theme, density, scale and scrollbars. Load as a classic <script> in
// <head>, before the stylesheets apply, so the saved choice is on <html> at
// first paint. Put <span data-bl-prefs></span> in a toolbar for the controls.
// URL parameters (?theme= ?density= ?scale= ?scrollbars=auto) override for one visit and are
// not saved, so screenshot links don't change a viewer's settings.
(() => {
  const KEY = "belay-ui-prefs";
  const CHOICES = {
    theme: ["auto", "light", "dark"],
    density: ["1", "2", "3"],
    scale: ["auto", "100", "115", "130", "150"],
    scrollbars: ["auto", "always"],
  };
  const DEFAULTS = { theme: "auto", density: "2", scale: "auto", scrollbars: "always" };
  const FORMAT = 2;
  const root = document.documentElement;

  const valid = (key, value) => CHOICES[key].includes(String(value));

  // Only the choices that the operator made, so a new default reaches them.
  function load() {
    try {
      const raw = JSON.parse(localStorage.getItem(KEY) || "{}");
      // Before format 2 every key was stored, defaults too. Drop the old
      // defaults (scale "100" included), so that the operator gets "auto".
      if (raw.v !== FORMAT) {
        for (const [k, v] of Object.entries({ ...DEFAULTS, scale: "100" })) if (raw[k] === v) delete raw[k];
      }
      return Object.fromEntries(Object.keys(DEFAULTS).filter((k) => valid(k, raw[k])).map((k) => [k, String(raw[k])]));
    } catch {
      return {};
    }
  }

  function save() {
    try { localStorage.setItem(KEY, JSON.stringify({ v: FORMAT, ...saved })); } catch { /* blocked storage: the choice lasts this page only */ }
  }

  const saved = load();
  const prefs = { ...DEFAULTS, ...saved };
  const query = new URLSearchParams(location.search);
  for (const key of Object.keys(DEFAULTS)) {
    const v = query.get(key);
    if (v !== null && valid(key, v)) prefs[key] = v;
  }

  function apply() {
    if (prefs.theme === "auto") delete root.dataset.theme;
    else root.dataset.theme = prefs.theme;
    root.dataset.density = prefs.density;
    // "auto" is CSS (--bl-scale-auto), so it follows the window with no script.
    root.style.fontSize = prefs.scale === "auto" || prefs.scale === "100" ? "" : `${prefs.scale}%`;
    // Media-query rem ignores the html font size, so a layout reads the scale here.
    root.dataset.scale = prefs.scale;
    if (prefs.scrollbars === "always") delete root.dataset.scrollbars;
    else root.dataset.scrollbars = prefs.scrollbars;
    document.querySelectorAll("[data-bl-pref]").forEach((b) => {
      b.setAttribute("aria-pressed", String(prefs[b.dataset.blPref] === b.value));
    });
    document.querySelectorAll("[data-bl-theme-toggle]").forEach(syncThemeButton);
  }

  const osLight = matchMedia("(prefers-color-scheme: light)");
  const reduced = matchMedia("(prefers-reduced-motion: reduce)");
  const isLight = () => (prefs.theme === "auto" ? osLight.matches : prefs.theme === "light");
  function syncThemeButton(b) { b.textContent = isLight() ? "Dark mode" : "Light mode"; }

  function set(key, value) {
    if (!valid(key, value) || prefs[key] === String(value)) return false;
    prefs[key] = saved[key] = String(value);
    save();
    if (key !== "theme") { apply(); return true; }
    // Crossfade one snapshot so every surface and native control changes together.
    if (document.startViewTransition && !reduced.matches) {
      document.startViewTransition(apply);
    } else {
      root.classList.add("bl-theme-transition");
      apply();
      const ms = parseFloat(getComputedStyle(root).getPropertyValue("--bl-motion-theme")) || 0;
      setTimeout(() => root.classList.remove("bl-theme-transition"), ms + 50);
    }
    return true;
  }

  function group(key, label, names) {
    const g = document.createElement("div");
    g.className = "bl-btn-group";
    g.setAttribute("role", "group");
    g.setAttribute("aria-label", label);
    CHOICES[key].forEach((v, i) => {
      const b = document.createElement("button");
      b.type = "button";
      b.className = "bl-btn bl-btn--sm";
      b.value = v;
      b.dataset.blPref = key;
      b.textContent = names ? names[i] : v;
      b.addEventListener("click", () => set(key, v));
      g.append(b);
    });
    const caption = document.createElement("span");
    caption.className = "bl-text-muted";
    caption.setAttribute("aria-hidden", "true");
    caption.textContent = label;
    const row = document.createElement("div");
    row.className = "bl-row bl-row--wrap";
    row.append(caption, g);
    return row;
  }

  function mount(slot) {
    const theme = document.createElement("button");
    theme.type = "button";
    theme.className = "bl-btn bl-btn--ghost bl-btn--sm";
    theme.dataset.blThemeToggle = "";
    theme.addEventListener("click", () => set("theme", isLight() ? "dark" : "light"));
    slot.classList.add("bl-toolbar__group");
    // Push right only if the toolbar has no spacer: two auto margins would
    // split the free space and strand whatever sits between them.
    if (!slot.parentElement.querySelector(":scope > .bl-toolbar__spacer")) slot.classList.add("bl-push");
    const sep = () => {
      const d = document.createElement("div");
      d.className = "bl-toolbar__sep";
      return d;
    };
    // A rule before the group too, unless it starts right after the spacer.
    const lead = slot.previousElementSibling?.classList.contains("bl-toolbar__spacer") ? [] : [sep()];
    slot.replaceChildren(
      ...lead,
      group("density", "Density"),
      sep(),
      group("scale", "Scale", CHOICES.scale.map((s) => (s === "auto" ? "Auto" : `${s}%`))),
      sep(),
      group("scrollbars", "Scrollbars", ["Auto", "Always"]),
      sep(),
      theme,
    );
  }

  apply();
  osLight.addEventListener("change", apply);
  document.addEventListener("DOMContentLoaded", () => {
    document.querySelectorAll("[data-bl-prefs]").forEach(mount);
    apply();
  });

  window.blPrefs = { get: () => ({ ...prefs }), set };
})();
