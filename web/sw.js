// The service worker: it keeps the app shell. So a main page, panel page or manual page that this device opened also
// opens while Sode is down. The page then shows its own Offline state and connects when Sode answers (docs/agents/web-layout.md,
// Service worker). A classic script, not a module, so every browser with service workers runs it. Node tests run it
// in a vm (test/sw.test.mjs).
//
// Sode fills in BUILD and SHELL when it serves this file (internal/app/sw.go). BUILD changes with every change to the
// web files. So a new build is a new worker with its own cache, which the browser installs on the next online load.
//
// Never kept: /api (so /api/v1 and every PIN, token and session key in it), the WebSocket (the hello rides it),
// healthz and this file. A file of this build never changes, so the kept copy answers. A page and a file with a plain
// address go to Sode first, and the cache answers only when Sode cannot.

const BUILD = '__SODE_BUILD__';
const SHELL = ['__SODE_SHELL__'];
const CACHE = `sode-${BUILD}`;
// The versioned addresses of this build (static.go buildPath). BUILD ends with the hash of the web files.
const FILES = `_b/${BUILD.split(' ').pop()}/`;

// path: the request's path below the scope, with no leading slash. 'page' is a page a device opens. 'build' is a file
// of this build. 'file' is an app shell file with a plain address. '' is a request the worker leaves to the browser, such
// as a file of another build.
function shellKind(path, method) {
  if (method !== 'GET') return '';
  if (path === '' || /^panels\/?$/.test(path) || /^panels\/[^/]+$/.test(path)) return 'page';
  if (/^manual\/([\w-]+\.html)?$/.test(path)) return 'page';
  if (/^(api\/|ws$|healthz$|sw\.js$)/.test(path)) return '';
  if (path.startsWith(FILES)) return 'build';
  if (/^vendor\/[\w./-]+$/.test(path) || /^manual\/img\/[\w-]+\.webp$/.test(path) || /^[\w-]+\.(js|css|svg|png|woff2)$/.test(path)) return 'file';
  return '';
}

// A page is the same HTML for every query (?instance=), so it is kept by its path.
function cacheKey(url, kind) {
  const u = new URL(url);
  return kind === 'page' ? u.origin + u.pathname : u.href;
}

// The kind of a request, or '' when it is outside the scope.
function kindOf(url, method, scope) {
  if (!url.startsWith(scope)) return '';
  return shellKind(new URL(url).pathname.slice(new URL(scope).pathname.length), method);
}

// Sode first. Its answer is kept when it is new (another ETag). With no answer, or a proxy's 5xx while Sode is down,
// the kept copy answers. keep(promise) holds the worker open for a write that the answer does not wait for.
async function networkFirst(req, key, keep = () => {}) {
  const cache = await caches.open(CACHE);
  let res;
  try {
    res = await fetch(req);
  } catch (err) {
    const hit = await cache.match(key, { ignoreVary: true });
    if (hit) return hit;
    throw err;
  }
  if (res.status >= 500) {
    const hit = await cache.match(key, { ignoreVary: true });
    if (hit) return hit;
  }
  if (res.ok && res.type === 'basic') {
    const copy = res.clone();
    keep(
      cache.match(key, { ignoreVary: true }).then((had) => {
        const tag = res.headers.get('ETag');
        if (!had || !tag || had.headers.get('ETag') !== tag) return cache.put(key, copy);
      }),
    );
  }
  return res;
}

// Install kept every file of this build. A miss is a copy that the browser dropped.
async function keptFirst(req) {
  const cache = await caches.open(CACHE);
  return (await cache.match(req.url, { ignoreVary: true })) || fetch(req);
}

const scope = () => self.registration.scope;

// The page that the lost-link messages open (web/manuallink.js downLink). It is needed when Sode does not answer, so it is
// kept before the first visit. A miss does not stop the install.
async function keepHelp() {
  const url = new URL('manual/troubleshooting.html', scope()).href;
  const cache = await caches.open(CACHE);
  await cache.add(new Request(url, { cache: 'no-cache' })).catch(() => {});
}

self.addEventListener('install', (e) => {
  // A new build takes over at once. A page that started while Sode was down then reloads (swreg.js). A page that
  // started online has its files from Sode already. The hello's build check reloads it when Sode changes.
  e.waitUntil(
    caches
      .open(CACHE)
      .then((c) => c.addAll(SHELL.map((f) => new URL(FILES + f, scope()).href)))
      .then(() => keepHelp())
      .then(() => self.skipWaiting()),
  );
});

self.addEventListener('activate', (e) => {
  e.waitUntil(
    (async () => {
      for (const name of await caches.keys()) if (name.startsWith('sode-') && name !== CACHE) await caches.delete(name);
      // The page that installed this worker loaded before it, so its own address is kept now.
      const cache = await caches.open(CACHE);
      for (const c of await self.clients.matchAll({ type: 'window', includeUncontrolled: true })) {
        if (kindOf(c.url, 'GET', scope()) === 'page') await cache.add(new Request(cacheKey(c.url, 'page'), { cache: 'no-cache' })).catch(() => {});
      }
      await self.clients.claim();
    })(),
  );
});

self.addEventListener('fetch', (e) => {
  const kind = kindOf(e.request.url, e.request.method, scope());
  if (!kind) return;
  if (kind === 'build') return e.respondWith(keptFirst(e.request));
  e.respondWith(networkFirst(e.request, cacheKey(e.request.url, kind), (p) => e.waitUntil(p)));
});
