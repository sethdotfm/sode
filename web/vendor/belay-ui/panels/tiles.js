// SPDX-License-Identifier: Unlicense
// Keep in step with the tables in SPEC.md.
(() => {
  const V = "is-value";
  // [caption, classes, name, badge, { bar: %, count, icon, detail (touch only) }]
  const GROUPS = [
    ["Normal", [
      ["Command", "is-press is-guarded", "PLAN", "TURN OFF"],
      ["Level step", "is-press", "VOLUME", "UP"],
      ["Scene", "is-press is-guarded", "NIGHT", "RECALL"],
      ["Open a page", "is-press", "PATIO\nAUDIO", "VIEW"],
      ["Leave the page", "is-press", "PATIO\nAUDIO", "EXIT", { icon: "log-out" }],
      ["Value", V, "PLAN", "ON"],
      ["Value with a level", V, "PATIO", "-12 dB", { bar: 60 }],
      ["Status", "is-press", "STATUS\nOK", ""],
    ]],
    ["Scenes", [
      ["Sending", "is-press is-sending is-guarded", "NIGHT", "SENDING"],
      ["Active", "is-press is-active is-guarded", "NIGHT", "ACTIVE"],
      ["No reply", "is-error is-key is-guarded", "NIGHT", "NO REPLY"],
      ["Stale", "is-stale is-key is-guarded", "NIGHT", "STALE", { detail: "Lost 14:02" }],
      ["Armed", "is-armed is-key is-guarded", "NIGHT?", "AGAIN"],
    ]],
    ["Attention", [
      ["Recorder records", `${V} is-attention`, "RECORD", "ROLLING"],
      ["Stream is live", `${V} is-attention`, "STREAM", "LIVE"],
      ["Page key on HOME", "is-press is-attention", "RECORD", "ROLLING"],
      ["Normal stop", V, "RECORD", "OFF"],
      ["Known failure, on STATUS", "is-error is-loud is-key", "REC", "FAULT"],
    ]],
    ["Values and commands", [
      ["Override", "is-override", "PATIO", "OFF"],
      ["Override", "is-override", "PLAN", "OFF"],
      ["Armed", "is-armed is-key is-guarded", "PATIO\nON?", "AGAIN"],
      ["No reply", "is-error", "VOLUME", "NO REPLY", { bar: 75 }],
      ["No reply, override on", "is-error", "PATIO\nIS OFF", "NO REPLY"],
      ["No data", "is-nodata", "PATIO", "NO DATA", { detail: "Lost 14:02" }],
      ["Unavailable", "is-off is-dim is-guarded", "NIGHT", "RECALL", { detail: "DSP offline" }],
      ["Unavailable, pressed", "is-off", "VOLUME", "OFFLINE"],
      ["At the limit, pressed", "is-off", "VOLUME", "MAX"],
    ]],
    ["STATUS", [
      ["Not acknowledged", "is-error is-loud is-key", "DSP", "OFFLINE"],
      ["Two problems", "is-error is-loud is-key", "DSP", "OFFLINE", { count: "+1" }],
      ["Acknowledged", "is-quiet-error is-key", "DSP", "OFFLINE", { count: "+1" }],
      ["Cleared, not acknowledged", "is-error is-loud is-key", "DSP", "CLEARED", { detail: "Offline 02:14" }],
      ["Warning", "is-warn is-key", "AMP", "STANDBY"],
      ["Warning, acknowledged", "is-quiet-warn is-key", "AMP", "STANDBY"],
      ["Start, no answer yet", "is-nodata is-key", "STATUS", "NO DATA"],
    ]],
  ];
  const P = "is-press", N = "is-nodata", X = "is-off is-dim", G = "is-guarded";
  const PAGES = [
    ["Page: all normal", [
      ["", P, "STATUS\nOK", ""], ["", `${P} ${G}`, "OFF", "TO HALL"], ["", `${P} is-active ${G}`, "NIGHT", "ACTIVE"], ["", V, "PATIO", "-12 dB", { bar: 60 }], ["", V, "VOLUME", "-6 dB", { bar: 75 }],
      ["", V, "PLAN", "ON"], ["", V, "MIC\nMIX", "-18 dB", { bar: 45 }], ["", `${P} ${G}`, "PLAN", "TURN OFF"], ["", `${P} ${G}`, "PATIO", "TURN OFF"], ["", P, "VOLUME", "UP"],
      ["", "", "", ""], ["", V, "MUSIC", "-24 dB", { bar: 30 }], ["", `${P} ${G}`, "PLAN", "TURN ON"], ["", `${P} ${G}`, "PATIO", "TURN ON"], ["", P, "VOLUME", "DOWN"],
    ]],
    ["HOME: the recorder records", [
      ["", P, "STATUS\nOK", ""], ["", P, "PATIO\nAUDIO", "VIEW"], ["", `${P} is-attention`, "RECORD", "ROLLING"], ["", P, "LIGHTS", "VIEW"], ["", "", "", ""],
      ...Array(10).fill(["", "", "", ""]),
    ]],
    ["Page: one unit offline", [
      ["", "is-error is-loud is-key", "DSP", "OFFLINE"], ["", `${X} ${G}`, "OFF", "TO HALL"], ["", `${X} ${G}`, "NIGHT", "RECALL"], ["", N, "PATIO", "NO DATA"], ["", N, "VOLUME", "NO DATA"],
      ["", N, "PLAN", "NO DATA"], ["", N, "MIC\nMIX", "NO DATA"], ["", `${X} ${G}`, "PLAN", "TURN OFF"], ["", `${X} ${G}`, "PATIO", "TURN OFF"], ["", X, "VOLUME", "UP"],
      ["", "", "", ""], ["", N, "MUSIC", "NO DATA"], ["", `${X} ${G}`, "PLAN", "TURN ON"], ["", `${X} ${G}`, "PATIO", "TURN ON"], ["", X, "VOLUME", "DOWN"],
    ]],
  ];

  const MIXED = [
    ["", "is-error is-loud is-key", "DSP", "OFFLINE", { count: "+1" }], ["", "is-quiet-error is-key", "DSP", "FAULT"], ["", "is-warn is-key", "AMP", "STANDBY"], ["", "is-armed is-key is-guarded", "PATIO\nON?", "AGAIN"], ["", "is-error is-key is-guarded", "NIGHT", "NO REPLY"],
    ["", "is-override", "PATIO", "OFF"], ["", "is-stale is-key is-guarded", "NIGHT", "STALE"], ["", N, "VOLUME", "NO DATA"], ["", `${P} is-active ${G}`, "NIGHT", "ACTIVE"], ["", `${P} is-sending ${G}`, "OFF", "SENDING"],
    ["", "is-override", "PLAN", "OFF"], ["", V, "MUSIC", "-24 dB", { bar: 30 }], ["", P, "STATUS\nOK", ""], ["", `${V} is-attention`, "RECORD", "ROLLING"], ["", X, "VOLUME", "DOWN"],
  ];
  // Machado, Oliveira and Fernandes (2009), severity 1.0 and 0.6, for linear
  // RGB, which is also the default space of an SVG filter. The last one is
  // relative luminance. The tritan fit is the least exact.
  const VISION = [
    ["Normal colour vision", null],
    ["Deuteranomaly: weak green (most common)", [0.498864, 0.674741, -0.173604, 0.205199, 0.754872, 0.039929, -0.011131, 0.030969, 0.980162]],
    ["Deuteranopia: no green", [0.367322, 0.860646, -0.227968, 0.280085, 0.672501, 0.047413, -0.01182, 0.04294, 0.968881]],
    ["Protanomaly: weak red", [0.38545, 0.769005, -0.154455, 0.100526, 0.829802, 0.069673, -0.007442, -0.02219, 1.029632]],
    ["Protanopia: no red", [0.152286, 1.052583, -0.204868, 0.114503, 0.786281, 0.099216, -0.003882, -0.048116, 1.051998]],
    ["Tritanomaly: weak blue", [1.104996, -0.046633, -0.058363, -0.032137, 0.971635, 0.060503, 0.001336, 0.317922, 0.680742]],
    ["Tritanopia: no blue", [1.255528, -0.076749, -0.178779, -0.078411, 0.930809, 0.147602, 0.004733, 0.691367, 0.3039]],
    ["Achromatopsia: no colour", [0.2126, 0.7152, 0.0722, 0.2126, 0.7152, 0.0722, 0.2126, 0.7152, 0.0722]],
  ];

  const make = (tag, cls, text) => {
    const e = document.createElement(tag);
    if (cls) e.className = cls;
    if (text) e.textContent = text;
    return e;
  };

  const svgEl = (tag) => document.createElementNS("http://www.w3.org/2000/svg", tag);

  function tile([, cls, name, badge, extra = {}], size) {
    const t = make("div", `tile tile--${size} ${cls}`);
    t.append(make("span", "tile__face"));
    if (extra.bar) {
      const bar = make("span", "tile__bar");
      const level = make("span", "tile__level");
      level.style.inlineSize = `${extra.bar}%`;
      bar.append(level);
      t.append(bar);
    }
    if (extra.icon) {
      const icon = svgEl("svg");
      icon.setAttribute("class", "bl-icon tile__icon");
      icon.setAttribute("viewBox", "0 0 24 24");
      icon.setAttribute("aria-hidden", "true");
      const use = svgEl("use");
      use.setAttribute("href", `../icons/lucide.svg#${extra.icon}`);
      icon.append(use);
      t.append(icon);
    }
    const label = make("span", "tile__name", name);
    if (size === "touch" && extra.detail) label.append(make("span", "tile__detail", extra.detail));
    t.append(label);
    if (badge) t.append(make("span", "tile__badge", badge));
    if (extra.count) t.append(make("span", "tile__count", extra.count));
    return t;
  }

  function section(title, body) {
    const s = make("section");
    s.append(make("h2", "", title), body);
    return s;
  }

  const defs = svgEl("svg");
  defs.setAttribute("class", "vision-defs");
  defs.setAttribute("aria-hidden", "true");
  VISION.forEach(([, m], i) => {
    if (!m) return;
    const filter = svgEl("filter");
    filter.id = `vision-${i}`;
    const matrix = svgEl("feColorMatrix");
    matrix.setAttribute("values", [0, 3, 6].flatMap((r) => [...m.slice(r, r + 3), 0, 0]).concat(0, 0, 0, 1, 0).join(" "));
    filter.append(matrix);
    defs.append(filter);
  });
  document.body.append(defs);
  const see = (el, i) => { if (VISION[i][1]) el.style.filter = `url(#vision-${i})`; };

  const sheet = document.getElementById("sheet");
  function deckFigure(title, keys) {
    const item = make("figure", "item");
    const deck = make("div", "deck");
    deck.append(...keys.map((k) => tile(k, "deck")));
    item.append(make("figcaption", "", title), deck);
    return item;
  }
  const decks = make("div", "row");
  decks.append(...PAGES.map(([title, keys]) => deckFigure(title, keys)));
  sheet.append(section("On a deck", decks));

  const visions = make("div", "row");
  VISION.forEach(([title], i) => {
    const item = deckFigure(title, MIXED);
    see(item.lastChild, i);
    visions.append(item);
  });
  sheet.append(section("Colour vision (simulated, each colour state at the same time)", visions));

  for (const [title, items] of GROUPS) {
    const row = make("div", "row");
    for (const it of items) {
      const item = make("figure", "item");
      const pair = make("div", "pair");
      pair.append(tile(it, "deck"), tile(it, "touch"));
      item.append(pair, make("figcaption", "", it[0]));
      row.append(item);
    }
    sheet.append(section(title, row));
  }
})();
