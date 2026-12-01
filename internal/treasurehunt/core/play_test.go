package core_test

import (
	"errors"
	"testing"
	"time"

	"treasurehunt/internal/treasurehunt/core"
)

// checkIn stands on the current clue and returns the token it issued.
func (here *world) checkIn(adventure *core.Adventure, clue core.Clue) string {
	here.t.Helper()
	check, err := here.game.CheckLocation(here.t.Context(), adventure,
		at(clue))
	if err != nil || !check.CanClaim {
		here.t.Fatalf("check in: %+v, %v", check, err)
	}
	here.pass(core.MinCheckInterval)
	return adventure.ClaimToken
}

func TestCheckLocationInsideTheRadiusIssuesATwoMinuteToken(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, clues := here.hunt(2)
	adventure := here.start(here.player("ada@example.com"), hunt)
	check, err := here.game.CheckLocation(t.Context(), &adventure,
		core.Reading{Lat: clues[0].Location.Lat + 0.0002,
			Long: clues[0].Location.Long})
	if err != nil {
		t.Fatal(err)
	}
	here.reload(&adventure)
	if !check.CanClaim || check.Temperature.Level != "hot" ||
		check.Radius != 50 || len(adventure.ClaimToken) != 64 {
		t.Fatalf("got %+v, token %q", check, adventure.ClaimToken)
	}
	if !adventure.ClaimTokenExpiresAt.Equal(here.now.Add(2 * time.Minute)) {
		t.Fatalf("expires %v, want two minutes on",
			adventure.ClaimTokenExpiresAt)
	}
}

func TestCheckLocationFallsBackToFiftyMeters(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, clues := here.hunt(1)
	here.database.Model(clues[0].Location).Update("unlock_radius", nil)
	adventure := here.start(here.player("ada@example.com"), hunt)
	check, err := here.game.CheckLocation(t.Context(), &adventure,
		core.Reading{Lat: clues[0].Location.Lat + 0.0006,
			Long: clues[0].Location.Long})
	if err != nil || check.Radius != 50 || check.CanClaim {
		t.Fatalf("got %+v, %v: 67m away is outside the 50m default",
			check, err)
	}
}

func TestCheckLocationRefusesAWeakFix(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, clues := here.hunt(1)
	adventure := here.start(here.player("ada@example.com"), hunt)
	reading := at(clues[0])
	weak := 151.4
	reading.Accuracy = &weak
	_, err := here.game.CheckLocation(t.Context(), &adventure, reading)
	wantRefusal(t, err,
		"GPS signal too weak (±151m). Move outdoors for better accuracy.")
	good := 150.0
	reading.Accuracy = &good
	if _, err := here.game.CheckLocation(t.Context(), &adventure,
		reading); err != nil {
		t.Fatalf("150m is within the limit: %v", err)
	}
}

func TestCheckLocationRateLimitsWithoutMovingTheLastCheck(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, clues := here.hunt(2)
	adventure := here.start(here.player("ada@example.com"), hunt)
	if _, err := here.game.CheckLocation(t.Context(), &adventure,
		at(clues[1])); err != nil {
		t.Fatal(err)
	}
	here.pass(2 * time.Second)
	_, err := here.game.CheckLocation(t.Context(), &adventure, at(clues[0]))
	wantRefusal(t, err,
		"Too many location checks. Wait a few seconds and try again.")
	here.reload(&adventure)
	if *adventure.LastCheckLat != clues[1].Location.Lat {
		t.Fatal("a refused check moved the last check")
	}
	here.pass(time.Second)
	if _, err := here.game.CheckLocation(t.Context(), &adventure,
		at(clues[0])); err != nil {
		t.Fatalf("three seconds on: %v", err)
	}
}

func TestClaimSolvesTheClueAndMovesOn(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, clues := here.hunt(2)
	adventure := here.start(here.player("ada@example.com"), hunt)
	token := here.checkIn(&adventure, clues[0])
	if err := here.game.Claim(t.Context(), &adventure, token); err != nil {
		t.Fatal(err)
	}
	here.reload(&adventure)
	if *adventure.CurrentClueID != clues[1].ID ||
		!adventure.SolvedClueIDs.Has(clues[0].ID) ||
		adventure.ClaimToken != "" || adventure.ClaimTokenExpiresAt != nil {
		t.Fatalf("got %+v, want clue 2 current and the token cleared",
			adventure)
	}
}

func TestClaimOnTheLastClueCompletesTheAdventure(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, clues := here.hunt(1)
	adventure := here.start(here.player("ada@example.com"), hunt)
	token := here.checkIn(&adventure, clues[0])
	if err := here.game.Claim(t.Context(), &adventure, token); err != nil {
		t.Fatal(err)
	}
	here.reload(&adventure)
	solved, _ := core.AllCluesSolved(here.database, adventure)
	if adventure.Status != core.Completed || adventure.CurrentClueID != nil ||
		!solved {
		t.Fatalf("got %+v, want completed", adventure)
	}
}

