// Package teams is a player's crew: making one, joining one with its
// invite code, leaving it, and its progress.
package teams

import (
	"embed"
	"net/http"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo/action"
	"amadan.net/rastrillo/rastrillo/flash"
	"amadan.net/rastrillo/rastrillo/form"

	"treasurehunt/internal/treasurehunt/core"
)

//go:embed templates
var Templates embed.FS

// Prefix starts each of this package's page names.
const Prefix = "teams/"

// Pages are this package's pages, each templates/<name>.html.
var Pages = []string{"teams/show", "teams/new", "teams/join",
	"teams/leave"}

// Deps is what the team screens need. Notify tells live pages the
// standings changed.
type Deps struct {
	Database *gorm.DB
	Game     *core.Game
	Notify   func(topics ...string)
}

const (
	joinPage       action.Path = "/team/join"
	leavePage      action.Path = "/team/leave"
	invitePage     action.Path = "/team/regenerate_code"
	standingsTopic             = "leaderboard"
)

// Mount adds the team screens behind the session guard it is given.
func Mount(
	routes *action.Routes, deps *Deps,
	session func(http.Handler) http.Handler,
) {
	routes.Group(func(player *action.Routes) {
		player.Guard("session", session)
		player.Get(core.TeamPage, deps.show)
		player.Post(core.TeamPage, deps.create)
		player.Get(core.NewTeamPage, deps.newTeam)
		player.Get(joinPage, deps.joinForm)
		player.Post(joinPage, deps.join)
		player.Get(leavePage, deps.leaveConfirm)
		player.Post(leavePage, deps.leave)
		player.Post(invitePage, deps.regenerateCode)
	})
}

func viewer(visit *action.Visit) core.Viewer {
	viewer, _ := core.ViewerFrom(visit.Context())
	return viewer
}

func (deps *Deps) show(visit *action.Visit) {
	team := viewer(visit).Team
	if alertedWithout(visit, team) {
		return
	}
	tx := deps.Database.WithContext(visit.Context())
	shown, err := loadTeam(tx, *team)
	if visit.Refused(err) {
		return
	}
	visit.Render("teams/show", http.StatusOK, map[string]any{
		"Section": "team", "Team": shown})
}

// teamView is the team page: who is in it, its progress per hunt, and
// whether it is locked by a finished hunt.
type teamView struct {
	Team     core.Team
	Members  []core.User
	Progress []core.TeamHunt
	Finished bool
}

func loadTeam(tx *gorm.DB, team core.Team) (teamView, error) {
	shown := teamView{Team: team}
	var err error
	if shown.Members, err = core.TeamMembers(tx, team.ID); err != nil {
		return shown, err
	}
	if shown.Progress, err = core.TeamProgress(tx, team.ID); err != nil {
		return shown, err
	}
	shown.Finished, err = core.TeamFinished(tx, team.ID)
	return shown, err
}

// alertedWithout sends a player with no team to make one.
func alertedWithout(visit *action.Visit, team *core.Team) bool {
	if team != nil {
		return false
	}
	flash.Set(visit.Response(), visit.Request(), "alert",
		"You are not in a team.")
	visit.Redirect(string(core.NewTeamPage))
	return true
}

// inTeam sends a player who already has a team to it.
func inTeam(visit *action.Visit) bool {
	if viewer(visit).Team == nil {
		return false
	}
	visit.Flash("You are already in a team.")
	visit.Redirect(string(core.TeamPage))
	return true
}

func (deps *Deps) newTeam(visit *action.Visit) {
	if inTeam(visit) {
		return
	}
	visit.Render("teams/new", http.StatusOK, map[string]any{
		"Section": "team"})
}

// nameForm shows the new team form again with what went wrong.
type nameForm struct{ parsed *form.Parsed }

func (again nameForm) ShowAgain(
	visit *action.Visit, status int, errors form.Errors,
) {
	visit.Render("teams/new", status, map[string]any{"Section": "team",
		"Name": again.parsed.String("name"), "Errors": errors})
}
