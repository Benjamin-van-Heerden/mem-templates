# htmx 4 reference (htmx 4.0.2)

Checked against the docs at https://four.htmx.org and the source of the `htmx.org@4.0.2` npm package
(`dist/htmx.js`). Where the two disagree, this file follows the source and says so.
htmx 4.0.0 shipped 2026-08-28; 4.0.2 on 2026-11-18. htmx 4 is a rewrite on `fetch()`. Do not apply
htmx 2 knowledge without checking section 9.

## 1. Loading and configuration

**Pin the version.** On npm the `latest` tag is still **2.0.11**. htmx 4 is under the `next` tag. So
`npm install htmx.org`, or a CDN URL without a version, gives you htmx 2. Always write `htmx.org@4.0.2`.

**The file to vendor:** `dist/htmx.min.js` from the `htmx.org@4.0.2` package. It is 37,477 bytes,
about 13.4 KB gzipped and 12.0 KB brotli. It has no `sourceMappingURL` comment, so leaving out
the `.map` file causes no 404s. Licence: Zero-Clause BSD (0BSD). The `LICENSE` file says "Zero-Clause
BSD", while `package.json` says `"BSD-0-Clause"`. No attribution is needed.

Files in `dist/`: `htmx.js` (104,422 bytes), `htmx.min.js` (37,477), `htmx.min.js.map`,
`htmx.esm.js` (104,499), `htmx.esm.min.js` (37,544, an ES module with a default export that also
sets `window.htmx`), `htmx.esm.min.js.map`, `htmx.d.ts`, `htmax.js` / `htmax.min.js` (79,517: core
plus sse, ws, preload, browser-indicator, download, pending, targets, live, history-cache, upsert and
alpine-compat), `ext/*.js` and `ext/*.min.js` (for example `ext/hx-csp.min.js`, 3,447 bytes),
`editors/jetbrains/htmx.web-types.json`, `skills/*.md` (agent guidance that ships with the package),
and `scripts/upgrade-check.{js,py}`.

The README's `integrity=` hash does **not** match the 4.0.2 `htmx.min.js`. If you use SRI, compute it
yourself: `openssl dgst -sha384 -binary htmx.min.js | openssl base64 -A`. For the published 4.0.2
`htmx.min.js` it is `sha384-6NzMyCdh08UZ4b4M17SJJKQLdDijx4z2IqqKLKD0Q/PzCFQLpFuk3konY0WgqbTy`.

```html
<head>
  <meta name="htmx-config" content='{"defaultTimeout":30000}'>  <!-- must come BEFORE the script -->
  <script src="/static/js/htmx.min.js"></script>                <!-- defer also works -->
  <script src="/static/js/ext/hx-csp.min.js"></script>          <!-- extensions: after htmx -->
</head>
```

- htmx reads `<meta name="htmx-config">` once, when the script runs. The content is JSON (it starts
  with `{`) or HCON, htmx's `key:value key2:value2` notation, for example
  `content="defaultTimeout:30000, logAll:true"`. htmx deep-merges it into `htmx.config`.
- From JS you can set `htmx.config.<name> = ...` after the script loads. That works for options htmx
  reads per request (`noSwap`, `defaultSwap`, `defaultTimeout`, ...). `prefix`, `extensions` and
  `metaCharacter` must be set in the meta tag. In the source, `includeIndicatorCSS`, `indicatorClass`
  and `requestClass` are also read at load time.
- htmx initialises on `DOMContentLoaded`: it processes `document.body` and installs the history handler.
- Extensions are active as soon as their script loads. There is no `hx-ext` attribute any more.
  `extensions` (string, default `""`, which allows all) is an allow-list of registration names. A name
  is not always the file name: `hx-csp.js` registers as `hx-csp`, `hx-preload.js` as `preload`,
  `hx-sse.js` as `sse`, `hx-head.js` as `hx-head`, `hx-download.js` as `download`.

Defaults in 4.0.2: `logAll:false`, `prefix:"data-hx-"`, `transitions:false`, `history:true`,
`mode:"same-origin"`, `defaultSwap:"innerHTML"`, `defaultFocusScroll:false`,
`indicatorClass:"htmx-indicator"`, `requestClass:"htmx-request"`, `includeIndicatorCSS:true`,
`defaultTimeout:60000`, `extensions:""`, `morphIgnore:["data-htmx-powered"]`,
`morphSkip:"[hx-morph-skip]"`, `morphSkipChildren:"[hx-morph-skip-children]"`, `morphScanLimit:10`,
`noSwap:[204,304]`, `implicitInheritance:false`, `defaultSettleDelay:1`, `allowEmptySwapAfterOOB:false`.
`inlineScriptNonce` and `metaCharacter` are unset (`metaCharacter` behaves as `:`).

