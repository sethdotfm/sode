// Classic script in <head>. It opens the page's WebSocket while the modules load, so the hello does not wait for them.
// It keeps what comes, each event with its time, until connect() in core.js takes the socket over. It sends nothing.
(() => {
  const url = new URL('ws', document.baseURI);
  url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:';
  const ws = new WebSocket(url);
  const kept = [];
  ws.onopen = ws.onmessage = ws.onclose = (e) => kept.push([Date.now(), e]);
  globalThis.sodeSocket = { ws, kept };
})();
