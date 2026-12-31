// A typed source or destination can name its router by prefix: one or two letters, an optional dot, then digits (A.23,
// A23, BA.23, BA23). No imports, so Node tests load it. Only a prefix and digits count, so a name such as "A.B Mixer"
// stays a name.
const PREFIXED = /^\s*([a-z]{1,2})(\.?)(\d+)\s*$/i;

const split = (q) => {
  const m = PREFIXED.exec(q);
  return m ? { prefix: m[1].toUpperCase(), text: m[3], dot: !!m[2] } : { prefix: '', text: q, dot: false };
};

// prefixOf splits q into the router prefix it starts with ('' for none), the text after it, and dot (the prefix has
// its dot). It does not check that a router has the prefix: see typedPrefix.
export const prefixOf = (q) => split(q);

// typedPrefix is the router prefix that q names, or '' for none. routers lists the prefixes this page knows. With one
// router the prefix is hidden, so only the dotted form names it, and "A11" stays a name. Without the dot, letters that
// no router has are a name ("TX1"); with the dot, they are a prefix that matches nothing.
export function typedPrefix(q, routers) {
  const { prefix, dot } = split(q);
  if (!prefix) return '';
  if (dot) return prefix;
  return routers.length > 1 && routers.includes(prefix) ? prefix : '';
}

// A picked item's label with its name, as the box shows it: "A.23 Cam 1".
const LABELED = /^\s*([a-z]{1,2})(\.?)(\d+)\s+(\S.*)$/i;

// labelPrefix splits an edited label ("A.23 cam") into its router prefix, dot, and the number with the rest of the
// text ("23 cam"). It is null when q does not start with a prefix and a number. As for typedPrefix, a prefix with no
// dot counts only when it is one of routers, with two or more routers.
export function labelPrefix(q, routers) {
  const m = LABELED.exec(q);
  if (!m) return null;
  const prefix = m[1].toUpperCase(),
    dot = !!m[2];
  if (!dot && !(routers.length > 1 && routers.includes(prefix))) return null;
  return { prefix, dot, num: m[3], text: `${m[3]} ${m[4]}` };
}

// searchText is what to search router `own`'s list with, or null when the field cannot match it. others are the
// texts of the route's other fields: the first prefix of a known router there pins the whole route to that router.
// routers lists the prefixes this page knows.
export function searchText(q, own, others, routers) {
  const prefix = typedPrefix(q, routers);
  const text = prefix ? split(q).text : q;
  if (prefix && !routers.includes(prefix)) return null;
  const route = others.map((o) => typedPrefix(o, routers)).find((p) => routers.includes(p));
  if (route && prefix && route !== prefix) return null;
  const pinned = prefix || route;
  return pinned && pinned !== own ? null : text;
}

// A typed router part with a name after it: "B.cam", "B cam" or a router title and a space or dot ("Truck cam").
// The digit forms (B.12, B12) stay with typedPrefix.
const DOTTED = /^\s*([a-z]{1,2})\.(.*)$/i;
const SPACED = /^\s*([a-z]{1,2})\s+(.*)$/i;

// routerQuery splits q into the router that its start names and the text after it, or null. routers are
// { prefix, title } of this page; with fewer than two, nothing names a router. The longest router title that q starts
// with, as whole words, comes first. Then a known prefix with a dot or a space.
export function routerQuery(q, routers) {
  if (routers.length < 2) return null;
  const t = q.trimStart();
  const low = t.toLowerCase();
  const byTitle = routers
    .filter((r) => r.title && low.startsWith(r.title.toLowerCase()) && /^[\s.]/.test(low.slice(r.title.length)))
    .sort((a, b) => b.title.length - a.title.length)[0];
  if (byTitle)
    return {
      prefix: byTitle.prefix,
      text: t
        .slice(byTitle.title.length)
        .replace(/^[\s.]+/, '')
        .trim(),
    };
  const m = DOTTED.exec(q) || SPACED.exec(q);
  const prefix = m?.[1].toUpperCase();
  return m && routers.some((r) => r.prefix === prefix) ? { prefix, text: m[2].trim() } : null;
}

// bareRouter is the prefix of the router that q names with nothing after it ("B.", "B ", "Truck "), or ''. With one
// router only the dotted form names it.
export function bareRouter(q, routers) {
  const rq = routerQuery(q, routers);
  if (rq) return rq.text ? '' : rq.prefix;
  const m = DOTTED.exec(q);
  const prefix = m?.[1].toUpperCase();
  return m && !m[2].trim() && routers.some((r) => r.prefix === prefix) ? prefix : '';
}

// routerSuggest lists the routers that q could be the start of: its prefix, or the start of its title. Only for text
// that names no router yet and does not start with a digit. With fewer than two routers there are none.
export function routerSuggest(q, routers) {
  const low = q.trim().toLowerCase();
  if (routers.length < 2 || !low || /^\d|\./.test(low) || routerQuery(q, routers)) return [];
  return routers.filter((r) => r.prefix.toLowerCase() === low || (r.title && r.title.toLowerCase().startsWith(low)));
}
