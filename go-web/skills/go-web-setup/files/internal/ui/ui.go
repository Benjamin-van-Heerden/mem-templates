// Package ui holds the app's layouts, the signed-in shell and the shared building blocks of pages: tables, stat
// cards, charts, toasts. shadcn-templ's components are in ui/components (added with its CLI, edited only through
// their variants). Features compose these; they do not restyle them.
package ui

import (
	"context"
	"strings"

	"github.com/a-h/templ"

	"app/internal/auth"
	"app/internal/ui/components/icon"
)

// AppName is the product name in titles, the shell and the login page. Set during setup (branding).
const AppName = "App"

// NavItem is one page in the signed-in navigation. Nav is the only list of pages: adding a page means adding it here.
type NavItem struct {
	Href       string
	Label      string
	Icon       func(...icon.Props) templ.Component
	Permission auth.Permission
}

var Nav = []NavItem{
	{Href: "/dashboard", Label: "Dashboard", Icon: icon.LayoutDashboard, Permission: auth.AppUse},
	{Href: "/notes", Label: "Notes", Icon: icon.NotebookPen, Permission: auth.AppUse},
	{Href: "/admin/users", Label: "Users", Icon: icon.Users, Permission: auth.UsersManage},
}

func visibleNav(ctx context.Context) []NavItem {
	var items []NavItem
	for _, it := range Nav {
		if auth.Can(ctx, it.Permission) {
			items = append(items, it)
		}
	}
	return items
}

type pathKey struct{}

// WithPath records the request path for the shell's active-page marker. The server sets it for every request.
func WithPath(ctx context.Context, path string) context.Context {
	return context.WithValue(ctx, pathKey{}, path)
}

func isActive(ctx context.Context, href string) bool {
	path, _ := ctx.Value(pathKey{}).(string)
	return path == href || strings.HasPrefix(path, href+"/")
}

// Flash is a message carried to the next page across a redirect (see web.SetFlash), shown as a toast.
type flashKey struct{}

// WithFlash puts a flash message into the context for the layout to show.
func WithFlash(ctx context.Context, kind, message string) context.Context {
	return context.WithValue(ctx, flashKey{}, [2]string{kind, message})
}

func flash(ctx context.Context) (kind, message string, ok bool) {
	f, ok := ctx.Value(flashKey{}).([2]string)
	return f[0], f[1], ok
}