func TestClaimRefusesAMissingWrongOrExpiredToken(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, clues := here.hunt(2)
	adventure := here.start(here.player("ada@example.com"), hunt)
	wantRefusal(t, here.game.Claim(t.Context(), &adventure, ""),
		"Claim token is required")
	token := here.checkIn(&adventure, clues[0])
	wantRefusal(t, here.game.Claim(t.Context(), &adventure, "forged"),
		"Invalid claim token")
	here.pass(2*time.Minute + time.Second)
	wantRefusal(t, here.game.Claim(t.Context(), &adventure, token),
		"Claim token has expired")
	here.reload(&adventure)
	if adventure.ClaimToken != "" || len(adventure.SolvedClueIDs) != 0 {
		t.Fatalf("got %+v, want the expired token cleared", adventure)
	}
}

func TestClaimRefusesWithNoClueToSolve(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, _ := here.hunt(1)
	adventure := here.start(here.player("ada@example.com"), hunt)
	here.solve(&adventure)
	wantRefusal(t, here.game.Claim(t.Context(), &adventure, "token"),
		"No clue to solve")
	wantRefusal(t, here.game.ForceClaim(t.Context(), &adventure),
		"Could not claim clue")
}

func TestForceClaimNeedsNoToken(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, clues := here.hunt(2)
	adventure := here.start(here.player("ada@example.com"), hunt)
	if err := here.game.ForceClaim(t.Context(), &adventure); err != nil {
		t.Fatal(err)
	}
	if !adventure.SolvedClueIDs.Has(clues[0].ID) ||
		*adventure.CurrentClueID != clues[1].ID {
		t.Fatalf("got %+v, want clue 1 solved", adventure)
	}
}

func TestAClaimReachesTeammatesOnTheSameHuntOnly(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, clues := here.hunt(2)
	other, _ := here.hunt(2)
	ada, bob := here.player("ada@example.com"), here.player("bob@example.com")
	stranger := here.player("eve@example.com")
	here.team("Rubyists", ada, bob)
	mine, teammate := here.start(ada, hunt), here.start(bob, hunt)
	elsewhere, outsider := here.start(bob, other), here.start(stranger, hunt)
	here.solve(&mine)
	for _, adventure := range []*core.Adventure{&teammate, &elsewhere,
		&outsider} {
		here.reload(adventure)
	}
	if !teammate.SolvedClueIDs.Has(clues[0].ID) ||
		*teammate.CurrentClueID != clues[1].ID {
		t.Fatalf("teammate %+v, want clue 1 shared", teammate)
	}
	if len(elsewhere.SolvedClueIDs) != 0 || len(outsider.SolvedClueIDs) != 0 {
		t.Fatal("the claim reached another hunt or a stranger")
	}
	here.solve(&mine)
	here.reload(&teammate)
	if teammate.Status != core.Completed {
		t.Fatalf("teammate %+v, want completed with the team", teammate)
	}
}

func TestRevealHintRevealsOneEveryThirtyMinutes(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, _ := here.hunt(1)
	adventure := here.start(here.player("ada@example.com"), hunt)
	hint, err := here.game.RevealHint(t.Context(), &adventure)
	if err != nil || hint.Text != "first hint" || hint.HintsUsed != 1 ||
		!hint.NextAt.Equal(here.now.Add(30*time.Minute)) {
		t.Fatalf("got %+v, %v", hint, err)
	}
	here.pass(29 * time.Minute)
	_, err = here.game.RevealHint(t.Context(), &adventure)
	var cooldown core.HintCooldownError
	if !errors.As(err, &cooldown) ||
		!cooldown.Until.Equal(here.now.Add(time.Minute)) {
		t.Fatalf("got %v, want a cooldown for one more minute", err)
	}
	here.pass(time.Minute)
	hint, err = here.game.RevealHint(t.Context(), &adventure)
	if err != nil || hint.Text != "second hint" || hint.HintsUsed != 2 {
		t.Fatalf("got %+v, %v", hint, err)
	}
	here.reload(&adventure)
	if len(adventure.RevealedHints) != 2 || adventure.HintsUsed != 2 {
		t.Fatalf("got %+v", adventure)
	}
}

func TestRevealHintWhenAllAreRevealedRevealsNothing(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, _ := here.hunt(1)
	adventure := here.start(here.player("ada@example.com"), hunt)
	here.database.Model(&adventure).Update("revealed_hints",
		core.TextList{"first hint", "second hint"})
	here.reload(&adventure)
	hint, err := here.game.RevealHint(t.Context(), &adventure)
	if err != nil || hint.Text != "" {
		t.Fatalf("got %+v, %v, want nothing revealed", hint, err)
	}
}

func TestRevealHintRefusesAClueWithoutHints(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, clues := here.hunt(1)
	here.database.Model(&clues[0]).Update("hints", core.TextList{})
	adventure := here.start(here.player("ada@example.com"), hunt)
	_, err := here.game.RevealHint(t.Context(), &adventure)
	wantRefusal(t, err, "No hints available for this clue")
}