**Security-relevant settings and facts**
- `mode` (default `"same-origin"`) is the fetch `mode`, so the browser rejects any cross-origin htmx
  request. It replaces htmx 2's `selfRequestsOnly`. `hx-config` cannot override it per element.
  Only a global `"cors"` widens it; if you do that, restrict origins with CSP `connect-src`.
- Requests use `credentials:"same-origin"`. To change one element, use `hx-config="credentials:include"`.
  This replaces `withCredentials`.
- `defaultTimeout` is 60000 ms. In htmx 2 the default was 0, meaning no timeout. A timeout fires `htmx:error`.
- **`<script>` tags in swapped HTML run.** htmx 4 has no `allowScriptTags` switch.
  `inlineScriptNonce` stamps one fixed nonce on every such script. Do not combine it with `hx-csp`.
- `prefix` is *additional*: both `hx-get` and `data-hx-get` are live. When you sanitise
  user-supplied HTML, remove both `hx-*` and `data-hx-*` attributes and `<script>` tags. To switch off
  all htmx processing in a subtree, put `hx-ignore` on its container; injected content cannot undo it.
- These features compile JS with `new Function` / `AsyncFunction`, so they need CSP `'unsafe-eval'`:
  `hx-on*`, trigger filters `[...]`, and any `js:` or `javascript:` value (`hx-vals`, `hx-headers`,
  `hx-confirm`). A verb URL that starts with `js:` or `javascript:` also *executes* instead of
  sending a request. Never put an unvalidated user URL in `hx-get`/`hx-post`/....
- **`hx-csp` extension** (`ext/hx-csp.js`; enable with `<meta name="htmx-config" content='extensions:"hx-csp"'>`).
  htmx refuses to run unless the page has a `<script nonce>`. Every element with htmx attributes must
  carry `hx-nonce="<page nonce>"`, or its `hx-*` attributes are stripped (`htmx:security:strip`). It
  creates a Trusted Types policy named `htmx` (CSP `require-trusted-types-for 'script'; trusted-types htmx`),
  blocks `js:` action URLs and un-nonced `formaction` submitters (`htmx:security:violation`), and
  rewrites a response's own CSP nonce to the page nonce. Add `safeEval:true` to run `hx-on`/`js:` code
  through nonce'd script injection instead of `'unsafe-eval'`. Its docs ask for `Vary: HX-Request-Type`.
- Under a strict `style-src`, morph swaps can be blocked by `style` attributes. Add `"style"` to `morphIgnore`.

## 2. Core attributes

Attribute values that take options use HCON (`a:1 b:'x y'`) or JSON. Selectors accept the extended
forms `this`, `closest <css>`, `find <css>`, `findAll <css>`, `next`, `next <css>`, `previous`,
`previous <css>`, `body`, `document`, `window`, `host` and `global <css>`. Separate several with commas.
Put a selector that contains spaces or commas in quotes: `from:'closest form'`.

**Inheritance is off by default in v4.** An attribute on a parent does nothing for its children unless
the parent writes `name:inherited`, for example `<div hx-target:inherited="#out">`. A `:inherited`
attribute also applies to the element that carries it. The `:append` suffix adds a child value to the
inherited one: `hx-include:append="[name=extra]"`, or `hx-vals:inherited:append=...` on a middle element.
`htmx.config.implicitInheritance=true` restores htmx 2 behaviour, but verbs, `hx-action` and `hx-trigger`
are never implicitly inherited.
- Inheritable (resolved through the ancestor lookup): `hx-target`, `hx-swap`, `hx-select`,
  `hx-select-oob`, `hx-push-url`, `hx-replace-url`, `hx-confirm`, `hx-include`, `hx-vals`, `hx-headers`,
  `hx-indicator`, `hx-disable`, `hx-sync`, `hx-encoding`, `hx-config`, `hx-boost`, `hx-method`,
  `hx-validate`, `hx-status:<code>`.
- Not inherited: the verbs, `hx-action` and `hx-trigger`.
- Not looked up on ancestors at all: `hx-swap-oob`, `hx-preserve` and `<hx-partial>` (these live in
  responses), and `hx-on`. `hx-ignore` always covers the whole subtree.
- If a templating toolchain rejects `:` in attribute names, set `metaCharacter` (for example `"-"`, giving
  `hx-target-inherited`). templ accepts colons in attribute names: `hx-status:422`, `hx-on::after:swap`
  and `hx-target:inherited` all parse.

