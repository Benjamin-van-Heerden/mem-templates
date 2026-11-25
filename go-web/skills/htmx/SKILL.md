---
name: htmx
description: htmx 4 in this project - how it is loaded and configured, the attributes and server headers we use, boosting, partial updates, forms with validation, out-of-band updates with hx-partial, errors and status codes, history, the CSP rules, and the htmx 2 habits that are wrong here. Use before writing any hx-* attribute or htmx-related handler code.
---

# htmx 4

This project uses **htmx 4.0.2**, vendored as `assets/vendor/htmx.min.js` (`assets/vendor/SOURCES` pins it). htmx 4 is a rewrite on `fetch()`, and many htmx 2 names and defaults changed. Models and most examples on the web know htmx 2, so check every attribute against this skill or `references/htmx4.md`, the full checked reference (attributes, headers, events, the JS API and a table of htmx 2 → 4 changes).

npm's `latest` tag for `htmx.org` is still htmx 2. Always write the exact version, `htmx.org@4.0.2`, when upgrading.

## How the app uses it

- **Boosted navigation:** `ui.Base` puts `hx-boost:inherited="true"` and `hx-status:422:inherited="push:false"` on `<body>`. Links and plain forms load the full page through htmx and swap the body, keeping the head and its scripts.
- **Partial updates** use explicit attributes on the element that triggers them, with an id target, and the server returns only that fragment (`web.Render`).
- **Server side:** `web.IsPartial(r)` is true when `HX-Request-Type: partial`. Back/forward restores do not even send `HX-Request`, so never branch on `HX-Request` to choose a fragment. `web.Render` adds `Vary: HX-Request-Type`.
- **No `hx-on`, no trigger filters, no `js:` values.** They need `'unsafe-eval'`, which the CSP forbids. Put behaviour in `assets/js/app.js` with `htmx.onLoad(root => …)` (runs on the page and on every swapped-in fragment) or delegated `document` listeners.
- **No extensions are loaded.** An extension is active as soon as its script loads (there is no `hx-ext`). Add its file to `assets/vendor/SOURCES` and the layout's head only when a feature needs it.

## Attributes we use

