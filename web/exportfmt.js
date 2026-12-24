// The review sheet's rules for names, choices and sizes (reviewsheet.js). Pure, so Node tests it.

export const SOCKET_LIMIT = 64 * 1024;
const PROFILE_LIMIT = 48 * 1024;
export const NAME_MAX = 32;

const runes = (s) => [...String(s)].length;
const same = (a, b) => String(a).trim().toLowerCase() === String(b).trim().toLowerCase();

// Names compare without regard to case and outer spaces.
export const conflict = (name, existing) => existing.find((x) => same(x, name)) ?? null;

export function renameFor(name, taken) {
  const base = String(name).trim();
  for (let i = 2; ; i++) {
    const suffix = ` ${i}`;
    const stem = [...base]
      .slice(0, NAME_MAX - suffix.length)
      .join('')
      .trimEnd();
    const cand = stem + suffix;
    if (!conflict(cand, taken)) return cand;
  }
}

export const defaultChoice = (clash) => (clash ? 'both' : 'import');

// Use new ('replace') swaps in place; Use current and Skip leave the item out. Names stay unique without regard to case.
export function applyChoices(existing, incoming, picks) {
  const list = existing.map((x) => ({ ...x }));
  const out = { list, added: 0, replaced: 0, kept: 0, skipped: 0 };
  incoming.forEach((it, i) => {
    const p = picks[i] || { choice: 'import' };
    const taken = () => list.map((x) => x.name);
    if (p.choice === 'skip' || p.choice === 'current') {
      out.skipped++;
      return;
    }
    const at = list.findIndex((x) => same(x.name, it.name));
    if (p.choice === 'replace' && at >= 0) {
      list[at] = { ...it };
      out.replaced++;
      return;
    }
    let name = it.name;
    if (at >= 0 || p.choice === 'both') {
      name = at >= 0 ? (p.as && !conflict(p.as, taken()) ? p.as.trim() : renameFor(it.name, taken())) : it.name;
      if (at >= 0) out.kept++;
    }
    list.push({ ...it, name });
    out.added++;
  });
  return out;
}

export function renameProblem(name, taken) {
  const n = String(name).trim();
  if (!n) return 'Name required.';
  if (runes(n) > NAME_MAX) return `Names are at most ${NAME_MAX} characters.`;
  if (conflict(n, taken)) return `“${n}” is already in use.`;
  return '';
}

export const jsonBytes = (v) => new TextEncoder().encode(JSON.stringify(v)).length;

// Over the socket's read limit; a profile also over its own. '' when fine.
export function sizeProblem(scope, parts, what = 'import') {
  const kib = (b) => `${Math.ceil(b / 1024)} KiB`;
  if (scope === 'user') {
    const b = jsonBytes(parts);
    if (b > PROFILE_LIMIT)
      return `Too big for one save (${kib(b)}, a profile holds at most ${PROFILE_LIMIT / 1024} KiB): ${what} fewer filter sets or presets.`;
  }
  for (const [k, v] of Object.entries(parts)) {
    if (!Array.isArray(v)) continue;
    const b = jsonBytes({ t: 'save', id: 999999, [k]: v });
    if (b > SOCKET_LIMIT)
      return `Too big for one save (${kib(b)}, at most ${SOCKET_LIMIT / 1024} KiB): ${what} fewer ${k === 'presets' ? 'presets' : 'filter sets'}.`;
  }
  return '';
}

// "Name 2", or "Name (mine)" for a copy of an Everyone item; '' with nothing to copy. At most
// 32 characters.
export function saveAsName(name, fromScope = '') {
  const base = String(name || '').trim();
  if (!base) return '';
  const suffix = fromScope === 'global' ? ' (mine)' : ' 2';
  return (
    [...base]
      .slice(0, NAME_MAX - suffix.length)
      .join('')
      .trimEnd() + suffix
  );
}
