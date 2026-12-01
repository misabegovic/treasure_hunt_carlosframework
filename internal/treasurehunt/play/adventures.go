package play

import (
	"errors"
	"net/http"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo/action"
	"amadan.net/rastrillo/rastrillo/flash"
	"amadan.net/rastrillo/rastrillo/op"
	"amadan.net/rastrillo/rastrillo/scope"

	"treasurehunt/internal/treasurehunt/core"
)

func (deps *Deps) adventureStart(visit *action.Visit) {
	huntID, err := visit.PathID("id")
	if visit.Refused(err) {
		return
	}
	adventure, err := deps.Game.Start(visit.Context(),
		viewer(visit).User.ID, huntID)
	if resumed(visit, adventure, err) ||
		alerted(visit, err, core.HuntPage.For(huntID)) {
		return
	}
	deps.Notify(standingsTopic)
	visit.Flash("Adventure started! Good luck!")
	visit.Redirect(core.AdventurePage.For(adventure.ID))
}

func (deps *Deps) adventureShow(visit *action.Visit) {
	adventure, err := deps.adventure(visit)
	if visit.Refused(err) {
		return
	}
	err = deps.Game.EnsureCurrentClue(visit.Context(), &adventure)
	if visit.Refused(err) {
		return
	}
	shown, err := deps.loadPlay(deps.tx(visit), adventure, viewer(visit))
	if visit.Refused(err) {
		return
	}
	visit.Render("play/adventure", http.StatusOK, map[string]any{
		"Play": shown})
}

// adventure loads the adventure in the path: the player's own, or any
// for an admin. Another player's answers 404, as if it did not exist.
func (deps *Deps) adventure(visit *action.Visit) (core.Adventure, error) {
	id, err := visit.PathID("id")
	if err != nil {
		return core.Adventure{}, err
	}
	player := viewer(visit)
	query := deps.tx(visit)
	if !player.User.Admin {
		query = scope.Owned(query, player.User.ID)
	}
	var adventure core.Adventure
	err = query.First(&adventure, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return adventure, op.NotFound{}
	}
	return adventure, err
}

// resumed sends a player who already runs the hunt back to that run.
func resumed(visit *action.Visit, adventure core.Adventure, err error) bool {
	if !errors.Is(err, core.ErrAlreadyStarted) {
		return false
	}
	visit.Flash("You already have an active adventure for this hunt!")
	visit.Redirect(core.AdventurePage.For(adventure.ID))
	return true
}

// alerted answers a refusal a player should read, an op.Conflict, as an
// alert on the page it sends them back to; other refusals as Refused
// does.
func alerted(visit *action.Visit, err error, back string) bool {
	var conflict op.Conflict
	if !errors.As(err, &conflict) {
		return visit.Refused(err)
	}
	flash.Set(visit.Response(), visit.Request(), "alert", conflict.Message)
	visit.Redirect(back)
	return true
}
