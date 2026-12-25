// The take that this browser can step back to, as a plan for the Confirm. Ctrl+Z (desktophistory.js) and the Undo in the
// phone's History head (phoneundo.js) use it.
import { S } from './core.js';
import { attachFollows } from './history.js';
import { rowActions } from './historyrows.js';
import { planEmpty } from './plans.js';
import { backStep, ownTakes, redoSteps, entryKey } from './stepback.js';

// One entry is a row of its own; more are its Group.
export function rowOf(entries) {
  const takes = entries.map(attachFollows);
  const e = takes[0];
  return takes.length > 1 ? { f: { group: e.group, n: e.groupN, entries: takes, shown: takes } } : { e };
}

export const planOf = (row, act) => rowActions(row)[act].plan;

// { plan, label } or null. mine(entry) leaves takes of this tab out. The whole list still counts for what is undone, since
// another person can undo a take.
export function undoStep(mine = () => true) {
  const keys = new Set(S.hist.filter(mine).map(entryKey));
  const own = ownTakes().filter((k) => keys.has(k));
  const step = backStep(S.hist, own, redoSteps(), (entries) => planEmpty(planOf(rowOf(entries), 'undo')));
  if (!step) return null;
  const { plan, label } = rowActions(rowOf(step.entries)).undo;
  return { plan: { ...plan, step: 'back', stepIds: step.entries.map(entryKey) }, label };
}
