package admin

import (
	"net/http"

	"amadan.net/rastrillo/rastrillo/action"

	"treasurehunt/internal/treasurehunt/core"
)

const (
	locationsPage      action.Path = "/admin/locations"
	newLocationPage    action.Path = "/admin/locations/new"
	locationPage       action.Path = "/admin/locations/{id}"
	editLocationPage   action.Path = "/admin/locations/{id}/edit"
	deleteLocationPage action.Path = "/admin/locations/{id}/delete"
)

var locationFields = fields("name", "lat", "long", "country", "city",
	"difficulty", "unlock_radius", "description", "reasoning", "tags")

func mountLocations(routes *action.Routes, deps *Deps) {
	routes.Get(locationsPage, deps.locations)
	routes.Post(locationsPage, deps.locationCreate)
	routes.Get(newLocationPage, deps.locationNew)
	routes.Get(locationPage, deps.location)
	routes.Post(locationPage, deps.locationUpdate)
	routes.Get(editLocationPage, deps.locationEdit)
	routes.Get(deleteLocationPage, deps.locationDeleteConfirm)
	routes.Post(deleteLocationPage, deps.locationDelete)
}

func (deps *Deps) locations(visit *action.Visit) {
	var locations []core.Location
	err := deps.tx(visit).Order("created_at DESC, id DESC").
		Find(&locations).Error
	if visit.Refused(err) {
		return
	}
	visit.Render("admin/locations", http.StatusOK, map[string]any{
		"Section": "admin", "Locations": locations})
}

func (deps *Deps) location(visit *action.Visit) {
	location, err := deps.loadLocation(visit)
	if visit.Refused(err) {
		return
	}
	visit.Render("admin/location", http.StatusOK, map[string]any{
		"Section": "admin", "Location": location})
}

func (deps *Deps) locationNew(visit *action.Visit) {
	visit.Render("admin/location-form", http.StatusOK,
		formData(values{"difficulty": string(core.Easy)}, 0))
}

func (deps *Deps) locationEdit(visit *action.Visit) {
	location, err := deps.loadLocation(visit)
	if visit.Refused(err) {
		return
	}
	visit.Render("admin/location-form", http.StatusOK,
		formData(locationValues(location), location.ID))
}

func (deps *Deps) locationCreate(visit *action.Visit) {
	parsed, err := visit.ReadForm(locationFields...)
	shown := again{"admin/location-form", parsed, formData(nil, 0)}
	if visit.RefusedShowing(err, shown) {
		return
	}
	location, err := saveLocation(deps.tx(visit), 0, echoOf(parsed))
	if visit.RefusedShowing(err, shown) {
		return
	}
	visit.Flash("Location was successfully created.")
	visit.Redirect(locationPage.For(location.ID))
}

func (deps *Deps) locationUpdate(visit *action.Visit) {
	parsed, err := visit.ReadForm(locationFields...)
	id, idErr := visit.PathID("id")
	shown := again{"admin/location-form", parsed, formData(nil, id)}
	if visit.Refused(idErr) || visit.RefusedShowing(err, shown) {
		return
	}
	_, err = saveLocation(deps.tx(visit), id, echoOf(parsed))
	if visit.RefusedShowing(err, shown) {
		return
	}
	visit.Flash("Location was successfully updated.")
	visit.Redirect(locationPage.For(id))
}

func (deps *Deps) locationDeleteConfirm(visit *action.Visit) {
	location, err := deps.loadLocation(visit)
	if visit.Refused(err) {
		return
	}
	visit.Render("admin/delete", http.StatusOK, deletion("location",
		location.Name, locationPage.For(location.ID),
		deleteLocationPage.For(location.ID),
		"Its clues in every hunt are deleted with it."))
}

func (deps *Deps) locationDelete(visit *action.Visit) {
	id, err := visit.PathID("id")
	if visit.Refused(err) {
		return
	}
	err = deleteRow(deps.tx(visit), &core.Location{}, id)
	if visit.Refused(err) {
		return
	}
	deps.Notify(standingsTopic)
	visit.Flash("Location was successfully deleted.")
	visit.Redirect(string(locationsPage))
}

func (deps *Deps) loadLocation(visit *action.Visit) (core.Location, error) {
	var location core.Location
	id, err := visit.PathID("id")
	if err != nil {
		return location, err
	}
	return location, found(deps.tx(visit).First(&location, id).Error)
}
