package treasurehunt

import (
	"net/http"

	"amadan.net/rastrillo/rastrillo/action"
)

func (app *App) home(visit *action.Visit) {
	visit.Render("index", http.StatusOK, nil)
}

func (app *App) menu(visit *action.Visit) {
	visit.Render("menu", http.StatusOK, nil)
}