| Attribute | Use |
| --- | --- |
| `hx-get`, `hx-post`, `hx-delete` (`hx-put`, `hx-patch`) | The request. GET and DELETE send no form fields; others send the closest form. |
| `hx-target="#id"` / `"this"` / `"closest tr"` | Where the response goes. Default: the element itself (`body` when boosted). |
| `hx-swap="outerHTML"` / `innerHTML` / `delete` / `none` | How. Default `innerHTML`. `delete` removes the target and needs a 200 (a 204 cancels the swap). |
| `hx-trigger="input changed delay:300ms, search"` | When. Defaults: `submit` for forms, `change` for inputs, `click` for everything else. |
| `hx-push-url="true"` / `hx-replace-url="true"` | Put the request URL in the address bar (push for pages, replace for typing in a search box). |
| `hx-include="closest form"` | Send other inputs with the request. |
| `hx-sync="this:replace"` | Cancel an in-flight request when a new one starts (search boxes). |
| `hx-confirm="Delete …?"` | Ask first with the browser's confirm dialog. |
| `hx-disable="find button"` | Disable elements while the request runs (htmx 2's `hx-disabled-elt`). |
| `hx-indicator="#spin"` | Elements that get `htmx-request` during the request; `.htmx-indicator` shows only then, after 200 ms (`app.css`). |
| `hx-status:422="…"` | Per-status overrides (`swap`, `target`, `select`, `push`). |
| `hx-boost:inherited="false"` | Turn boosting off below an element, for example a form that downloads a file. |
| `hx-ignore` | Turn htmx off for a subtree, such as user-supplied HTML (htmx 2's `hx-disable`). |

**Attributes are not inherited.** In htmx 4 an attribute on a parent does nothing for its children unless it is written `name:inherited` (`hx-target:inherited="#main"`). Verbs and `hx-trigger` are never inherited.

## Server headers

| Header | Effect |
| --- | --- |
| `HX-Redirect: /url` | Full page load. `web.Redirect` sends it to non-boosted htmx requests (with 204). |
| `HX-Location: /url` | htmx navigation to `/url` without a full reload. |
| `HX-Retarget: #id`, `HX-Reswap: none` | Change where or whether the response swaps. `server.fail` uses `HX-Reswap: none` for error toasts. |
| `HX-Push-Url`, `HX-Replace-Url` | Change the address bar. |
| `HX-Trigger: name` or JSON | Fire events after the swap. |

htmx reads `HX-*` headers only on the final response. `fetch` follows a 3xx silently, so headers on a 303 are never seen. Send them with a 2xx.

## Status codes

htmx 4 swaps every response except 204 and 304, including 4xx and 5xx. The app relies on that:

- **Validation:** re-render the form with its errors and **422**; it swaps in place. The body's `hx-status:422:inherited="push:false"` keeps a failed boosted form from pushing its URL.
- **Errors:** `server.fail` answers a partial request with the status, `HX-Reswap: none` and an error toast, so the page stays as it was and the user sees why.
- **Signed out:** `auth.RequirePermission` sends the user to the login page: `HX-Redirect` for a non-boosted htmx request, 303 for boosted and plain ones.

## Patterns

**Fragment plus other updates.** Write the main fragment, then `<hx-partial>` blocks for anything else. They swap after the main content, in order:

```templ
@NewNoteForm(Form{})                                   // the main swap: hx-target of the form
<hx-partial hx-target="#notes-table" hx-swap="outerHTML">
	@Table(data)
</hx-partial>
@ui.Toast(toast.TypeSuccess, "Note added", "")           // an hx-partial into #toasts
```

A response holding only `<hx-partial>` blocks leaves the main target alone. `hx-swap-oob` still works too, but prefer `<hx-partial>`.

**Search, sort and paging with the URL as state.** The helpers in `internal/ui/table.templ` (`ui.Search`, `ui.SortHeader`, `ui.Pager`) and `web.TableQuery` do this; see `design-system`. Every such URL also serves the full page.

**Inline forms:** `hx-post` with `hx-target="this"` and `hx-swap="outerHTML"`; respond with the form (blank after success, with errors and 422 on failure). Keep `method` and `action` on the form too, so it works without JavaScript, and redirect such plain posts (`!web.IsPartial(r)`).

**Confirm, then delete a row:**

```templ
@button.Button(button.Props{Variant: button.VariantGhost, Attributes: templ.Attributes{
	"hx-delete": "/notes/" + id, "hx-confirm": "Delete “" + title + "”?", "hx-target": "closest tr", "hx-swap": "delete",
}})
```

**Downloads** (CSV, Excel, PDF) are plain links with the `download` attribute, which boost skips, or forms with `hx-boost:inherited="false"`. An htmx request would swap the file into the page.

**Polling:** `hx-trigger="every 10s"`. It stops when the element leaves the page; htmx 4 has no status 286.

## htmx 2 habits that are wrong here

| htmx 2 | htmx 4 |
| --- | --- |
| parent `hx-target` applies to children | write `hx-target:inherited` |
| `hx-disable` | `hx-ignore` |
| `hx-disabled-elt` | `hx-disable` |
| `hx-ext="…"` | load the extension's script |
| 4xx and 5xx are not swapped; `responseHandling` | they are; use `hx-status:<code>` |
| branch on `HX-Request` | branch on `HX-Request-Type: partial` (`web.IsPartial`) |
| request header `HX-Trigger` (the element id) | `HX-Source` (`tag#id`) |
| `htmx:afterSwap`, `htmx:load`, `htmx:configRequest` | `htmx:after:swap`, `htmx:after:process`, `htmx:config:request` |
| `HX-Trigger-After-Swap` | `HX-Trigger` (fires after the swap) |
| OOB swaps before the main swap | main swap first, then OOB and `<hx-partial>` |
| `hx-delete` sends the enclosing form | it does not; add `hx-include="closest form"` |
| localStorage history snapshots | back/forward re-fetches the URL as a full page |
| `allowScriptTags: false`, `allowEval: false` | gone: scripts in responses run; the CSP blocks eval |

The package also ships a checker, which needs Node: `npx -y htmx.org@4.0.2 upgrade-check --ext .templ internal`.
