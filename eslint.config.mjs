// Run: npx --yes eslint@10.14.0 web (never `eslint .`: .claude/worktrees holds a repo copy).
// Browser globals are listed by hand because the `globals` package needs a package.json.
const browser = Object.fromEntries(
  [
    'window',
    'document',
    'navigator',
    'location',
    'history',
    'localStorage',
    'sessionStorage',
    'console',
    'setTimeout',
    'clearTimeout',
    'setInterval',
    'clearInterval',
    'requestAnimationFrame',
    'cancelAnimationFrame',
    'queueMicrotask',
    'reportError',
    'fetch',
    'WebSocket',
    'URL',
    'URLSearchParams',
    'Blob',
    'File',
    'FileReader',
    'FormData',
    'Headers',
    'Request',
    'Response',
    'AbortController',
    'AbortSignal',
    'Event',
    'CustomEvent',
    'KeyboardEvent',
    'MouseEvent',
    'MutationObserver',
    'ResizeObserver',
    'IntersectionObserver',
    'TextEncoder',
    'TextDecoder',
    'TextDecoderStream',
    'CompressionStream',
    'DecompressionStream',
    'crypto',
    'performance',
    'getComputedStyle',
    'matchMedia',
    'alert',
    'confirm',
    'prompt',
    'atob',
    'btoa',
    'structuredClone',
    'Image',
    'HTMLElement',
    'Node',
    'Element',
    'DOMParser',
    'BroadcastChannel',
    'Notification',
    'Audio',
    'AudioContext',
    'self',
    'globalThis',
    'CSS',
    'Intl',
    'createImageBitmap',
    'HTMLInputElement',
    'Option',
    'addEventListener',
    'getSelection',
    'innerWidth',
    'innerHeight',
    'screen',
    'XMLHttpRequest',
  ].map((n) => [n, 'readonly']),
);
const node = Object.fromEntries(['Buffer', 'process', 'setImmediate', 'clearImmediate'].map((n) => [n, 'readonly']));

export default [
  { ignores: ['web/vendor/**'] },
  {
    files: ['web/**/*.js', 'web/**/*.mjs'],
    languageOptions: {
      ecmaVersion: 'latest',
      sourceType: 'module',
      globals: browser,
    },
    // eqeqeq ignores null: `x == null` is used throughout (66 hits otherwise).
    rules: {
      'no-undef': 'error',
      'no-unused-vars': 'error',
      eqeqeq: ['error', 'always', { null: 'ignore' }],
      'no-fallthrough': 'error',
    },
  },
  {
    // Pure rule modules stay testable in Node: no DOM or storage globals.
    files: ['web/*rules.js'],
    rules: {
      'no-restricted-globals': [
        'error',
        ...['document', 'window', 'localStorage', 'sessionStorage', 'navigator', 'location'].map((name) => ({
          name,
          message: 'Rule modules are pure; take it as an argument.',
        })),
      ],
    },
  },
  {
    files: ['web/keys.js'],
    rules: { 'no-restricted-imports': ['error', { patterns: [{ regex: '.*', message: 'keys.js imports nothing.' }] }] },
  },
  {
    files: ['web/core.js'],
    rules: {
      'no-restricted-imports': [
        'error',
        {
          patterns: [
            {
              regex: '^(?!\\./(tooltip|tiphost|sprite|fuzzy|buildrules|routerprefix|routerlinkrules|elrules|leaveguard)\\.js$)',
              message: 'core.js imports only ./tooltip.js, ./tiphost.js, ./sprite.js, ./fuzzy.js, ./buildrules.js, ./routerprefix.js, ./routerlinkrules.js, ./elrules.js and ./leaveguard.js.',
            },
          ],
        },
      ],
    },
  },
  {
    files: ['web/test/*.mjs'],
    languageOptions: { globals: { ...browser, ...node } },
  },
  { files: ['web/prepaint.js'], languageOptions: { sourceType: 'script' } },
  // The service worker is a classic script with the worker's globals.
  { files: ['web/sw.js'], languageOptions: { sourceType: 'script', globals: { ...browser, caches: 'readonly' } } },
];
