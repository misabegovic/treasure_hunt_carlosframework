package core_test

import (
	"errors"
	"strings"
	"testing"

	"amadan.net/rastrillo/rastrillo/op"

	"treasurehunt/internal/treasurehunt/core"
)

func TestCreateTeamMakesTheFounderItsFirstMember(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	ada := here.player("ada@example.com")
	team, err := here.game.CreateTeam(t.Context(), ada.ID, " Ruby Hunters ")
	if err != nil {
		t.Fatal(err)
	}
	mine, _ := core.TeamOf(here.database, ada.ID)
	if team.Name != "Ruby Hunters" || len(team.InviteCode) != 6 ||
		team.InviteCode != strings.ToUpper(team.InviteCode) ||
		mine == nil || mine.ID != team.ID {
		t.Fatalf("got %+v, team of ada %+v", team, mine)
	}
}

func TestCreateTeamChecksTheName(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	here.team("Rubyists", here.player("ada@example.com"))
	bob := here.player("bob@example.com")
	for name, problem := range map[string]string{
		"":                      "Name can't be blank",
		"RUBYISTS":              "Name has already been taken",
		strings.Repeat("x", 51): "Name is too long (maximum is 50 characters)",
	} {
		_, err := here.game.CreateTeam(t.Context(), bob.ID, name)
		var invalid op.Invalid
		if !errors.As(err, &invalid) || invalid.Fields["name"] != problem {
			t.Errorf("%q: got %v, want %q", name, err, problem)
		}
	}
}

func TestAPlayerIsInOneTeamAtATime(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	ada := here.player("ada@example.com")
	here.team("Rubyists", ada)
	other := here.team("Gophers", here.player("bob@example.com"))
	_, err := here.game.CreateTeam(t.Context(), ada.ID, "Another")
	wantRefusal(t, err, "You are already in a team.")
	_, err = here.game.JoinTeam(t.Context(), ada.ID, other.InviteCode)
	wantRefusal(t, err, "You must leave your current team first.")
}

func TestJoinTeamTakesTheCodeInAnyCase(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	team := here.team("Rubyists", here.player("ada@example.com"))
	bob := here.player("bob@example.com")
	joined, err := here.game.JoinTeam(t.Context(), bob.ID,
		" "+strings.ToLower(team.InviteCode)+" ")
	if err != nil || joined.ID != team.ID {
		t.Fatalf("got %+v, %v", joined, err)
	}
	_, err = here.game.JoinTeam(t.Context(),
		here.player("eve@example.com").ID, "NOPE00")
	wantRefusal(t, err, "Invalid invite code.")
}

func TestJoiningCatchesUpWithTheTeamsSolvedClues(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, clues := here.hunt(3)
	ada, bob := here.player("ada@example.com"), here.player("bob@example.com")
	team := here.team("Rubyists", ada)
	ahead := here.start(ada, hunt)
	here.solve(&ahead)
	here.solve(&ahead)
	behind := here.start(bob, hunt)
	if _, err := here.game.JoinTeam(t.Context(), bob.ID,
		team.InviteCode); err != nil {
		t.Fatal(err)
	}
	here.reload(&behind)
	if len(behind.SolvedClueIDs) != 2 ||
		*behind.CurrentClueID != clues[2].ID {
		t.Fatalf("got %+v, want two clues solved and the third current",
			behind)
	}
}

func TestLeavingTheLastMemberClosesTheTeam(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	ada := here.player("ada@example.com")
	team := here.team("Rubyists", ada)
	if err := here.game.LeaveTeam(t.Context(), ada.ID); err != nil {
		t.Fatal(err)
	}
	var left int64
	here.database.Model(&core.Team{}).Where("id = ?", team.ID).Count(&left)
	if left != 0 {
		t.Fatal("an empty team was kept")
	}
	wantRefusal(t, here.game.LeaveTeam(t.Context(), ada.ID),
		"You are not in a team.")
}

func TestATeamThatFinishedAHuntIsLocked(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, _ := here.hunt(1)
	ada, bob := here.player("ada@example.com"), here.player("bob@example.com")
	here.team("Rubyists", ada, bob)
	adventure := here.start(ada, hunt)
	here.solve(&adventure)
	wantRefusal(t, here.game.LeaveTeam(t.Context(), bob.ID),
		"You cannot leave a team that has claimed treasure.")
}

func TestTheLeaderboardRanksEachCrewByItsBestRun(t *testing.T) {
	t.Parallel()
	here := newWorld(t)
	hunt, _ := here.hunt(3)
	ada, bob := here.player("ada@example.com"), here.player("bob@example.com")
	carol := here.player("carol@example.com")
	here.team("Rubyists", ada, bob)
	for _, player := range []core.User{ada, bob, carol} {
		adventure := here.start(player, hunt)
		here.solve(&adventure)
		if player.ID == carol.ID {
			here.solve(&adventure)
		}
	}
	boards, err := core.Leaderboard(here.database)
	if err != nil {
		t.Fatal(err)
	}
	entries := boards[0].Entries
	if len(entries) != 2 || entries[0].Name != "carol" ||
		entries[0].Solved != 2 || entries[1].Name != "Rubyists" ||
		entries[1].MemberCount != 2 || entries[1].Total != 3 {
		t.Fatalf("got %+v, want carol ahead of the Rubyists", entries)
	}
}
