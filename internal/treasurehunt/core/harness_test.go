package core_test

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo/budget"
	"amadan.net/rastrillo/rastrillo/db"
	"amadan.net/rastrillo/rastrillo/dbtest"
	"amadan.net/rastrillo/rastrillo/op"

	"treasurehunt/internal/treasurehunt"
	"treasurehunt/internal/treasurehunt/core"
)

var schema = dbtest.FromSet(treasurehunt.BootSchema)

func TestMain(suite *testing.M) {
	code := budget.Main(suite)
	schema.Remove()
	os.Exit(code)
}

// world is a database, the rules over it, and a clock the test moves.
type world struct {
	t        *testing.T
	database *gorm.DB
	game     *core.Game
	now      time.Time
}

func newWorld(t *testing.T) *world {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	database, err := db.Open(schema.Path(t), logger)
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	here := &world{t: t, database: database.G,
		now: time.Date(2026, 5, 29, 10, 0, 0, 0, time.UTC)}
	here.game = core.NewGame(database.G, func() time.Time { return here.now },
		func(int) int { return 0 })
	return here
}

func (here *world) pass(duration time.Duration) {
	here.now = here.now.Add(duration)
}

func (here *world) create(row any) {
	here.t.Helper()
	if err := here.database.Create(row).Error; err != nil {
		here.t.Fatalf("create %T: %v", row, err)
	}
}

func (here *world) player(email string) core.User {
	user := core.User{Email: email, PasswordHash: "x"}
	here.create(&user)
	return user
}

// hunt creates an approved hunt whose clues sit 1.1 km apart going
// north from Stephansplatz, with an unlock radius of 50 meters.
func (here *world) hunt(clues int) (core.Hunt, []core.Clue) {
	hunt := core.Hunt{Name: "Hidden City", Status: core.Approved}
	here.create(&hunt)
	var created []core.Clue
	for number := range clues {
		radius := int64(50)
		location := core.Location{Name: "Stop", City: "Vienna",
			Country: "Austria", Lat: 48.2082 + float64(number)*0.01,
			Long: 16.3738, UnlockRadius: &radius}
		here.create(&location)
		clue := core.Clue{HuntID: hunt.ID, LocationID: location.ID,
			Hints: core.TextList{"first hint", "second hint"}}
		here.create(&clue)
		clue.Location = &location
		created = append(created, clue)
	}
	return hunt, created
}

func (here *world) start(user core.User, hunt core.Hunt) core.Adventure {
	here.t.Helper()
	adventure, err := here.game.Start(here.t.Context(), user.ID, hunt.ID)
	if err != nil {
		here.t.Fatalf("start: %v", err)
	}
	return adventure
}

func (here *world) team(name string, members ...core.User) core.Team {
	team := core.Team{Name: name,
		InviteCode: strings.ToUpper(name[:3]) + "123"}
	here.create(&team)
	for _, member := range members {
		here.create(&core.TeamMembership{TeamID: team.ID,
			UserID: member.ID})
	}
	return team
}

func (here *world) reload(adventure *core.Adventure) {
	here.t.Helper()
	if err := here.database.First(adventure, adventure.ID).Error; err != nil {
		here.t.Fatal(err)
	}
}

// at is a reading standing on a clue's location.
func at(clue core.Clue) core.Reading {
	return core.Reading{Lat: clue.Location.Lat, Long: clue.Location.Long}
}

// wantRefusal checks that err is a refusal a player reads, saying text.
func wantRefusal(t *testing.T, err error, text string) {
	t.Helper()
	var conflict op.Conflict
	if !errors.As(err, &conflict) || conflict.Message != text {
		t.Fatalf("got %v, want the refusal %q", err, text)
	}
}

// solve force-claims the current clue, as an admin would.
func (here *world) solve(adventure *core.Adventure) {
	here.t.Helper()
	if err := here.game.ForceClaim(here.t.Context(), adventure); err != nil {
		here.t.Fatalf("force claim: %v", err)
	}
}
