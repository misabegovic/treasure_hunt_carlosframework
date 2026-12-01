package treasurehunt_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"treasurehunt/internal/treasurehunt/core"
)

// startAdventure signs ada in and starts the hunt, through the pages.
func (app *testApp) startAdventure(
	t *testing.T, hunt core.Hunt,
) (*http.Cookie, core.Adventure) {
	t.Helper()
	app.player(t, "ada@example.com")
	session := app.signIn(t, "ada@example.com")
	app.post(t, fmt.Sprintf("/hunts/%d/adventures", hunt.ID), nil, session)
	var adventure core.Adventure
	if err := app.database.Last(&adventure).Error; err != nil {
		t.Fatal(err)
	}
	return session, adventure
}

func adventurePath(adventure core.Adventure, action string) string {
	return strings.TrimSuffix(fmt.Sprintf("/adventures/%d/%s",
		adventure.ID, action), "/")
}

// follow requests where a redirect went, with its flash.
func (app *testApp) follow(
	t *testing.T, recorder interface{ Result() *http.Response },
	session *http.Cookie,
) string {
	t.Helper()
	result := recorder.Result()
	cookies := []*http.Cookie{session}
	for _, cookie := range result.Cookies() {
		if strings.HasPrefix(cookie.Name, "rastrillo_flash") {
			cookies = append(cookies, cookie)
		}
	}
	return app.get(t, result.Header.Get("Location"), cookies...).
		Body.String()
}

func TestTheDashboardShowsEachRouteAndTheGreeting(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	app.playableHunt(t, "Vienna Reinvented", 3)
	app.create(t, &core.User{Email: "ada.lovelace@example.com",
		FirstName: "ada", PasswordHash: "x"})
	app.player(t, "grace.hopper@example.com")
	session := app.signIn(t, "grace.hopper@example.com")
	recorder := app.get(t, "/dashboard", session)
	wantStatus(t, recorder, http.StatusOK)
	wantBody(t, recorder, "Greetings, Grace.", "Route I · Awaiting",
		"Vienna Reinvented", "3 clues", "Set out", "Join crew")
}

func TestAVisitorReadsTheBriefAndIsAskedToLogIn(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	hunt := app.playableHunt(t, "The Hidden City", 10)
	recorder := app.get(t, fmt.Sprintf("/hunts/%d", hunt.ID))
	wantStatus(t, recorder, http.StatusOK)
	wantBody(t, recorder, "Mission brief", "The Hidden City",
		"Log in to begin", "10 clues")
	draft := core.Hunt{Name: "Draft", Status: core.Draft}
	app.create(t, &draft)
	wantStatus(t, app.get(t, fmt.Sprintf("/hunts/%d", draft.ID)),
		http.StatusNotFound)
}

func TestStartingAnAdventureOpensItsFirstClue(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	hunt := app.playableHunt(t, "The Hidden City", 2)
	app.player(t, "ada@example.com")
	session := app.signIn(t, "ada@example.com")
	start := fmt.Sprintf("/hunts/%d/adventures", hunt.ID)
	recorder := app.post(t, start, nil, session)
	page := app.follow(t, recorder, session)
	for _, text := range []string{"Adventure started! Good luck!",
		"Clue 1 · Up next", "Riddle 1", "Where is stop 1?",
		"Check if I'm close", "Reveal hint"} {
		if !strings.Contains(page, text) {
			t.Fatalf("the adventure lacks %q:\n%s", text, page)
		}
	}
	again := app.follow(t, app.post(t, start, nil, session), session)
	if !strings.Contains(again,
		"You already have an active adventure for this hunt!") {
		t.Fatalf("a second start did not resume:\n%s", again)
	}
}

func TestAHuntWithoutCluesCannotBeStarted(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	hunt := core.Hunt{Name: "Empty", Status: core.Approved}
	app.create(t, &hunt)
	app.player(t, "ada@example.com")
	session := app.signIn(t, "ada@example.com")
	recorder := app.post(t, fmt.Sprintf("/hunts/%d/adventures", hunt.ID),
		nil, session)
	wantRedirect(t, recorder, fmt.Sprintf("/hunts/%d", hunt.ID))
	if page := app.follow(t, recorder, session); !strings.Contains(page,
		"This hunt has no clues yet and cannot be started.") {
		t.Fatalf("no alert:\n%s", page)
	}
}