| Attribute | Meaning in v4 |
|---|---|
| `hx-get` `hx-post` `hx-put` `hx-patch` `hx-delete` `hx-query` | Send that method to the URL. A URL fragment `#id` is scrolled to after the swap. `hx-query` (QUERY) is new. Alternative: `hx-action="/url" hx-method="post"`. |
| default triggers | `submit` for forms; `change` for input/select/textarea (not button/submit inputs); `click` for everything else. Ctrl/Meta/Shift-clicks on links are left to the browser. |
| params | GET and DELETE put params in the query string and include **no enclosing form** (changed from v2 for DELETE). A form element sends its own fields; an input/select/textarea sends its own value. Other methods send the closest form. Body encoding is `application/x-www-form-urlencoded` unless `hx-encoding="multipart/form-data"` or the form's `enctype` says multipart (needed for file uploads). |
| `hx-target` | Where the response goes (extended selector). Default: the element itself; `body` for boosted elements. |
| `hx-swap` | `innerHTML` (default, set by `defaultSwap`), `outerHTML`, `textContent`, `beforebegin`/`before`, `afterbegin`/`prepend`, `beforeend`/`append`, `afterend`/`after`, `innerMorph`, `outerMorph`, `outerSync` (morph the target's attributes, replace its children), `delete` (remove the target, ignore the body), `none` (no main swap; OOB and partials still apply). `upsert` and `download` need extensions. Modifiers: `swap:<time>`, `settle:<time>`, `transition:true`, `ignoreTitle:true`, `scroll:top` or `scroll:bottom` (+ `scrollTarget:<sel>`), `show:top`, `show:bottom` or `show:none` (+ `showTarget:<sel>`), `focusScroll:true`, `strip:true` or `strip:false` (remove the response's outer element), `swapEmpty:true`, `target:<sel>`. A response `<title>` sets `document.title` unless `ignoreTitle` is set or the swap is `none`. The rest of `<head>` is dropped (the `hx-head` extension merges it). |
| `hx-trigger` | `event[filter] modifiers, event2 ...`. Modifiers: `once`, `changed` (value differs from last time), `delay:<t>` (debounce), `throttle:<t>`, `from:<sel>` (also `self`, `outside`), `target:<css>`, `prevent`, `stop`/`consume`, `halt` (= prevent + stop), `capture`, `passive`. Synthetic events: `load`; `revealed` (once); `intersect` (with `root:`, `rootMargin:`, `threshold:`); polling `every 2s` or `every 2s [cond]`. Filters are JS, for example `keyup[key=='Enter']`. **The `queue:` modifier is gone; use `hx-sync`.** Polling stops when the element leaves the DOM. 4.0.2 core has no status-286 "stop polling". |
| `hx-select` | CSS selector picking part of the response. Makes `HX-Request-Type: full`. |
| `hx-select-oob` | `#a, #b:innerHTML`: pick response elements and swap them out-of-band. |
| `hx-push-url` / `hx-replace-url` | `true` (the final response URL, including the query string for GET), a path, or `false`. Applied before the swap. |
| `hx-boost` | `true`/`false`, or a config string `target:<sel> swap:<style> select:<sel>`, usually as `hx-boost:inherited` on `<body>` or a container. Boosts same-origin `<a>` (not `download`, not `#frag`, not `target` other than `_self`) and `<form>` (not `method=dialog`). Boosted requests target `body`, push the URL, add `show:top` and send `HX-Boosted: true`. The boost config overrides explicit `hx-*` attributes. Swap: the docs say `outerSync`; 4.0.2 source uses `defaultSwap` (`innerHTML` of body) unless the boost config sets `swap:`. |
| `hx-indicator` | Elements that get class `htmx-request` during the request. Default: the requesting element. Built-in CSS hides `.htmx-indicator` until an ancestor or the element itself has `htmx-request`. |
| `hx-disable` | **New meaning:** a selector for elements that get `disabled` during the request (was `hx-disabled-elt`). `hx-ignore` is htmx 2's `hx-disable`. |
| `hx-confirm` | Text for `window.confirm()`. With `js:`, an expression whose (possibly Promise) result must be truthy. Custom dialogs: listen for `htmx:confirm`, call `evt.preventDefault()`, then `evt.detail.issueRequest()` or `evt.detail.dropRequest()`. |
| `hx-include` | Extended selector. Inputs, or containers whose named inputs are added; works for GET too (`hx-include="closest form"`). |
| `hx-vals` | HCON/JSON values that override same-named params; `js:{...}` is evaluated (`hx-vars` is gone). |
| `hx-headers` | HCON/JSON extra request headers; `js:` allowed. A CSRF token on body: `<body hx-headers:inherited='{"X-CSRF-Token":"…"}'>`. |
| `hx-params` | **Removed.** Filter in `htmx:config:request`: `evt.detail.ctx.request.body.delete("x")`. |
| `hx-encoding` | `multipart/form-data` to send FormData as multipart. |
| `hx-sync` | `[selector:]strategy`, with strategy `drop`, `abort`, `replace`, `queue first`, `queue last` or `queue all`. Example: `hx-sync="closest form:abort"`. Each element has its own queue. In the 4.0.2 source the default (no `hx-sync`) is `queue first`: one request in flight, at most one waiting, the rest dropped. The docs call `drop` the default. Dispatch `htmx:abort` at an element to cancel its requests. |
| `hx-validate` | `true` makes non-forms call `reportValidity()`. Forms validate by default unless `novalidate`/`formnovalidate` is set. |
| `hx-config` | Per-request fetch options in HCON/JSON: `timeout:5s`, `credentials:include`, `cache:no-store`, ... (was `hx-request`). `mode` is ignored. |
| `hx-preserve` | An element with an `id`. If the response has the same id with `hx-preserve`, the live element is kept, so video, iframes and widgets survive. |
| `hx-status:<code>` | Per-status override: `hx-status:422="target:#errors select:#form-errors"`. Keys: `swap`, `target`, `select`, `push`, `replace`, `transition`. Codes are exact (`404`), `40x` or `4xx`. Quote multi-word values (`swap:'outerHTML scroll:top'`). It overrides `HX-Retarget`/`HX-Reswap`/`HX-Reselect`. See section 5. |
| `hx-on` | `hx-on:click="..."`; `hx-on::after:swap="..."` (`::` is short for `htmx:`, so it is `htmx:after:swap`; v2 wrote `hx-on::after-swap`); extended form `hx-on="click once -> doA(); every 5s -> poll()"`. In scope: `this`, `event`, every `event.detail` key (for example `ctx`), and the htmx API without the `htmx.` prefix (`find`, `trigger`, `ajax`, ...). Top-level `await` is allowed. Needs `'unsafe-eval'` unless you use `hx-csp` with `safeEval:true`. |
| `hx-swap-oob` | On a response element: `true` (= `outerHTML` on the element whose `id` matches), `<style>` (for example `beforeend`), or `<style>:<selector>` (`beforeend:#rows`). The wrapper is stripped for every style except `outer*`. Wrap `<tr>`/`<li>` in `<template>`. Nested OOB elements are processed too. **Order changed: the main swap happens first, then OOB and partials in document order.** A response holding only OOB content no longer empties the main target. |
| `<hx-partial>` | New. `<hx-partial hx-target="#toasts" hx-swap="beforeend">…</hx-partial>` (or `id="x"` to target `#x`; default swap `innerHTML`). Its children are swapped there. If a tool drops unknown tags, use `<template hx type="partial" hx-target=… hx-swap=…>`. A response holding only partials always skips the main swap (put `swapEmpty:true` on `hx-swap` to force it). |
| others | `hx-ignore`, `hx-history-elt`, `hx-morph-skip`, `hx-morph-skip-children`. In extensions: `hx-preload`, `hx-pending`, `hx-prompt`, `hx-head`, `hx-targets`. |

