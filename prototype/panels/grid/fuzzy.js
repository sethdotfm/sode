// PROTOTYPE: subsequence fuzzy match. Higher is better, -1 is no match. Word starts and runs score extra.
export function fuzzy(q, name) {
  q = q.toLowerCase().replace(/\s+/g, '')
  const s = name.toLowerCase()
  if (!q) return 0
  let score = 0, j = 0, run = 0
  for (let i = 0; i < s.length && j < q.length; i++) {
    if (s[i] !== q[j]) { run = 0; continue }
    run++
    score += 1 + run * 2 + (i === 0 || s[i - 1] === ' ' ? 5 : 0)
    j++
  }
  return j === q.length ? score - s.length * 0.1 : -1
}
export const rank = (q, items, nameOf) => items.map((x) => [fuzzy(q, nameOf(x)), x]).filter(([sc]) => sc >= 0).sort((a, b) => b[0] - a[0]).map(([, x]) => x)