func TestCheckingInThenClaimingSolvesTheClue(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	hunt := app.playableHunt(t, "The Hidden City", 2)
	session, adventure := app.startAdventure(t, hunt)
	stop := app.clues(t, hunt)[0].Location
	page := app.follow(t, app.post(t, adventurePath(adventure,
		"check_location"), url.Values{
		"latitude":  {fmt.Sprint(stop.Lat)},
		"longitude": {fmt.Sprint(stop.Long)}, "accuracy": {"12"}}, session),
		session)
	for _, text := range []string{"You&#39;re very close! Time to claim!",
		"status-hot", "Claim the clue"} {
		if !strings.Contains(page, text) {
			t.Fatalf("the check's page lacks %q:\n%s", text, page)
		}
	}
	app.reload(t, &adventure, adventure.ID)
	page = app.follow(t, app.post(t, adventurePath(adventure, "claim_clue"),
		url.Values{"claim_token": {adventure.ClaimToken}}, session), session)
	if !strings.Contains(page, "Clue solved! On to the next one.") ||
		!strings.Contains(page, "Clue 2 · Up next") {
		t.Fatalf("the claim did not move on:\n%s", page)
	}
}

func TestACheckWithoutAPositionIsRefused(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	hunt := app.playableHunt(t, "The Hidden City", 2)
	session, adventure := app.startAdventure(t, hunt)
	page := app.follow(t, app.post(t, adventurePath(adventure,
		"check_location"), url.Values{"latitude": {""}}, session), session)
	if !strings.Contains(page, "Latitude and longitude are required") {
		t.Fatalf("no alert:\n%s", page)
	}
}

func TestAForgedClaimIsRefused(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	hunt := app.playableHunt(t, "The Hidden City", 2)
	session, adventure := app.startAdventure(t, hunt)
	page := app.follow(t, app.post(t, adventurePath(adventure, "claim_clue"),
		url.Values{"claim_token": {"forged"}}, session), session)
	if !strings.Contains(page, "Invalid claim token") {
		t.Fatalf("no alert:\n%s", page)
	}
}

func TestRevealingAHintShowsItAndStartsTheCooldown(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	hunt := app.playableHunt(t, "The Hidden City", 1)
	session, adventure := app.startAdventure(t, hunt)
	hints := adventurePath(adventure, "increment_hint_usage")
	page := app.follow(t, app.post(t, hints, nil, session), session)
	if !strings.Contains(page, "Hint revealed.") ||
		!strings.Contains(page, "1 hint used") ||
		!strings.Contains(page, "data-countdown=") {
		t.Fatalf("no hint:\n%s", page)
	}
	page = app.follow(t, app.post(t, hints, nil, session), session)
	if !strings.Contains(page, "Please wait before revealing another hint") {
		t.Fatalf("no cooldown:\n%s", page)
	}
}

func TestAbandoningAnAdventureAsksFirst(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	hunt := app.playableHunt(t, "The Hidden City", 2)
	session, adventure := app.startAdventure(t, hunt)
	abandon := adventurePath(adventure, "abandon")
	wantBody(t, app.get(t, abandon, session), "Abandon adventure?",
		"Your progress will be saved")
	recorder := app.post(t, abandon, nil, session)
	wantRedirect(t, recorder, fmt.Sprintf("/hunts/%d", hunt.ID))
	if page := app.follow(t, recorder, session); !strings.Contains(page,
		"Adventure abandoned.") || !strings.Contains(page,
		"Start adventure") {
		t.Fatalf("not abandoned:\n%s", page)
	}
}

func TestAnotherPlayersAdventureIsNotFound(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	hunt := app.playableHunt(t, "The Hidden City", 2)
	_, adventure := app.startAdventure(t, hunt)
	app.player(t, "eve@example.com")
	eve := app.signIn(t, "eve@example.com")
	wantStatus(t, app.get(t, adventurePath(adventure, ""), eve),
		http.StatusNotFound)
	wantStatus(t, app.post(t, adventurePath(adventure, "abandon"), nil, eve),
		http.StatusNotFound)
}

func TestOnlyAnAdminForceClaims(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	hunt := app.playableHunt(t, "The Hidden City", 2)
	session, adventure := app.startAdventure(t, hunt)
	force := adventurePath(adventure, "force_claim")
	wantStatus(t, app.post(t, force, nil, session), http.StatusForbidden)
	app.admin(t, "root@example.com")
	admin := app.signIn(t, "root@example.com")
	wantBody(t, app.get(t, adventurePath(adventure, ""), admin),
		"Admin override", "Force Claim")
	wantBody(t, app.get(t, force, admin), "This bypasses location")
	page := app.follow(t, app.post(t, force, nil, admin), admin)
	if !strings.Contains(page, "Clue solved!") {
		t.Fatalf("not force claimed:\n%s", page)
	}
}
