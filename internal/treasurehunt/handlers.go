package treasurehunt

import (
	"net/http"

	"amadan.net/rastrillo/rastrillo/action"

	"treasurehunt/internal/treasurehunt/core"
)

// home is the landing page; a signed-in player starts at the dashboard.
func (app *App) home(visit *action.Visit) {
	if _, signedIn := core.ViewerFrom(visit.Context()); signedIn {
		visit.Redirect(string(core.DashboardPage))
		return
	}
	hunts, err := core.PlayableHunts(app.database.G.WithContext(
		visit.Context()))
	if visit.Refused(err) {
		return
	}
	visit.Render("index", http.StatusOK, map[string]any{"Hunts": hunts})
}

func (app *App) menu(visit *action.Visit) {
	visit.Render("menu", http.StatusOK, nil)
}

func (app *App) dashboard(visit *action.Visit) {
	visit.Render("menu", http.StatusOK, nil)
}
