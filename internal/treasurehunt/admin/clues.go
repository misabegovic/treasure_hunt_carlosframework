package admin

import (
	"errors"
	"fmt"
	"net/http"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo/action"
	"amadan.net/rastrillo/rastrillo/form"

	"treasurehunt/internal/treasurehunt/core"
)

const (
	cluesPage      action.Path = "/admin/clues"
	newCluePage    action.Path = "/admin/clues/new"
	cluePage       action.Path = "/admin/clues/{id}"
	editCluePage   action.Path = "/admin/clues/{id}/edit"
	deleteCluePage action.Path = "/admin/clues/{id}/delete"
)

var clueFields = fields("hunt_id", "location_id", "difficulty", "title",
	"riddle", "description", "reasoning", "hints", "fun_fact")

func mountClues(routes *action.Routes, deps *Deps) {
	routes.Get(cluesPage, deps.clues)
	routes.Post(cluesPage, deps.clueCreate)
	routes.Get(newCluePage, deps.clueNew)
	routes.Get(cluePage, deps.clue)
	routes.Post(cluePage, deps.clueUpdate)
	routes.Get(editCluePage, deps.clueEdit)
	routes.Get(deleteCluePage, deps.clueDeleteConfirm)
	routes.Post(deleteCluePage, deps.clueDelete)
}

// clues lists every clue, newest first, or one hunt's with ?hunt_id.
func (deps *Deps) clues(visit *action.Visit) {
	query := deps.tx(visit).Preload("Hunt").Preload("Location").
		Order("created_at DESC, id DESC")
	huntID := visit.Request().URL.Query().Get("hunt_id")
	if huntID != "" {
		query = query.Where("hunt_id = ?", huntID)
	}
	var clues []core.Clue
	if visit.Refused(query.Find(&clues).Error) {
		return
	}
	visit.Render("admin/clues", http.StatusOK, map[string]any{
		"Section": "admin", "Clues": clues, "HuntID": huntID})
}

func (deps *Deps) clue(visit *action.Visit) {
	clue, err := deps.loadClue(visit)
	if visit.Refused(err) {
		return
	}
	visit.Render("admin/clue", http.StatusOK, map[string]any{
		"Section": "admin", "Clue": clue})
}

func (deps *Deps) clueNew(visit *action.Visit) {
	input := values{"difficulty": string(core.Easy),
		"hunt_id": visit.Request().URL.Query().Get("hunt_id")}
	data, err := clueForm(deps.tx(visit), input, 0)
	if visit.Refused(err) {
		return
	}
	visit.Render("admin/clue-form", http.StatusOK, data)
}

func (deps *Deps) clueEdit(visit *action.Visit) {
	clue, err := deps.loadClue(visit)
	if visit.Refused(err) {
		return
	}
	data, err := clueForm(deps.tx(visit), clueValues(clue), clue.ID)
	if visit.Refused(err) {
		return
	}
	visit.Render("admin/clue-form", http.StatusOK, data)
}

func (deps *Deps) clueCreate(visit *action.Visit) {
	parsed, err := visit.ReadForm(clueFields...)
	shown, choicesErr := clueAgain(deps.tx(visit), parsed, 0)
	if visit.Refused(choicesErr) || visit.RefusedShowing(err, shown) {
		return
	}
	clue, err := saveClue(deps.tx(visit), 0, echoOf(parsed))
	if visit.RefusedShowing(err, shown) {
		return
	}
	visit.Flash("Clue was successfully created.")
	visit.Redirect(cluePage.For(clue.ID))
}

func (deps *Deps) clueUpdate(visit *action.Visit) {
	parsed, err := visit.ReadForm(clueFields...)
	id, idErr := visit.PathID("id")
	shown, choicesErr := clueAgain(deps.tx(visit), parsed, id)
	if visit.Refused(errors.Join(idErr, choicesErr)) ||
		visit.RefusedShowing(err, shown) {
		return
	}
	_, err = saveClue(deps.tx(visit), id, echoOf(parsed))
	if visit.RefusedShowing(err, shown) {
		return
	}
	visit.Flash("Clue was successfully updated.")
	visit.Redirect(cluePage.For(id))
}

func (deps *Deps) clueDeleteConfirm(visit *action.Visit) {
	clue, err := deps.loadClue(visit)
	if visit.Refused(err) {
		return
	}
	visit.Render("admin/delete", http.StatusOK, deletion("clue",
		fmt.Sprintf("%s at %s", clue.Hunt.Name, clue.Location.Name),
		cluePage.For(clue.ID), deleteCluePage.For(clue.ID),
		"Players on it move on to the hunt's next clue."))
}

func (deps *Deps) clueDelete(visit *action.Visit) {
	id, err := visit.PathID("id")
	if visit.Refused(err) {
		return
	}
	err = deleteRow(deps.tx(visit), &core.Clue{}, id)
	if visit.Refused(err) {
		return
	}
	deps.Notify(standingsTopic)
	visit.Flash("Clue was successfully deleted.")
	visit.Redirect(string(cluesPage))
}

func (deps *Deps) loadClue(visit *action.Visit) (core.Clue, error) {
	var clue core.Clue
	id, err := visit.PathID("id")
	if err != nil {
		return clue, err
	}
	return clue, found(deps.tx(visit).Preload("Hunt").Preload("Location").
		First(&clue, id).Error)
}

// clueForm is what the clue form draws: its values, and every hunt and
// location to choose from, by name.
func clueForm(tx *gorm.DB, input values, id int64) (map[string]any, error) {
	data := formData(input, id)
	var hunts []core.Hunt
	var locations []core.Location
	err := errors.Join(tx.Order("name").Find(&hunts).Error,
		tx.Order("name").Find(&locations).Error)
	data["Hunts"], data["Locations"] = hunts, locations
	return data, err
}

func clueAgain(tx *gorm.DB, parsed *form.Parsed, id int64) (again, error) {
	data, err := clueForm(tx, nil, id)
	return again{page: "admin/clue-form", parsed: parsed, data: data}, err
}
