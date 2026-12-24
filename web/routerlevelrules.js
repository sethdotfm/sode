// The level settings of a router, as the one Save keys router/<uid>/<attribute> (docs/agents/settings-saves.md). The
// Levels group of the detail view in Settings > Routers reads them (routerdetailrules.js). Pure, no page state
// (Node-tested).

import { parseLevelsAs, levelInputOf } from './levels.js';

// Default levels are saved in 1 numbering, as the first router's are. A text that does not parse stays as it is.
const canonical = (text, count) => {
  const list = parseLevelsAs(text || '', '1', count);
  return list ? levelInputOf(list, [], '1') : text || '';
};

// The saved level settings of router r of the hello's routers list ({uid, levels, levelNumbering, defaultLevels}).
// The level offset is the wire level of UI level 1, less 1.
export function routerLevelsOf(r) {
  const lv = r.levels || [];
  const count = lv.length;
  return {
    levels: count,
    levelWireOffset: count ? lv[0].wire - lv[0].ui : 0,
    levelNumbering: r.levelNumbering || '1',
    defaultLevels: canonical(r.defaultLevels, count),
  };
}
