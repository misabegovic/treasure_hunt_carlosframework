package admin

import (
	"net/http"

	"amadan.net/rastrillo/rastrillo/action"

	"treasurehunt/internal/treasurehunt/core"
)

const (
	huntsPage      action.Path = "/admin/hunts"
	newHuntPage    action.Path = "/admin/hunts/new"
	huntPage       action.Path = "/admin/hunts/{id}"
	editHuntPage   action.Path = "/admin/hunts/{id}/edit"
	deleteHuntPage action.Path = "/admin/hunts/{id}/delete"
	claimedPage    action.Path = "/admin/hunts/{id}/treasure_claim"
	availablePage  action.Path = "/admin/hunts/{id}/treasure_available"
	photoFormPage  action.Path = "/admin/hunts/{id}/treasure_image"
)

var huntFields = fields("name", "description", "status", "difficulty",
	"hunt_type", "language", "tags", "estimated_duration_min",
	"completion_message", "treasure_location", "treasure_access_code",
	"treasure_hint")

func mountHunts(routes *action.Routes, deps *Deps) {
	routes.Get(huntsPage, deps.hunts)
	routes.Post(huntsPage, deps.huntCreate)
	routes.Get(newHuntPage, deps.huntNew)
	routes.Get(huntPage, deps.hunt)
	routes.Post(huntPage, deps.huntUpdate)
	routes.Get(editHuntPage, deps.huntEdit)
	routes.Get(deleteHuntPage, deps.huntDeleteConfirm)
	routes.Post(deleteHuntPage, deps.huntDelete)
	routes.Post(claimedPage, deps.treasureClaimed)
	routes.Post(availablePage, deps.treasureAvailable)
	routes.Get(photoFormPage, deps.photoForm)
	routes.Post(photoFormPage, deps.photoUpload)
}

func (deps *Deps) hunts(visit *action.Visit) {
	var hunts []core.Hunt
	err := deps.tx(visit).Order("created_at DESC, id DESC").
		Find(&hunts).Error
	if visit.Refused(err) {
		return
	}
	visit.Render("admin/hunts", http.StatusOK, map[string]any{
		"Section": "admin", "Hunts": hunts})
}

func (deps *Deps) hunt(visit *action.Visit) {
	shown, err := deps.loadHuntView(visit)
	if visit.Refused(err) {
		return
	}
	visit.Render("admin/hunt", http.StatusOK, map[string]any{
		"Section": "admin", "Hunt": shown})
}

func (deps *Deps) huntNew(visit *action.Visit) {
	visit.Render("admin/hunt-form", http.StatusOK, formData(values{
		"status": string(core.Draft), "difficulty": string(core.Easy),
		"hunt_type": string(core.ForFun), "language": "en"}, 0))
}

func (deps *Deps) huntEdit(visit *action.Visit) {
	hunt, err := deps.loadHunt(visit)
	if visit.Refused(err) {
		return
	}
	visit.Render("admin/hunt-form", http.StatusOK,
		formData(huntValues(hunt), hunt.ID))
}

func (deps *Deps) huntCreate(visit *action.Visit) {
	parsed, err := visit.ReadForm(huntFields...)
	shown := again{"admin/hunt-form", parsed, formData(nil, 0)}
	if visit.RefusedShowing(err, shown) {
		return
	}
	hunt, err := saveHunt(deps.tx(visit), 0, echoOf(parsed))
	if visit.RefusedShowing(err, shown) {
		return
	}
	visit.Flash("Hunt was successfully created.")
	visit.Redirect(huntPage.For(hunt.ID))
}

func (deps *Deps) huntUpdate(visit *action.Visit) {
	parsed, err := visit.ReadForm(huntFields...)
	id, idErr := visit.PathID("id")
	shown := again{"admin/hunt-form", parsed, formData(nil, id)}
	if visit.Refused(idErr) || visit.RefusedShowing(err, shown) {
		return
	}
	_, err = saveHunt(deps.tx(visit), id, echoOf(parsed))
	if visit.RefusedShowing(err, shown) {
		return
	}
	deps.Notify(standingsTopic)
	visit.Flash("Hunt was successfully updated.")
	visit.Redirect(huntPage.For(id))
}

func (deps *Deps) huntDeleteConfirm(visit *action.Visit) {
	hunt, err := deps.loadHunt(visit)
	if visit.Refused(err) {
		return
	}
	visit.Render("admin/delete", http.StatusOK, deletion("hunt", hunt.Name,
		huntPage.For(hunt.ID), deleteHuntPage.For(hunt.ID),
		"Its clues and every player's adventures on it are deleted with it."))
}

func (deps *Deps) huntDelete(visit *action.Visit) {
	id, err := visit.PathID("id")
	if visit.Refused(err) {
		return
	}
	err = deleteRow(deps.tx(visit), &core.Hunt{}, id)
	if visit.Refused(err) {
		return
	}
	deps.Notify(standingsTopic)
	visit.Flash("Hunt was successfully deleted.")
	visit.Redirect(string(huntsPage))
}

func (deps *Deps) loadHunt(visit *action.Visit) (core.Hunt, error) {
	var hunt core.Hunt
	id, err := visit.PathID("id")
	if err != nil {
		return hunt, err
	}
	return hunt, found(deps.tx(visit).First(&hunt, id).Error)
}

// huntView is a hunt's admin page: the hunt with its clues and their
// locations.
type huntView struct {
	core.Hunt
	Clues []core.Clue
}

func (deps *Deps) loadHuntView(visit *action.Visit) (huntView, error) {
	hunt, err := deps.loadHunt(visit)
	if err != nil {
		return huntView{}, err
	}
	shown := huntView{Hunt: hunt}
	return shown, deps.tx(visit).Preload("Location").
		Where("hunt_id = ?", hunt.ID).Order("id").Find(&shown.Clues).Error
}
