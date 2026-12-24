// A time limit on a fetch. When Sode stops and sends no reset (a machine that hangs, a cut network), a fetch waits for
// minutes. A poll that waits hides that the page is out of date. The limit counts the network only. So it sits
// next to fetch, under the waits for a sign-in or a Retry-After (sessionkeyrules.js).

// A read is small and Sode answers it from memory.
export const READ_LIMIT_MS = 6000;
// The names of a large router are some hundred KB, so they need longer on a slow link.
export const NAMES_LIMIT_MS = 60000;

// The parts of the server's own deadline for a take: takeDeadline in internal/app/apitake.go and the timers in
// take.go. TestTakeLimitIsLongerThanTheServers keeps them in step.
export const TAKE_WAVE_MS = 35000;
export const TAKE_WAVE_ROUTES = 8;
export const TAKE_MARGIN_MS = 10000;
// The wait for a take of another caller, and the network.
const TURN_MS = 60000;

// The limit for a take of these routes, always longer than the server's deadline. The server runs the steps of routes
// across routers in waves, one after the other. No chain of steps is longer than the tie lines of the take plus one.
export function takeLimitMs(routes = []) {
  const ties = routes.flatMap((r) => r.ties || []);
  const waves = new Set(ties.map((t) => JSON.stringify(t.id || [t.from, t.to]))).size + 1;
  const steps = Math.max(1, routes.length + ties.length);
  return TURN_MS + waves * (TAKE_WAVE_MS + TAKE_MARGIN_MS) + Math.ceil((steps * TAKE_WAVE_MS) / TAKE_WAVE_ROUTES);
}
export const SEND_LIMIT_MS = takeLimitMs();

const NO_BODY = [204, 205, 304];

// init.limitMs is the limit; without one the fetch is as it was. The answer comes with its body read, so a body that
// stops part way ends too. Past the limit the call throws, as a lost network does.
export const limitFetch = (fetcher) => async (path, init) => {
  if (!init?.limitMs) return fetcher(path, init);
  const { limitMs, signal, ...rest } = init;
  const ctl = new AbortController();
  const stop = () => ctl.abort(signal.reason);
  if (signal?.aborted) stop();
  else signal?.addEventListener('abort', stop, { once: true });
  let timer = 0;
  const late = new Promise((_, no) => {
    timer = setTimeout(() => {
      no(Object.assign(new Error('Sode did not answer in time'), { name: 'TimeoutError' }));
      ctl.abort();
    }, limitMs);
  });
  const read = async () => {
    const res = await fetcher(path, { ...rest, signal: ctl.signal });
    const { status, statusText, headers } = res;
    return new Response(NO_BODY.includes(status) ? null : await res.arrayBuffer(), { status, statusText, headers });
  };
  try {
    return await Promise.race([read(), late]);
  } finally {
    clearTimeout(timer);
    signal?.removeEventListener('abort', stop);
  }
};

// Gives each call of a JSON caller its limit, by method.
export const withLimits =
  (fetcher) =>
  (path, init = {}) =>
    fetcher(path, { limitMs: (init.method || 'GET') === 'GET' ? READ_LIMIT_MS : SEND_LIMIT_MS, ...init });
