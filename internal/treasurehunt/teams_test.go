package treasurehunt_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"treasurehunt/internal/treasurehunt/core"
)

func TestAPlayerCreatesAndLeavesATeam(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	app.player(t, "ada@example.com")
	session := app.signIn(t, "ada@example.com")
	wantRedirect(t, app.get(t, "/team", session), "/team/new")
	wantBody(t, app.get(t, "/team/new", session), "Team up.",
		"Create a team.", "Join with code.")
	page := app.follow(t, app.post(t, "/team",
		url.Values{"name": {"Ruby Hunters"}}, session), session)
	for _, text := range []string{"Team created!", "Ruby Hunters",
		"1 explorer aboard", "Invite code"} {
		if !strings.Contains(page, text) {
			t.Fatalf("the team page lacks %q:\n%s", text, page)
		}
	}
	wantBody(t, app.get(t, "/team/leave", session), "Leave Ruby Hunters?")
	page = app.follow(t, app.post(t, "/team/leave", nil, session), session)
	if !strings.Contains(page, "You left the team.") {
		t.Fatalf("not left:\n%s", page)
	}
}

func TestATakenTeamNameShowsTheFormAgain(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	app.create(t, &core.Team{Name: "Ruby Hunters", InviteCode: "ABC123"})
	app.player(t, "ada@example.com")
	session := app.signIn(t, "ada@example.com")
	recorder := app.post(t, "/team", url.Values{"name": {"ruby hunters"}},
		session)
	wantStatus(t, recorder, http.StatusUnprocessableEntity)
	wantBody(t, recorder, "Name has already been taken", "ruby hunters")
}

func TestAPlayerJoinsWithTheInviteCode(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	founder := app.player(t, "ada@example.com")
	team := core.Team{Name: "Ruby Hunters", InviteCode: "ABC123"}
	app.create(t, &team)
	app.create(t, &core.TeamMembership{TeamID: team.ID, UserID: founder.ID})
	app.player(t, "bob@example.com")
	session := app.signIn(t, "bob@example.com")
	wrong := app.post(t, "/team/join", url.Values{"invite_code": {"NOPE"}},
		session)
	wantRedirect(t, wrong, "/team/new")
	if page := app.follow(t, wrong, session); !strings.Contains(page,
		"Invalid invite code.") {
		t.Fatalf("no alert:\n%s", page)
	}
	page := app.follow(t, app.post(t, "/team/join",
		url.Values{"invite_code": {"abc123"}}, session), session)
	if !strings.Contains(page, "Joined Ruby Hunters!") ||
		!strings.Contains(page, "2 explorers aboard") {
		t.Fatalf("not joined:\n%s", page)
	}
}

func TestRegeneratingTheInviteCodeRetiresTheOldOne(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	player := app.player(t, "ada@example.com")
	team := core.Team{Name: "Ruby Hunters", InviteCode: "ABC123"}
	app.create(t, &team)
	app.create(t, &core.TeamMembership{TeamID: team.ID, UserID: player.ID})
	session := app.signIn(t, "ada@example.com")
	page := app.follow(t, app.post(t, "/team/regenerate_code", nil,
		session), session)
	app.reload(t, &team, team.ID)
	if team.InviteCode == "ABC123" || !strings.Contains(page,
		"New invite code generated.") ||
		!strings.Contains(page, team.InviteCode) {
		t.Fatalf("code %s:\n%s", team.InviteCode, page)
	}
}

func TestTheLeaderboardPagesEachHuntAndPinsTheViewer(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	hunt := app.playableHunt(t, "The Hidden City", 3)
	clue := app.clues(t, hunt)[0]
	for _, name := range []string{"a", "b", "c", "d", "e", "f"} {
		player := core.User{Email: name + "@example.com", PasswordHash: "x"}
		app.create(t, &player)
		app.create(t, &core.Adventure{UserID: player.ID, HuntID: hunt.ID,
			Status: core.InProgress, SolvedClueIDs: core.IDList{clue.ID}})
	}
	app.player(t, "zed@example.com")
	session := app.signIn(t, "zed@example.com")
	zed := core.User{}
	app.database.Where("email = ?", "zed@example.com").First(&zed)
	app.create(t, &core.Adventure{UserID: zed.ID, HuntID: hunt.ID,
		Status: core.InProgress})
	recorder := app.get(t, "/leaderboard", session)
	wantStatus(t, recorder, http.StatusOK)
	wantBody(t, recorder, "Leaderboard", "Route I", "The Hidden City",
		"7 explorers", "1st place", "row you pinned", "zed", "1/3")
	second := app.get(t, "/leaderboard?page_1=2", session).Body.String()
	if !strings.Contains(second, "6th place") ||
		strings.Contains(second, ">a<") {
		t.Fatalf("page two is wrong:\n%s", second)
	}
}

func TestTheLeaderboardIsPublicAndSaysWhenEmpty(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	wantBody(t, app.get(t, "/leaderboard"), "No hunts yet.")
	app.playableHunt(t, "The Hidden City", 1)
	wantBody(t, app.get(t, "/leaderboard"),
		"No one has started this route yet. Be the first.")
}

func TestStatsCountThePlatform(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	app.playableHunt(t, "The Hidden City", 2)
	app.create(t, &core.Hunt{Name: "Draft", Status: core.Draft})
	for _, path := range []string{"/stats", "/stats.json"} {
		recorder := app.get(t, path)
		wantStatus(t, recorder, http.StatusOK)
		wantBody(t, recorder, `"hunts":1`, `"clues":2`, `"locations":2`,
			`"cities":1`, `"countries":1`, `"generated_at":"`)
	}
}
