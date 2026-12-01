package core_test

import (
	"errors"
	"math"
	"testing"

	"amadan.net/rastrillo/rastrillo/op"

	"treasurehunt/internal/treasurehunt/core"
)

func TestDistanceIsZeroForOnePoint(t *testing.T) {
	t.Parallel()
	if got := core.Distance(48.2, 16.37, 48.2, 16.37); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestDistanceOfADegreeOfLatitudeIsAbout111Kilometers(t *testing.T) {
	t.Parallel()
	got := core.Distance(0, 0, 1, 0)
	if math.Abs(got-111_195) > 100 {
		t.Fatalf("got %v, want about 111195 meters", got)
	}
	back := core.Distance(1, 0, 0, 0)
	if math.Abs(got-back) > 1e-6 {
		t.Fatalf("not symmetric: %v and %v", got, back)
	}
}

func TestDistanceCrossesTheAntimeridian(t *testing.T) {
	t.Parallel()
	got := core.Distance(0, 179.9, 0, -179.9)
	if math.Abs(got-22_239) > 50 {
		t.Fatalf("got %v, want about 22239 meters", got)
	}
}

func TestTemperatureWordsHowCloseACheckCame(t *testing.T) {
	t.Parallel()
	for distance, level := range map[float64]string{0: "hot", 50: "hot",
		75: "warm", 100: "warm", 150: "closer", 200: "closer",
		201: "cold", 5000: "cold"} {
		if got := core.TemperatureAt(distance).Level; got != level {
			t.Errorf("%vm: got %s, want %s", distance, got, level)
		}
	}
}

func TestStartBeginsAtTheFirstClue(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, clues := here.hunt(3)
	adventure := here.start(here.player("ada@example.com"), hunt)
	if adventure.Status != core.InProgress ||
		*adventure.CurrentClueID != clues[0].ID {
		t.Fatalf("got %+v, want in progress at clue %d", adventure,
			clues[0].ID)
	}
}

func TestStartReturnsTheRunningAdventureInsteadOfASecond(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, _ := here.hunt(2)
	ada := here.player("ada@example.com")
	first := here.start(ada, hunt)
	again, err := here.game.Start(t.Context(), ada.ID, hunt.ID)
	if !errors.Is(err, core.ErrAlreadyStarted) || again.ID != first.ID {
		t.Fatalf("got %v and %d, want ErrAlreadyStarted with %d", err,
			again.ID, first.ID)
	}
}

func TestStartRefusesAHuntWithoutClues(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, _ := here.hunt(0)
	_, err := here.game.Start(t.Context(),
		here.player("ada@example.com").ID, hunt.ID)
	wantRefusal(t, err, "This hunt has no clues yet and cannot be started.")
}

func TestStartDoesNotFindADraftHunt(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, _ := here.hunt(1)
	here.database.Model(&hunt).Update("status", core.Draft)
	_, err := here.game.Start(t.Context(),
		here.player("ada@example.com").ID, hunt.ID)
	if !errors.As(err, &op.NotFound{}) {
		t.Fatalf("got %v, want not found", err)
	}
}

func TestAbandonEndsTheRunAndFreesTheHunt(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, _ := here.hunt(2)
	ada := here.player("ada@example.com")
	adventure := here.start(ada, hunt)
	if err := here.game.Abandon(t.Context(), &adventure); err != nil {
		t.Fatal(err)
	}
	here.reload(&adventure)
	if adventure.Status != core.Abandoned || adventure.CurrentClueID != nil {
		t.Fatalf("got %+v, want abandoned with no clue", adventure)
	}
	wantRefusal(t, here.game.Abandon(t.Context(), &adventure),
		"Only in-progress adventures can be abandoned.")
	here.start(ada, hunt)
}

func TestEnsureCurrentClueSkipsSolvedClues(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, clues := here.hunt(3)
	adventure := here.start(here.player("ada@example.com"), hunt)
	here.database.Model(&adventure).Updates(map[string]any{
		"current_clue_id": nil, "solved_clue_ids": core.IDList{clues[0].ID}})
	here.reload(&adventure)
	if err := here.game.EnsureCurrentClue(t.Context(), &adventure); err != nil {
		t.Fatal(err)
	}
	here.reload(&adventure)
	if *adventure.CurrentClueID != clues[1].ID {
		t.Fatalf("current clue %d, want %d", *adventure.CurrentClueID,
			clues[1].ID)
	}
}

func TestExplorersRankFinishersThenSolvers(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, _ := here.hunt(2)
	ada, bob := here.player("ada@example.com"), here.player("bob@example.com")
	carol := here.player("carol@example.com")
	here.team("Rubyists", ada, carol)
	for _, user := range []core.User{ada, bob} {
		adventure := here.start(user, hunt)
		here.solve(&adventure)
	}
	adventure := here.start(carol, hunt)
	here.solve(&adventure)
	here.solve(&adventure)
	standings, err := core.Explorers(here.database, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(standings) != 2 || standings[0].Name != "Rubyists" ||
		standings[0].Completed != 2 || standings[1].Name != "bob" {
		t.Fatalf("got %+v, want Rubyists with two finished, then bob",
			standings)
	}
}

func TestCheckLocationOutsideTheRadiusIssuesNoToken(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, clues := here.hunt(2)
	adventure := here.start(here.player("ada@example.com"), hunt)
	check, err := here.game.CheckLocation(t.Context(), &adventure,
		at(clues[1]))
	if err != nil {
		t.Fatal(err)
	}
	here.reload(&adventure)
	if check.CanClaim || check.Temperature.Level != "cold" ||
		adventure.ClaimToken != "" {
		t.Fatalf("got %+v with token %q, want a cold check and no token",
			check, adventure.ClaimToken)
	}
	if adventure.LastCheckAt == nil || *adventure.LastCheckLat !=
		clues[1].Location.Lat {
		t.Fatal("the check was not recorded")
	}
}
