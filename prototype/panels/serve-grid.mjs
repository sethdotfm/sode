// PROTOTYPE: serves the Grid panel mode variants on :8131 (?variant=A|B|C); /shared and /vendor are common.
import http from 'node:http'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
const here = path.dirname(fileURLToPath(import.meta.url))
const web = path.resolve(here, '../../web')
const types = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml' }
http.createServer((req, res) => {
  let p = decodeURIComponent(new URL(req.url, 'http://x').pathname)
  if (p === '/') p = '/grid/index.html'
  const file = p.startsWith('/vendor/') ? path.join(web, p) : path.join(here, p)
  if (!file.startsWith(web) && !file.startsWith(here)) return res.writeHead(403).end()
  fs.readFile(file, (err, buf) => err ? res.writeHead(404).end('not found') : (res.writeHead(200, { 'content-type': types[path.extname(file)] || 'application/octet-stream', 'cache-control': 'no-store' }), res.end(buf)))
}).listen(8131, () => console.log('grid mode: http://localhost:8131/?variant=A (B, C)'))