## 3. Request headers sent by htmx

| Header | Value |
|---|---|
| `HX-Request` | `true` on element-triggered and `htmx.ajax` requests |
| `HX-Request-Type` | **new**: `full` when the target is `<body>` (boost, `hx-target="body"`, `HX-Location`, history restore) or `hx-select` is used; otherwise `partial` |
| `HX-Source` | **new name** for v2's request `HX-Trigger`: the requesting element as `tag#id`, for example `button#save`, or just `button` without an id |
| `HX-Target` | the target as `tag#id`, for example `div#results` (v2 sent the bare id) |
| `HX-Current-URL` | `location.href` |
| `HX-Boosted` | `true`, only on boosted requests |
| `HX-History-Restore-Request` | `true` on back/forward restores |
| `Accept` | `text/html` (new) |

Removed: request `HX-Trigger`, `HX-Trigger-Name`, and `HX-Prompt` (only the `hx-prompt` extension sends it).
**Gotcha (4.0.2 source):** history-restore requests replace the header set and carry only
`HX-History-Restore-Request: true` and `HX-Request-Type: full`, with **no `HX-Request`**. So decide
fragment-or-page on `HX-Request-Type == "partial"`, not on `HX-Request`.

## 4. Response headers the server can send

htmx reads response headers only on the final response. `fetch` follows 3xx redirects silently, so
`HX-*` headers on a 3xx are never seen. Send them with a 2xx (204 is fine).

