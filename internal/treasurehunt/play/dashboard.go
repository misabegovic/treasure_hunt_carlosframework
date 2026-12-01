package play

import (
	"net/http"
	"strings"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo/action"

	"treasurehunt/internal/treasurehunt/core"
)

// route is one playable hunt as the dashboard shows it to a player.
type route struct {
	Hunt      core.HuntSummary
	Numeral   string
	State     string
	Adventure *core.Adventure
	Progress  progress
}

func (deps *Deps) dashboard(visit *action.Visit) {
	routes, err := dashboardRoutes(deps.tx(visit), viewer(visit).User.ID)
	if visit.Refused(err) {
		return
	}
	explorers, err := core.Explorers(deps.tx(visit), 5)
	if visit.Refused(err) {
		return
	}
	visit.Render("play/dashboard", http.StatusOK, map[string]any{
		"Section": "dashboard", "Routes": routes, "Explorers": explorers,
		"Greeting": greeting(viewer(visit).User)})
}

// dashboardRoutes pairs each playable hunt with the player's adventure
// on it: the running one, else the latest finished one.
func dashboardRoutes(tx *gorm.DB, userID int64) ([]route, error) {
	hunts, err := core.PlayableHunts(tx)
	if err != nil {
		return nil, err
	}
	var adventures []core.Adventure
	err = tx.Where("user_id = ? AND status IN ?", userID,
		[]core.AdventureStatus{core.InProgress, core.Completed}).
		Order("updated_at DESC").Find(&adventures).Error
	routes := make([]route, len(hunts))
	for index, hunt := range hunts {
		routes[index] = newRoute(index, hunt, adventures)
	}
	return routes, err
}

func newRoute(
	index int, hunt core.HuntSummary, adventures []core.Adventure,
) route {
	shown := route{Hunt: hunt, Numeral: numeral(index), State: "idle"}
	for _, state := range []core.AdventureStatus{
		core.InProgress, core.Completed} {
		for _, adventure := range adventures {
			if adventure.HuntID == hunt.ID && adventure.Status == state &&
				shown.Adventure == nil {
				shown.Adventure = &adventure
				shown.State = map[core.AdventureStatus]string{
					core.InProgress: "active", core.Completed: "done"}[state]
			}
		}
	}
	solved := 0
	if shown.Adventure != nil {
		solved = len(shown.Adventure.SolvedClueIDs)
	}
	shown.Progress = newProgress(solved, int(hunt.ClueCount))
	return shown
}

// numeral is a route's number as the Rails app wrote it: I, II, III.
func numeral(index int) string {
	numerals := []string{"I", "II", "III", "IV", "V", "VI", "VII",
		"VIII", "IX", "X"}
	if index < len(numerals) {
		return numerals[index]
	}
	return strings.Repeat("I", index+1)
}

// greeting is the first word of the player's name, capitalized.
func greeting(user core.User) string {
	words := strings.FieldsFunc(user.DisplayName(), func(letter rune) bool {
		return letter == ' ' || letter == '.' || letter == '_'
	})
	if len(words) == 0 {
		return ""
	}
	first := strings.ToLower(words[0])
	return strings.ToUpper(first[:1]) + first[1:]
}
