package treasurehunt

import (
	"net/http"

	"amadan.net/rastrillo/rastrillo/action"
	"amadan.net/rastrillo/rastrillo/csrf"

	"treasurehunt/internal/treasurehunt/admin"
	"treasurehunt/internal/treasurehunt/board"
	"treasurehunt/internal/treasurehunt/core"
	"treasurehunt/internal/treasurehunt/play"
	"treasurehunt/internal/treasurehunt/teams"
)

const livePage action.Path = "/live"
const menuPage action.Path = "/menu"

// Routes registers everything the app serves. The API and MCP are outside
// the page group: a bearer token is their only credential, so they get no
// CSRF check and no page middleware.
func Routes(routes *action.Routes, app *App) {
	routes.Mount("/static", assets.Handler(), "static")
	routes.Mount("/api/v1/mcp", app.mcp, "mcp")
	routes.Mount("/api/v1", app.api, "api")
	routes.Mount("/pow", http.StripPrefix("/pow/", powAssets.Handler()),
		"pow")
	app.mountPWA(routes)
	// Every page and form goes in this group: it is what checks CSRF.
	routes.Group(func(guarded *action.Routes) {
		guarded.Guard("csrf", csrf.Protect(app.origin))
		guarded.Guard("pages", pages.Middleware)
		// The layout reads the session on every page.
		guarded.Guard("signedIn", app.sessions.Middleware)
		guarded.Guard("viewer", app.viewer)
		app.mountSignin(guarded)
		guarded.Get(core.HomePage, app.home)
		guarded.Get(menuPage, app.menu)
		guarded.Handle(http.MethodGet, livePage, app.live.Handler(), "live")
		play.Mount(guarded, app.play, app.sessions.Require)
		teams.Mount(guarded, app.teams, app.sessions.Require)
		board.Mount(guarded, app.board)
		admin.Mount(guarded, app.admin, admin.Guards{
			Session: app.sessions.Require, Admin: requireAdmin})
	})
}
