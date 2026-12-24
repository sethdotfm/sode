// A time limit on a fetch. When Sode stops and sends no reset (a machine that hangs, a cut network), a fetch waits for
// minutes. A poll that waits hides that the page is out of date. The limit counts the network only. So it sits
// next to fetch, under the waits for a sign-in or a Retry-After (sessionkeyrules.js).

// A read is small and Sode answers it from memory.
export const READ_LIMIT_MS = 6000;
// A take can wait for its turn and for the router. Longer than takeDeadline gives a take (internal/app/apitake.go).
export const SEND_LIMIT_MS = 120000;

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
