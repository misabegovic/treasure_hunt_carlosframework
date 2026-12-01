package treasurehunt_test

import (
	"fmt"
	"testing"

	"treasurehunt/internal/treasurehunt/core"
)

// playableHunt creates an approved hunt with clues at as many locations,
// each a few hundred meters apart around Vienna's Stephansplatz.
func (app *testApp) playableHunt(
	t *testing.T, name string, clues int,
) core.Hunt {
	t.Helper()
	hunt := core.Hunt{Name: name, Status: core.Approved,
		Description: "A walk through " + name}
	app.create(t, &hunt)
	for number := range clues {
		location := app.location(t, fmt.Sprintf("%s stop %d", name, number+1),
			48.2082+float64(number)*0.01, 16.3738)
		app.create(t, &core.Clue{HuntID: hunt.ID, LocationID: location.ID,
			Title:   fmt.Sprintf("Riddle %d", number+1),
			Riddle:  fmt.Sprintf("Where is stop %d?", number+1),
			Hints:   core.TextList{"Look up", "Look down"},
			FunFact: "Built long ago"})
	}
	return hunt
}

func (app *testApp) location(
	t *testing.T, name string, lat, long float64,
) core.Location {
	t.Helper()
	radius := int64(50)
	location := core.Location{Name: name, City: "Vienna",
		Country: "Austria", Lat: lat, Long: long, UnlockRadius: &radius}
	app.create(t, &location)
	return location
}

// clues lists a hunt's clues in play order.
func (app *testApp) clues(t *testing.T, hunt core.Hunt) []core.Clue {
	t.Helper()
	var clues []core.Clue
	err := app.database.Preload("Location").Where("hunt_id = ?", hunt.ID).
		Order("id").Find(&clues).Error
	if err != nil {
		t.Fatal(err)
	}
	return clues
}

func (app *testApp) reload(t *testing.T, row any, id int64) {
	t.Helper()
	if err := app.database.First(row, id).Error; err != nil {
		t.Fatalf("reload %T %d: %v", row, id, err)
	}
}
