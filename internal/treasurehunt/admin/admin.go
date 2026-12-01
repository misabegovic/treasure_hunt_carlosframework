// Package admin is the admin area: the dashboard, the hunts, locations
// and clues that make up the game, the attendees, and the teams.
package admin

import (
	"embed"
	"net/http"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo/action"
	"amadan.net/rastrillo/rastrillo/blobs"

	"treasurehunt/internal/treasurehunt/core"
)

//go:embed templates
var Templates embed.FS

// Prefix starts each of this package's page names.
const Prefix = "admin/"

// Pages are this package's pages, each templates/<name>.html.
var Pages = []string{"admin/dashboard",
	"admin/locations", "admin/location", "admin/location-form",
	"admin/hunts", "admin/hunt", "admin/hunt-form", "admin/treasure-image",
	"admin/clues", "admin/clue", "admin/clue-form", "admin/delete",
	"admin/attendees", "admin/attendee-form", "admin/bulk-form",
	"admin/bulk-results", "admin/teams", "admin/team"}

// Deps is what the admin screens need: the database, and the store
// that keeps treasure photos.
type Deps struct {
	Database *gorm.DB
	Photos   blobs.Store
	Notify   func(topics ...string)
}

// Guards are the middleware the admin area sits behind.
type Guards struct {
	Session, Admin func(http.Handler) http.Handler
}

// Mount adds the admin area behind both guards, and the treasure photo
// behind the session guard alone, since finishers see it too.
func Mount(routes *action.Routes, deps *Deps, guards Guards) {
	routes.Group(func(signedIn *action.Routes) {
		signedIn.Guard("session", guards.Session)
		signedIn.Get(treasurePhotoPage, deps.treasurePhoto)
		signedIn.Group(func(admins *action.Routes) {
			admins.Guard("admin", guards.Admin)
			admins.Get(core.AdminPage, deps.dashboard)
			admins.Post(unflagPage, deps.unflag)
			mountLocations(admins, deps)
			mountHunts(admins, deps)
			mountClues(admins, deps)
			mountAttendees(admins, deps)
			admins.Get(teamsPage, deps.teams)
			admins.Get(teamPage, deps.team)
		})
	})
}

func (deps *Deps) tx(visit *action.Visit) *gorm.DB {
	return deps.Database.WithContext(visit.Context())
}
