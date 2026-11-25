---
name: design-system
description: How this project's UI is built - the recorded design decisions, design tokens in assets/css/app.css, light and dark mode, shadcn-templ components and its CLI, the signed-in shell and navigation, forms with field errors, server-side tables with search, sort and paging, stat cards, ECharts charts on the tokens, toasts and copy buttons. Use when building or restyling any page, component, table, chart or form.
---

# Design System

One set of design tokens, two kinds of pages:

| Area | Layout | Built with |
| --- | --- | --- |
| Signed-in app: dashboards, tables, settings, admin | `ui.App(title)` | shadcn-templ components in `internal/ui/components`, the helpers in `internal/ui`, Tailwind utilities |
| Public pages: home, login | `ui.Site(title)` | The same components, plus bespoke markup where a page needs expression |

## Design decisions

The project's choices (name, logo, corners, fonts, accent colour, theme, signed-in background) are recorded in `.mem/docs/design.md`, which onboard prints every session. Follow them, and update the file when the user changes one. The template's setup asks for them.

## Tokens

The tokens are CSS variables in `assets/css/app.css`: shadcn's semantic colours (`--background`, `--foreground`, `--primary`, `--muted`, `--border`, `--ring`, `--chart-1` … `--chart-5`, `--sidebar-*`), `--radius`, and the fonts. They are mapped into Tailwind through `@theme inline`; light values sit on `:root`, dark values on `.dark`.

- **No raw values in our templates or CSS:** no hex, `rgb()` or `oklch()` literals, arbitrary Tailwind colours (`bg-[#123456]`) or one-off sizes. Use `bg-primary`, `text-muted-foreground`, `border-border`, `var(--chart-2)`.
- Tints come from tokens: `bg-primary/10`, or `color-mix(in oklch, var(--primary) 12%, var(--background))`.
- A new colour or size becomes a token first (in `:root`, `.dark` and `@theme inline`), then gets used.
- Brand changes are token changes. `go tool shadcn-templ apply <preset> --only theme --yes` swaps the whole palette for a preset from shadcn-templ.com/create.
- Fonts are self-hosted: woff2 files in `assets/vendor` (pinned in `SOURCES`), declared with `@font-face` in `app.css` and set as `--font-sans` and `--font-mono` in `@theme inline`. A display face for headings becomes `--font-heading`.
- Tailwind v4 scans every file Git does not ignore, `.templ` and `.go` included. A class must appear as a whole string to be generated: `"bg-primary"`, never `"bg-" + colour`. List classes that are only ever built dynamically with `@source inline("…")` in `app.css`.

## Light and dark

`ui.Base` applies the stored theme in an inline script before the page paints (stored choice, else the system setting), so dark mode never flashes. `ui.ThemeToggle` switches and stores it; `app.js` redraws charts afterwards. For a dark-only or light-only app, fix the class on `<html>` in `ui.Base`, and remove `@themeScript()`, both `@ThemeToggle()` calls and the theme listeners in `app.js`; otherwise the stored choice or the system setting still switches it.

## Components: shadcn-templ

shadcn-templ (MIT, github.com/axadrn/shadcn-templ, formerly templUI) is a port of shadcn/ui on Base UI to templ. Its CLI copies each component's source into `internal/ui/components/<name>` (the aliases are in `components.json`) and rebuilds one JS bundle for their behaviour, which works on content htmx swaps in.

- **Add components with the CLI:** `go tool shadcn-templ add <name>…`, then `mise run gen` and `go mod tidy`. Names are kebab case: `dropdown-menu`, `native-select`, `alert-dialog`. The starter has `alert avatar badge button card dialog dropdown-menu empty field icon input label native-select pagination separator sheet skeleton table textarea toast tooltip`. Do not hand-write what shadcn-templ provides, and do not add another component library.
- **The components are ours but stay upstream-shaped.** Restyle through tokens first, then through a component's variants. Compose app-specific pieces in `internal/ui` or the feature rather than editing a component. `go tool shadcn-templ add <name> --overwrite` updates one from upstream.
- **Props:** each component takes an optional props struct with `ID`, `Class` and `Attributes` (a `templ.Attributes` map, which is how htmx attributes reach a button or link), plus its own options (`Variant`, `Size`, `Href`, `Type`).
- **Triggers are attribute sets,** like shadcn's `asChild`: `button.Button(button.Props{Attributes: dialog.Trigger(ctx)})` inside `@dialog.Dialog() { … }`. The same goes for `sheet.Trigger`, `dropdownmenu.Trigger` and `tooltip.Trigger`.
- **Icons are lucide:** `@icon.Users(icon.Props{Size: 18, Attributes: templ.Attributes{"aria-hidden": "true"}})`.
- **Overlays and htmx:** menus, dialogs and popovers move to `<body>` when they open. Swap a region that contains one into its own id'd target (as `/admin/users` does); avoid swapping fragments whose ids already exist inside an open overlay.

