package core_test

import (
	"testing"

	rubyconfaustria "treasurehunt/examples/rubyconf_austria"
	"treasurehunt/internal/treasurehunt/core"
)

func TestTheViennaExampleSeedsOnceHoweverOftenItRuns(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	for range 2 {
		counts, err := core.SeedHunts(here.database, rubyconfaustria.Hunts)
		if err != nil {
			t.Fatal(err)
		}
		if counts != (core.SeedCounts{Hunts: 2, Locations: 34, Clues: 39}) {
			t.Fatalf("got %+v", counts)
		}
	}
	var hunts, locations, clues int64
	here.database.Model(&core.Hunt{}).Count(&hunts)
	here.database.Model(&core.Location{}).Count(&locations)
	here.database.Model(&core.Clue{}).Count(&clues)
	if hunts != 2 || locations != 34 || clues != 39 {
		t.Fatalf("%d hunts, %d locations, %d clues after two runs", hunts,
			locations, clues)
	}
	playable, err := core.PlayableHunts(here.database)
	if err != nil || len(playable) != 2 || playable[0].ClueCount != 19 {
		t.Fatalf("got %+v, %v", playable, err)
	}
}

func TestEnsureAdminPromotesOrCreates(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	ada := here.player("ada@example.com")
	hash := func() (string, error) { return "hashed", nil }
	created, err := core.EnsureAdmin(here.database, ada.Email, hash)
	here.database.First(&ada, ada.ID)
	if err != nil || created || !ada.Admin {
		t.Fatalf("promote: %v, %v, admin %v", created, err, ada.Admin)
	}
	created, err = core.EnsureAdmin(here.database, "new@example.com", hash)
	if err != nil || !created {
		t.Fatalf("create: %v, %v", created, err)
	}
}
