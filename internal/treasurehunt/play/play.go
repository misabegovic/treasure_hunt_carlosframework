// Package play is the player's side of the game: the dashboard, a hunt's
// brief, and an adventure with its location checks, claims and hints.
package play

import (
	"embed"
	"net/http"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo/action"

	"treasurehunt/internal/treasurehunt/core"
)

//go:embed templates
var Templates embed.FS

// Prefix starts each of this package's page names.
const Prefix = "play/"

// Pages are this package's pages, each templates/<name>.html.
var Pages = []string{"play/dashboard", "play/hunt", "play/adventure",
	"play/abandon", "play/force-claim"}

// Deps is what the player's screens need. Notify tells live pages the
// standings changed.
type Deps struct {
	Database *gorm.DB
	Game     *core.Game
	Notify   func(topics ...string)
}

// standingsTopic is the leaderboard's live topic.
const standingsTopic = "leaderboard"

const (
	legacyHomePage action.Path = "/home"
	startPage      action.Path = "/hunts/{id}/adventures"
	checkPage      action.Path = "/adventures/{id}/check_location"
	claimPage      action.Path = "/adventures/{id}/claim_clue"
	forceClaimPage action.Path = "/adventures/{id}/force_claim"
	hintPage       action.Path = "/adventures/{id}/increment_hint_usage"
	abandonPage    action.Path = "/adventures/{id}/abandon"
)

// Mount adds the player's screens: a hunt's brief is public, the rest
// behind the session guard it is given.
func Mount(
	routes *action.Routes, deps *Deps,
	session func(http.Handler) http.Handler,
) {
	routes.Get(legacyHomePage, deps.legacyHome)
	routes.Get(core.HuntPage, deps.huntShow)
	routes.Group(func(player *action.Routes) {
		player.Guard("session", session)
		player.Get(core.DashboardPage, deps.dashboard)
		player.Post(startPage, deps.adventureStart)
		player.Get(core.AdventurePage, deps.adventureShow)
		player.Post(checkPage, deps.locationCheck)
		player.Post(claimPage, deps.clueClaim)
		player.Get(forceClaimPage, deps.forceClaimConfirm)
		player.Post(forceClaimPage, deps.forceClaim)
		player.Post(hintPage, deps.hintReveal)
		player.Get(abandonPage, deps.abandonConfirm)
		player.Post(abandonPage, deps.abandon)
	})
}

// legacyHome keeps the Rails app's old /home links working.
func (deps *Deps) legacyHome(visit *action.Visit) {
	visit.Redirect(string(core.HomePage))
}

// viewer is the signed-in player; the session guard keeps the rest out.
func viewer(visit *action.Visit) core.Viewer {
	viewer, _ := core.ViewerFrom(visit.Context())
	return viewer
}

func (deps *Deps) tx(visit *action.Visit) *gorm.DB {
	return deps.Database.WithContext(visit.Context())
}