| Header | Effect |
|---|---|
| `HX-Refresh: true` | `location.reload()`, no swap. Checked first. |
| `HX-Redirect: /url` | Full browser navigation (`location.href = url`), no swap. |
| `HX-Location: /url`, or JSON/HCON `{"path":"/url","target":"#main","select":"#main","swap":"outerHTML"}` | Ajax navigation through `htmx.ajax('GET', ...)`. Pushes the URL by default (unless `push`/`replace` is given). Default target `body`, so the request is `full`. No swap of the current response. |
| `HX-Push-Url: /url` or `false` | Push the URL (overrides `hx-push-url`). |
| `HX-Replace-Url: /url` or `false` | Replace the current URL. |
| `HX-Retarget: <selector>` | New target (extended selectors allowed). |
| `HX-Reswap: <hx-swap value>` | New swap style and modifiers. |
| `HX-Reselect: <selector>` | New `hx-select`. |
| `HX-Trigger: evt` / `a, b` / `{"evt":{"k":"v","target":"#el"}}` | Fires events **after the swap** (also on errors), on the requesting element, bubbling (or on `target`). A scalar detail arrives as `detail.value`. **`HX-Trigger-After-Swap` and `HX-Trigger-After-Settle` are removed.** |

Extension-only headers: `HX-Download` (hx-download) and `HX-PTag` (hx-ptag).

## 5. Status codes

- **v4 swaps every response except those listed in `htmx.config.noSwap`, default `[204, 304]`.**
  That includes 4xx and 5xx; htmx 2 did not swap 4xx/5xx. A status of 400 or more also fires
  `htmx:response:error` (before the swap). A 204 swaps nothing, but its `HX-*` headers still work.
- Resolution (source): try the exact code, then `NNx`, then `Nxx`. At each step, a `noSwap` match
  wins first (forces `swap:none`), then a matching `hx-status:<pattern>` is merged in. So
  `hx-status:422` beats a `noSwap` entry of `"4xx"`, but `hx-status:204` cannot beat `204` in `noSwap`.
- `swap:none` still applies `hx-swap-oob` and `<hx-partial>` content found in the body.
- Restore htmx 2 behaviour globally: `<meta name="htmx-config" content='{"noSwap":[204,304,"4xx","5xx"]}'>`.
  Per element: `hx-status:5xx="swap:none"`. Inherited: `hx-status:5xx:inherited="swap:none"` on `<body>`.
- Network failure, timeout and swap exceptions fire `htmx:error` (detail `{ctx, error}`). A user-caused abort does not.
- With `hx-swap="delete"` or an empty-body `outerHTML` removal, answer **200 with an empty body, not
  204**. 204 turns the swap into `none`, so the row would stay.

## 6. History

- With `hx-push-url`, boost or `HX-Push-Url`, htmx calls `history.pushState({htmx:true}, ...)`.
  **No DOM snapshot is stored**: v2's localStorage cache, `hx-history="false"`, `historyCacheSize`
  and `refreshOnHistoryMiss` are gone. The `hx-history-cache` extension adds a sessionStorage cache.
- On back/forward to an htmx entry, htmx **re-fetches the URL** with `GET` (headers as in section 3),
  then swaps `outerSync` into `<body>`. If the page has `[hx-history-elt]`, htmx swaps only that element
  and selects it from the response. Only `<title>` is taken from the response head. It uses the
  Navigation API where available (Firefox 159+), otherwise `popstate`.
- `htmx.config.history`: `true` (default), `"reload"` (full `location.reload()` on back/forward) or `false` (off).
- **Server rule:** every URL htmx pushes must return a *full page* unless the request says
  `HX-Request-Type: partial` (direct loads, reloads, history restores, boosts and `hx-select` all get
  pages). Give every full page the same head assets: htmx does not merge `<head>` (`hx-head` does).
