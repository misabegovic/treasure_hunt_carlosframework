package admin

import (
	"net/http"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo/action"

	"treasurehunt/internal/treasurehunt/core"
)

const (
	teamsPage action.Path = "/admin/teams"
	teamPage  action.Path = "/admin/teams/{id}"
)

// counts are the admin dashboard's numbers.
type counts struct {
	Users, Admins, Flagged                       int64
	Locations, LocationTags                      int
	Hunts, Draft, Approved, Archived             int64
	HuntTags                                     int
	Clues, Adventures, InProgress, CompletedRuns int64
}

func (deps *Deps) dashboard(visit *action.Visit) {
	tx := deps.tx(visit)
	numbers, err := countAll(tx)
	if visit.Refused(err) {
		return
	}
	var flagged []core.User
	err = tx.Where("flagged_at IS NOT NULL").Order("flagged_at DESC").
		Find(&flagged).Error
	if visit.Refused(err) {
		return
	}
	visit.Render("admin/dashboard", http.StatusOK, map[string]any{
		"Section": "admin", "Counts": numbers, "Flagged": flagged})
}

func countAll(tx *gorm.DB) (counts, error) {
	var numbers counts
	count := func(model any, target *int64, where ...any) error {
		query := tx.Model(model)
		if len(where) > 0 {
			query = query.Where(where[0], where[1:]...)
		}
		return query.Count(target).Error
	}
	err := firstOf(count(&core.User{}, &numbers.Users),
		count(&core.User{}, &numbers.Admins, "admin = ?", true),
		count(&core.User{}, &numbers.Flagged, "flagged_at IS NOT NULL"),
		count(&core.Hunt{}, &numbers.Hunts),
		count(&core.Hunt{}, &numbers.Draft, "status = ?", core.Draft),
		count(&core.Hunt{}, &numbers.Approved, "status = ?", core.Approved),
		count(&core.Hunt{}, &numbers.Archived, "status = ?", core.Archived),
		count(&core.Clue{}, &numbers.Clues),
		count(&core.Adventure{}, &numbers.Adventures),
		count(&core.Adventure{}, &numbers.InProgress, "status = ?",
			core.InProgress),
		count(&core.Adventure{}, &numbers.CompletedRuns, "status = ?",
			core.Completed))
	if err != nil {
		return numbers, err
	}
	return numbers, countTags(tx, &numbers)
}

// countTags counts the locations and the distinct tags on locations and
// on hunts.
func countTags(tx *gorm.DB, numbers *counts) error {
	var locations []core.Location
	var hunts []core.Hunt
	err := firstOf(tx.Select("tags").Find(&locations).Error,
		tx.Select("tags").Find(&hunts).Error)
	numbers.Locations = len(locations)
	locationTags, huntTags := map[string]bool{}, map[string]bool{}
	for _, location := range locations {
		for _, tag := range location.Tags {
			locationTags[tag] = true
		}
	}
	for _, hunt := range hunts {
		for _, tag := range hunt.Tags {
			huntTags[tag] = true
		}
	}
	numbers.LocationTags, numbers.HuntTags = len(locationTags), len(huntTags)
	return err
}

func firstOf(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// teamRow is a team in the admin list, with its size.
type teamRow struct {
	core.Team
	Members int64
}

func (deps *Deps) teams(visit *action.Visit) {
	var rows []teamRow
	err := deps.tx(visit).Model(&core.Team{}).Select("teams.*, " +
		"(SELECT count(*) FROM team_memberships WHERE " +
		"team_memberships.team_id = teams.id) AS members").
		Order("created_at DESC, id DESC").Scan(&rows).Error
	if visit.Refused(err) {
		return
	}
	visit.Render("admin/teams", http.StatusOK, map[string]any{
		"Section": "admin", "Teams": rows})
}

func (deps *Deps) team(visit *action.Visit) {
	shown, err := deps.loadTeam(visit)
	if visit.Refused(err) {
		return
	}
	visit.Render("admin/team", http.StatusOK, shown)
}

// loadTeam reads the team in the path with its members and progress.
func (deps *Deps) loadTeam(visit *action.Visit) (map[string]any, error) {
	var team core.Team
	id, err := visit.PathID("id")
	if err == nil {
		err = found(deps.tx(visit).First(&team, id).Error)
	}
	if err != nil {
		return nil, err
	}
	members, err := core.TeamMembers(deps.tx(visit), team.ID)
	progress, progressErr := core.TeamProgress(deps.tx(visit), team.ID)
	return map[string]any{"Section": "admin", "Team": team,
			"Members": members, "Progress": progress},
		firstOf(err, progressErr)
}
