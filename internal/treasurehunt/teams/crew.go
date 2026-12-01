package teams

import (
	"errors"
	"net/http"

	"amadan.net/rastrillo/rastrillo/action"
	"amadan.net/rastrillo/rastrillo/flash"
	"amadan.net/rastrillo/rastrillo/form"
	"amadan.net/rastrillo/rastrillo/op"

	"treasurehunt/internal/treasurehunt/core"
)

func (deps *Deps) create(visit *action.Visit) {
	parsed, err := visit.ReadForm(form.Field{Name: "name"})
	if visit.RefusedShowing(err, nameForm{parsed}) {
		return
	}
	_, err = deps.Game.CreateTeam(visit.Context(), viewer(visit).User.ID,
		parsed.String("name"))
	if alerted(visit, err, string(core.TeamPage)) ||
		visit.RefusedShowing(err, nameForm{parsed}) {
		return
	}
	deps.Notify(standingsTopic)
	visit.Flash("Team created!")
	visit.Redirect(string(core.TeamPage))
}

func (deps *Deps) joinForm(visit *action.Visit) {
	if inTeam(visit) {
		return
	}
	visit.Render("teams/join", http.StatusOK, map[string]any{
		"Section": "team"})
}

func (deps *Deps) join(visit *action.Visit) {
	parsed, err := visit.ReadForm(form.Field{Name: "invite_code"})
	if visit.Refused(err) {
		return
	}
	team, err := deps.Game.JoinTeam(visit.Context(), viewer(visit).User.ID,
		parsed.String("invite_code"))
	if alerted(visit, err, string(joinPage)) {
		return
	}
	deps.Notify(standingsTopic)
	visit.Flash("Joined " + team.Name + "!")
	visit.Redirect(string(core.TeamPage))
}

func (deps *Deps) leaveConfirm(visit *action.Visit) {
	team := viewer(visit).Team
	if alertedWithout(visit, team) {
		return
	}
	visit.Render("teams/leave", http.StatusOK, map[string]any{
		"Section": "team", "Team": team})
}

func (deps *Deps) leave(visit *action.Visit) {
	err := deps.Game.LeaveTeam(visit.Context(), viewer(visit).User.ID)
	if alerted(visit, err, string(core.TeamPage)) {
		return
	}
	deps.Notify(standingsTopic)
	visit.Flash("You left the team.")
	visit.Redirect(string(core.DashboardPage))
}

func (deps *Deps) regenerateCode(visit *action.Visit) {
	team := viewer(visit).Team
	if alertedWithout(visit, team) {
		return
	}
	err := deps.Game.RegenerateInviteCode(visit.Context(), team)
	if visit.Refused(err) {
		return
	}
	visit.Flash("New invite code generated.")
	visit.Redirect(string(core.TeamPage))
}

// alerted answers a refusal a player should read, an op.Conflict, as an
// alert on the page it sends them to. Other errors are left to the
// caller, so a form can show its own.
func alerted(visit *action.Visit, err error, back string) bool {
	var conflict op.Conflict
	if !errors.As(err, &conflict) {
		return false
	}
	flash.Set(visit.Response(), visit.Request(), "alert", conflict.Message)
	visit.Redirect(back)
	return true
}