- **Caching:** if one URL returns a fragment or a page depending on headers, send `Vary: HX-Request-Type`
  (the docs' generic example is `Vary: HX-Request`; send both if you branch on both) on **both**
  variants, or mark fragments `Cache-Control: no-store`. Otherwise the browser cache can serve a
  fragment as a page.
- Use `HX-History-Restore-Request: true` to skip side effects such as analytics or "mark as read".

## 7. Events and JS API

Names follow `htmx:phase:action`. All events bubble and are cancelable through `evt.preventDefault()`
where that makes sense. Request-scoped events carry `evt.detail.ctx`:
`ctx.sourceElement`, `ctx.target`, `ctx.swap`, `ctx.select`, `ctx.request.{action,method,headers,body}`
(`body` is FormData), `ctx.response.{status,headers,raw}`, `ctx.text`. There is no XHR any more.

| Event | When (where) |
|---|---|
| `htmx:before:process` / `htmx:after:process` | a subtree is processed (on its root). v2's `htmx:load` maps to `htmx:after:process` |
| `htmx:before:init` / `htmx:after:init` | each htmx element is wired up (v2 `beforeProcessNode` / `afterProcessNode`) |
| `htmx:before:cleanup` / `htmx:after:cleanup` | an element's listeners are removed |
| `htmx:confirm` | before the request when `hx-confirm` is set; detail `{ctx, issueRequest, dropRequest}` |
| `htmx:config:request` | edit `ctx.request.headers`, `.body`, `.action`; cancelable (v2 `configRequest`) |
| `htmx:before:request` | just before `fetch`; cancelable |
| `htmx:before:response` | headers arrived, body not yet read; cancelable |
| `htmx:after:request` | body read into `ctx.text`; cancelable (prevents the swap). v2 `afterRequest`/`afterOnLoad` |
| `htmx:response:error` | status of 400 or more |
| `htmx:before:swap` / `htmx:after:swap` | around all swaps (on the source element); detail `{ctx, tasks}` |
| `htmx:before:settle` / `htmx:after:settle` | per swap task (on the target) |
| `htmx:finally:swap` / `htmx:finally:request` | always, at the end |
| `htmx:error` | any exception, timeout or network error (replaces sendError, swapError, targetError, timeout) |
| `htmx:before:history:update`, `htmx:after:history:update`, `htmx:after:history:push`, `htmx:after:history:replace`, `htmx:before:history:restore` | history (on `document`) |
| `htmx:abort` | you dispatch it at an element to abort its in-flight requests |

Initialising JS on new content: `htmx.onLoad(elt => ...)` still exists. It now listens to
`htmx:after:process`. It runs once for `document.body` at start-up and then once for **each
top-level node** of every swap. Use `elt.querySelectorAll(...)` and also check `elt.matches(...)`.

```js
htmx.onLoad(root => root.querySelectorAll("[data-datepicker]").forEach(initPicker));
document.addEventListener("htmx:config:request", e => { e.detail.ctx.request.headers["X-Tz"] = tz; });
```

JS API (4.0.2):
- `htmx.ajax(method, url, targetOrOptions)` returns a Promise. Options: `source`, `event`, `target`,
  `swap`, `select`, `selectOOB`, `transition`, `values`, `headers`, plus (source) `push`/`replace`.
  The default target is `body`.
- `htmx.process(elt, force?)` after inserting HTML yourself (`force` re-wires changed `hx-*`).
  `htmx.find(sel)` / `htmx.find(elt, sel)` and `htmx.findAll(...)` take extended selectors.
  `htmx.trigger(eltOrSel, name, detail?, bubbles=true)` returns a boolean. `htmx.on(name, fn)` / `htmx.on(elt, name, fn)`.
- Also: `htmx.onLoad(fn)`, `htmx.swap(ctx)` (new signature), `htmx.timeout(t)`, `htmx.parseInterval("2s")`,
  `htmx.registerExtension(name, hooks)` (was `defineExtension`), `htmx.initialize()`, `htmx.config`,
  `htmx.version` (`"4.0.2"`).
- Removed: `htmx.off`, `addClass`, `removeClass`, `toggleClass`, `takeClass` (moved to hx-live),
  `closest`, `remove`, `values`, `location`, `logAll()`, `logNone()`, `logger`. Use DOM methods; for
  logging, set `htmx.config.logAll`.

## 8. Patterns for a Go + templ server

**Fragment or page.** Decide in one helper and always set `Vary`:
```go
func IsPartial(r *http.Request) bool { return r.Header.Get("HX-Request-Type") == "partial" }
// handler: w.Header().Add("Vary", "HX-Request-Type")
//          if IsPartial(r) { ContactsTable(rows).Render(ctx, w) } else { ContactsPage(q, rows).Render(ctx, w) }
```
Boosted links and forms, `hx-select`, `HX-Location` and history restores all send `full`. Give them the
whole page; htmx strips `<html>`/`<body>` and swaps the body content.

**Forms with validation errors.** v4 swaps 4xx, so re-render the form with errors and status **422**:
```html
<form hx-post="/contacts" hx-target="this" hx-swap="outerHTML">…</form>
```
- On 422, return the form with messages. On success, return the new view (200), or send
  `HX-Location`/`HX-Redirect`.
- To put errors elsewhere, use `hx-status:422="target:#form-errors swap:innerHTML"`.
- On a boosted form, add `hx-status:422="push:false"` so a failed POST does not push its URL.
- Keep native validation: htmx calls `reportValidity()` first, so `required` and `type=email` still block.

**Flash/toast with another update.** Return the main fragment plus one of these:
```html
<hx-partial hx-target="#toasts" hx-swap="beforeend"><div class="toast">Saved</div></hx-partial>
<div id="toasts" hx-swap-oob="beforeend"><div class="toast">Saved</div></div>  <!-- equivalent OOB -->
```
- Both swap after the main content. A response with only these leaves the main target alone.
- For a redirect, store the flash in the session or a cookie and render it on the next full page.
- For an event-only signal, send `HX-Trigger: {"toast":{"message":"Saved"}}` and listen with
  `hx-trigger="toast from:body"` or `document.addEventListener("toast", ...)`.

**Search as you type, with the URL as state:**
```html
<input type="search" name="q" value="{q}" hx-get="/contacts" hx-target="#results"
       hx-trigger="input changed delay:300ms, search" hx-sync="this:replace" hx-replace-url="true"
       hx-indicator="#spin">
<span id="spin" class="htmx-indicator">…</span><div id="results">…</div>
```
- `/contacts?q=…` returns only the table for `partial` and the full page otherwise, so a reload or a
  shared link works.
- Use `hx-replace-url`, not push, so each keystroke does not add a history entry.
- Keep the input **outside** `#results`.

**Pagination.** Use real links so they work without JS:
`<a href="/contacts?page=2&q=x" hx-get="/contacts?page=2&q=x" hx-target="#results" hx-push-url="true">`.
Or boost the pager: `<nav hx-boost:inherited="target:#results select:#results swap:outerHTML">`. The
server then returns the full page, htmx selects `#results`, and the URL is pushed. For "load more",
put `hx-get="/contacts?page=3" hx-target="this" hx-swap="outerHTML"` on the button or `<tr>`, and return
the rows plus the next button. Add `hx-include="#search"` to carry the current query.

**Confirm before delete:**
```html
<button hx-delete="/contacts/42" hx-confirm="Delete Ada Lovelace?" hx-target="closest tr" hx-swap="delete">Delete</button>
```
- Return **200** with an empty body (not 204).
- DELETE sends no form fields. Send the CSRF token through `hx-headers:inherited` on `<body>`, or use
  `hx-include="closest form"`.

**Redirect after login or another action.**
- Non-boosted `hx-post`: on success send `HX-Redirect: /dashboard` with 200 or 204 for a full page load,
  which resets JS state and is right after login. Send `HX-Location: /dashboard` for an ajax navigation.
- Do not send a 303 to an `hx-post` that targets a fragment. fetch follows it, and the follow-up GET
  still carries the `HX-*` request headers, so the dashboard fragment lands inside the form's target.
- A **boosted** form or a plain (no-JS) form can use the usual **303 See Other**. The boosted request
  targets `body` with `full`, and htmx pushes the final URL.
- For an expired session on an htmx request, answer `HX-Redirect: /login` instead of a 302.

**File downloads: do not use htmx.** Use `<a href="/export.csv" download>` (boost skips `download`
links) or a normal form with `hx-boost="false"`. An htmx request would swap the file's bytes into the
DOM. If you need progress events, use the `hx-download` extension (`hx-swap="download"` or
`Content-Disposition: attachment`).

**Other details.** Use `hx-disable="find button"` on forms against double submits. Delay spinners to
avoid flashes: `.htmx-request .htmx-indicator{transition:opacity 200ms ease-in 200ms}`. To stop
polling, swap the polling element out with `outerHTML`.

## 9. htmx 2 habits that are wrong in htmx 4

| htmx 2 | htmx 4 |
|---|---|
| `npm i htmx.org`, or an unversioned CDN URL | gives 2.x; pin `htmx.org@4.0.2` |
| parent `hx-target`/`hx-confirm`/`hx-boost` applies to children | write `hx-target:inherited` (or set `implicitInheritance:true`) |
| `hx-disable` (turn htmx off) | `hx-ignore` (rename this first) |
| `hx-disabled-elt="…"` | `hx-disable="…"` |
| `hx-ext="name"` | just load the script; `extensions` allow-list in the meta config |
| `hx-vars`, `hx-params`, `hx-prompt`, `hx-history`, `hx-inherit`, `hx-disinherit`, `hx-request` | `hx-vals` with `js:`; the `htmx:config:request` event; the hx-prompt extension; removed; `:inherited`; not needed; `hx-config` |
| 4xx/5xx responses are not swapped | they are swapped; use `hx-status:4xx="swap:none"` or `noSwap:[204,304,"4xx","5xx"]` |
| `responseHandling` config, `shouldSwap` in `beforeSwap` | `noSwap` + `hx-status:<code>`, or set `ctx.swap` / `ctx.target` in `htmx:after:request` |
| `hx-delete` sends the enclosing form | it doesn't; add `hx-include="closest form"` |
| OOB swaps run before the main swap | main swap first, then OOB and partials |
| request header `HX-Trigger` / `HX-Trigger-Name` (element id) | `HX-Source` (`tag#id`); `HX-Target` is now `tag#id` too |
| branch on `HX-Request` | branch on `HX-Request-Type: partial` (history restores lack `HX-Request`); `Vary` on it |
| `HX-Trigger-After-Swap`, `HX-Trigger-After-Settle` | `HX-Trigger` (fires after the swap) |
| a 3xx with `HX-*` headers | headers are ignored on 3xx; send 2xx + `HX-Redirect`/`HX-Location` |
| `htmx:afterSwap`, `htmx:beforeRequest`, `htmx:configRequest`, `htmx:load`, `htmx:responseError`, `htmx:sendError`/`htmx:timeout` | `htmx:after:swap`, `htmx:before:request`, `htmx:config:request`, `htmx:after:process`, `htmx:response:error`, `htmx:error` |
| `hx-on::after-request`, `hx-on:htmx:afterSwap` | `hx-on::after:request`, `hx-on:htmx:after:swap` |
| `evt.detail.xhr`, `evt.detail.parameters`, `evt.detail.elt` | `evt.detail.ctx.response`, `ctx.request.body` (FormData), `ctx.sourceElement` |
| localStorage history snapshots; `hx-history="false"` for sensitive pages | no snapshot; back/forward re-fetches; every pushed URL must serve a full page |
| `selfRequestsOnly`, `withCredentials`, `timeout:0`, `defaultSwapStyle`, `historyEnabled`, `globalViewTransitions`, `includeIndicatorStyles` | `mode`, `hx-config="credentials:include"`, `defaultTimeout:60000`, `defaultSwap`, `history`, `transitions`, `includeIndicatorCSS` |
| `allowScriptTags:false`, `allowEval:false` | gone: scripts in responses always run; control eval with CSP (+ hx-csp) |
| `hx-trigger="… queue:last"`, `from:(closest form)` | `hx-sync="this:queue last"`; `from:'closest form'` |
| `hx-swap="innerHTML scroll:#list:bottom"` | `hx-swap="innerHTML scroll:bottom scrollTarget:#list"` |
| status 286 to stop polling | not supported in core; remove the polling element |
| `htmx.defineExtension`, `htmx.off`, `htmx.addClass`, `htmx.closest`, `htmx.remove` | `htmx.registerExtension`, `removeEventListener`, `classList`, `elt.closest`, `elt.remove()` |
| `HX-Prompt` header | only with the hx-prompt extension |

The package also ships a checker: `npx htmx.org@4.0.2 upgrade-check -- <dir>`. By default it scans
`.html/.js/.ts/.php/.jinja/.erb/.hbs`; pass `--ext .templ` for templ files.

## Sources

- https://four.htmx.org/docs (installing, config, inheritance, history, security, caching)
- https://four.htmx.org/docs/whats-new-in-htmx-4 (the docs also link this as the migration guide)
- https://four.htmx.org/reference, plus `/reference/attributes/hx-swap`, `hx-trigger`, `hx-status`,
  `hx-boost`, `hx-sync`, `hx-swap-oob`, `hx-on`
- https://four.htmx.org/reference/headers/HX-Location, `HX-Trigger`, `HX-Request-Type`, `HX-History-Restore-Request`
- https://four.htmx.org/reference/methods/htmx-ajax
- https://four.htmx.org/extensions/hx-csp
- npm `htmx.org@4.0.2`: `dist/htmx.js`, `dist/htmx.d.ts`, `dist/ext/hx-csp.js`, `dist/ext/hx-download.js`,
  `dist/skills/htmx-upgrade-from-htmx2.md`, `LICENSE`, `package.json`; release dates from `npm view htmx.org time`
