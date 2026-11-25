---
name: templ
description: Writing templ components in this project - syntax, props, children, attributes and classes, conditional attributes, context, CSP nonces, JSON data for scripts, generation and formatting, live reload, and testing rendered HTML. Use when creating or editing any .templ file.
---

# templ

templ (`github.com/a-h/templ`, v0.3.x, pinned in `go.mod` and run as `go tool templ`) compiles `.templ` files into Go functions that return `templ.Component`. The generated `*_templ.go` files are committed, and CI checks they are current. After editing a `.templ` file, `mise run dev` regenerates it by itself; otherwise run `mise run gen`. Never edit `*_templ.go`.

## Components

```templ
package invoices

import "app/internal/ui"

// Page is a full page; Detail is the fragment htmx swaps.
templ Page(inv db.Invoice) {
	@ui.App("Invoice " + inv.Number) {
		@Detail(inv)
	}
}

templ Detail(inv db.Invoice) {
	<section id="invoice" class="flex flex-col gap-4">
		<h2 class="text-lg font-semibold">{ inv.Customer }</h2>
		if inv.PaidAt != nil {
			@badge.Badge() {
				Paid
			}
		} else {
			<p class="text-muted-foreground">Due { inv.Due.Format("2 Jan 2006") }</p>
		}
		for _, line := range inv.Lines {
			@lineRow(line)
		}
	</section>
}
```

- `{ expr }` outputs text, escaped. Strings only: convert numbers with `strconv`, and format dates and money in Go helpers.
- `if`, `else if`, `else`, `for` and `switch` work as in Go. `{{ x := f() }}` declares a variable.
- `@Component(args)` renders another component; `@Layout() { … }` passes children, which the layout renders with `{ children... }`.
- Components are functions: give them the data they show as parameters, never a database handle. Do the queries in the handler.
- Name full pages `Page` (or `XPage`) and the fragments htmx swaps after what they show (`Table`, `Detail`, `NewNoteForm`).

## Attributes

```templ
<a
	href={ templ.SafeURL("/invoices/" + inv.ID) }
	class={ "rounded-md px-2", templ.KV("bg-accent", active) }
	if active {
		aria-current="page"
	}
	data-id={ inv.ID }
	disabled?={ !editable }
	{ extra... }
>
```

- **Dynamic values** go in braces and are escaped. templ sanitises dynamic URLs in `href`, `src` and `action`, replacing unsafe ones such as `javascript:`; wrap a URL you built yourself in `templ.SafeURL`.
- **Classes:** `class={ "static", templ.KV("conditional", cond) }`. For component props, merge with `utils.CN(...)` from `app/internal/ui/utils`.
- **Boolean attributes:** `disabled?={ cond }`. Use a conditional block for an attribute that should be absent.
- **Spread:** `{ attrs... }` with a `templ.Attributes` map. This is how htmx attributes reach shadcn-templ components: `button.Button(button.Props{Attributes: templ.Attributes{"hx-post": "/x"}})`.
- **Colons in names work:** `hx-status:422="…"`, `hx-target:inherited="#main"`.

## Context

Every component receives `ctx` implicitly. Read request data through typed accessors: `auth.UserFrom(ctx)`, `auth.Can(ctx, perm)`, `templ.GetNonce(ctx)`. Do not pass the user through every parameter.

## Scripts and data

- The Content-Security-Policy allows only scripts that carry the request's nonce. Any `<script>` in a template needs `nonce={ templ.GetNonce(ctx) }`. Inline event handlers (`onclick=`) and `hx-on` are blocked; put behaviour in `assets/js/app.js`, wired with `htmx.onLoad`.
- Pass data to JavaScript as JSON with `@templ.JSONScript("id", value)` (not executed, so no nonce needed), and read it with `JSON.parse(el.textContent)`. `ui.Chart` works this way.
- Never build JavaScript or HTML by concatenating strings in Go.

## Formatting and generation

- `mise run fmt` formats `.templ` and Go files; `mise run lint` fails on unformatted templates (`templ fmt -fail`) and on stale generated code (`templ generate -check`).
- `mise run dev` runs `templ generate --watch` with its proxy. A change to markup reloads the browser without a rebuild; a change to Go code rebuilds and restarts the app first.

## Testing components

Render to a buffer and query the HTML with goquery:

```go
var b strings.Builder
if err := Detail(inv).Render(t.Context(), &b); err != nil {
	t.Fatal(err)
}
doc, _ := goquery.NewDocumentFromReader(strings.NewReader(b.String()))
if got := doc.Find("#invoice h2").Text(); got != "Acme" {
	t.Errorf("customer = %q", got)
}
```

Components that read the user or nonce from `ctx` need a context with them: `auth.WithUser(ctx, u)`. Prefer end-to-end handler tests (`go-testing`), which cover the component with its data.
