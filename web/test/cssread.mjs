// The CSS reader of the scans (kitlook.test.mjs, statewords.test.mjs).
// Each rule's selector (with its @media or @supports) and declarations. @property and @keyframes blocks are named too.
export function declarations(src) {
  const s = src.replace(/\/\*[\s\S]*?\*\//g, (c) => c.replace(/[^\n]/g, ' '));
  const out = [];
  const stack = [];
  let buf = '';
  let line = 1;
  let start = 1;
  const flush = () => {
    const sel = stack.at(-1);
    for (const d of buf.split(';')) {
      const m = d.match(/^\s*([-\w]+)\s*:([\s\S]*)$/);
      if (m && sel !== undefined) out.push({ sel, at: stack.slice(0, -1).join(' '), prop: m[1], val: m[2].trim().replace(/\s+/g, ' '), line: start });
    }
    buf = '';
  };
  for (const c of s) {
    if (c === '\n') line++;
    if (c === '{') {
      stack.push(buf.trim().replace(/\s+/g, ' '));
      buf = '';
      start = line;
    } else if (c === '}') {
      flush();
      stack.pop();
      start = line;
    } else {
      if (!buf.trim()) start = line;
      buf += c;
    }
  }
  return out;
}