## The signed-in shell

`ui.App(title)` in `internal/ui/layout.templ`:

- Desktop (`md` and up): a fixed 64px icon rail with the logo, one lucide icon per page, a tooltip with its label, and `aria-current` on the active page. A sticky header shows the page title, the theme toggle and the user menu (change password, sign out).
- Phones: the rail is hidden, and a menu button in the header opens a left sheet with labelled items.
- `ui.Nav` in `internal/ui/ui.go` is the only list of pages: `{Href, Label, Icon, Permission}`. Items show only to users with the permission.
- Content sits in a `max-w-7xl` container with `px-3 sm:px-6` and `py-4 sm:py-6 lg:py-8`. The background is a token-based utility in `app.css` (`bg-dot-grid` or `bg-hatch`), chosen during setup.
- Tables that do not fit a phone hide secondary columns below `sm` (`hidden sm:table-cell`) and fold their content into the first column rather than scrolling sideways.

## Forms

- Build fields from `field` (`field.Field`, `field.Label`, `field.Error`), `input`, `textarea` and `native-select`. Mark an invalid field with `Attributes: {"data-invalid": true}` on `field.Field` and `aria-invalid="true"` on its control, and show the message in `field.Error`.
- Keep native validation (`required`, `type="email"`, `minlength`); the server validates again and answers 422 with the messages (`go-web`).
- Inline forms post with htmx and replace themselves (`hx-target="this" hx-swap="outerHTML"`), and add `hx-disable="find button"` against double submits.
- Use `alert` with `alert.VariantDestructive` for an error that belongs to the whole form.

## Tables

The worked example is `internal/notes`: a page with `ui.Search` above a `Table` region, sortable headers, a pager, and row actions.

```go
// The handler: the allowed sort keys (the first is the default), default direction and page size.
q := web.ParseTableQuery(r.URL.Query(), []string{"created", "title"}, true, 20)
rows, err := h.Q.ListNotes(ctx, db.ListNotesParams{UserID: u.ID, Search: q.SearchPtr(), Sort: q.Sort, Descending: q.Descending, PageOffset: q.Offset(), PageSize: q.Limit()})
total, err := h.Q.CountNotes(ctx, db.CountNotesParams{UserID: u.ID, Search: q.SearchPtr()})
return web.Render(w, r, http.StatusOK, Page(d), Table(d)) // a partial request gets only the region
```

```templ
@ui.Search(q, "/notes", "notes-table", "Search notes")     // outside the region
@ui.Region("notes-table") {
	… @ui.SortHeader(q, "/notes", "notes-table", "title", "Title") in a table.Head …
	@ui.Pager(q, "/notes", "notes-table", total)
}
```

- **State lives in the query string** (`q`, `sort`, `dir`, `page`, plus any filters). Every view is a URL that reloads, shares and survives back/forward.
- **Sorting is allow-listed:** `ParseTableQuery` accepts only the keys you pass, and the query maps each to SQL with `CASE` (`database`).
- **Extra filters** (a status, a date range) are ordinary query parameters. Put their controls inside the search form or give them the same `hx-get`/`hx-target`/`hx-include`; `TableQuery.Filters` carries them through sort and page links.
- Show an `empty.Empty` state when there are no rows, and say whether a search caused it.

## Stat cards and charts

- **Headline figures:** `@ui.StatGrid() { @ui.Stat("Open orders", "1 284", "Last 30 days") … }`. Format numbers, currency and dates in Go before they reach the template.
- **Charts are ECharts 6** (`assets/vendor/echarts.min.js`): `@ui.Chart(ui.ChartProps{ID, Option, Class: "h-64", Label})`. `Option` is an ordinary ECharts option (echarts.apache.org/en/option.html) as Go maps and slices: series, axes, tooltip, grid. Leave out colours and fonts; `app.js` builds a theme from the tokens (`--chart-1` … `--chart-5`, `--muted-foreground`, `--border`, `--popover`, the body font), converts them to rgb because ECharts cannot parse `oklch()`, and redraws on theme changes and resizes. Charts in swapped-in fragments initialise by themselves. `internal/dashboard` is the example.
- Give every chart a `Label` saying what it shows, and put the numbers that matter in a stat card or table too.

## Toasts, flash and copy

- `ui.Toast(toast.TypeSuccess, title, description)` in an htmx response shows a toast. Types are success, info, warning, error and loading.
- After a redirect, use `web.SetFlash(w, "success", "Saved")`; the next full page shows it.
- `ui.CopyButton(value, label)` copies a value to the clipboard (temporary passwords use it).
