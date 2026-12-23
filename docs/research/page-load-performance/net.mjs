// EXPERIMENT (page-load investigation, not product code). Adds network latency in front of Sode, since netem and
// Chrome's own throttling do not cover a WebSocket and a service worker together.
//   node net.mjs <sodePort> <listenPort> <rttMs> <plain|tls>
// plain: HTTP/1.1 as Sode serves it. tls: HTTP/2 over TLS, as a TLS proxy in front of Sode gives.
// Each direction is late by rtt/2. A new connection waits one more rtt, the TCP handshake.
import net from 'node:net';
import http from 'node:http';
import http2 from 'node:http2';
import fs from 'node:fs';
import { execFileSync } from 'node:child_process';
const [sode, port, rttS, mode] = process.argv.slice(2);
const rtt = Number(rttS);
const late = (from, to, extra = 0) => {
  const ready = Date.now() + extra;
  let at = 0;
  from.on('data', (b) => {
    if (!rtt) return to.write(b);
    at = Math.max(at, ready, Date.now()) ;
    const when = Math.max(at, Date.now()) + rtt / 2;
    setTimeout(() => to.writable && to.write(b), when - Date.now());
  });
  from.on('close', () => setTimeout(() => to.destroy(), rtt));
  from.on('error', () => to.destroy());
};
let inner = Number(sode);
if (mode === 'tls') {
  const dir = fs.mkdtempSync('/tmp/sode-tls-');
  execFileSync('openssl', ['req', '-x509', '-newkey', 'ec', '-pkeyopt', 'ec_paramgen_curve:prime256v1', '-nodes', '-days', '9', '-subj', '/CN=sode.lan', '-keyout', `${dir}/k`, '-out', `${dir}/c`], { stdio: 'ignore' });
  const agent = new http.Agent({ keepAlive: true, maxSockets: 256 });
  const srv = http2.createSecureServer({ key: fs.readFileSync(`${dir}/k`), cert: fs.readFileSync(`${dir}/c`), allowHTTP1: true });
  const heads = (h) => Object.fromEntries(Object.entries(h).filter(([k]) => !/^(:|connection$|keep-alive$|transfer-encoding$)/.test(k)));
  srv.on('request', (q, s) => {
    const up = http.request({ port: sode, method: q.method, path: q.url, agent, headers: { ...heads(q.headers), host: q.headers[':authority'] || q.headers.host } }, (r) => {
      s.writeHead(r.statusCode, heads(r.headers));
      r.pipe(s);
    });
    up.on('error', () => s.destroy());
    s.on('close', () => up.destroy());
    q.pipe(up);
  });
  srv.on('upgrade', (q, sock, head) => {
    const up = net.connect(sode, () => {
      up.write(`GET ${q.url} HTTP/1.1\r\n${Object.entries(q.headers).map(([k, v]) => `${k}: ${v}\r\n`).join('')}\r\n`);
      up.write(head);
      up.pipe(sock).pipe(up);
    });
    up.on('error', () => sock.destroy());
    sock.on('error', () => up.destroy());
  });
  inner = Number(port) + 1000;
  srv.listen(inner, '127.0.0.1');
}
net.createServer({ noDelay: true }, (c) => {
  const u = net.connect({ port: inner, noDelay: true });
  late(c, u, rtt);
  late(u, c);
}).listen(Number(port), '127.0.0.1');
