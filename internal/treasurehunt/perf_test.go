//go:build perf

package treasurehunt_test

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo"
	"amadan.net/rastrillo/rastrillo/background"
	"amadan.net/rastrillo/rastrillo/blobs"
	"amadan.net/rastrillo/rastrillo/db"
	"amadan.net/rastrillo/rastrillo/password"
	"amadan.net/rastrillo/rastrillo/perf/perftest"
	"amadan.net/rastrillo/rastrillo/pow/powtest"

	rubyconfaustria "treasurehunt/examples/rubyconf_austria"
	genlocales "treasurehunt/gen/locales"
	"treasurehunt/internal/treasurehunt"
	"treasurehunt/internal/treasurehunt/core"
)

const perfAdmin = "perf-admin@example.com"

// Every GET screen is held to 150ms to first byte and to its first-load
// weight: a new route fails until measured or in .rastrillo/budgets.txt.
// Never t.Parallel() in this file: a perf test measures its neighbours.
// The walk signs in as an admin, so it reaches every screen.
func TestPerfScreens(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	database, err := db.Open(schema.Path(t), logger)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	group := &background.Group{}
	photos := photoStore(t)
	router, hub, err := treasurehunt.Router(
		database, testOrigin, group, photos, logger)
	if err != nil {
		t.Fatal(err)
	}
	seedPerf(t, database.G)
	seedPhoto(t, database.G, photos)
	mux := http.NewServeMux()
	mux.Handle("/", router)
	options := servingOptions(logger)
	treasurehunt.Configure(&options, mux, hub, time.Now())
	options.Background = group
	handler, closeAll, err := rastrillo.Handler(options)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := closeAll(); err != nil {
			t.Error(err)
		}
	}()
	perftest.Screens(t, perftest.ScreenConfig{Routes: router,
		Handler: handler, Signin: perfSignin(t),
		Paths: perfPaths, Expect: perfExpect})
}

// perfPaths gives each route with a parameter the row seedPerf made.
var perfPaths = map[string]string{
	"/hunts/{id}":                      "/hunts/1",
	"/adventures/{id}":                 "/adventures/1",
	"/adventures/{id}/abandon":         "/adventures/1/abandon",
	"/adventures/{id}/force_claim":     "/adventures/1/force_claim",
	"/hunts/{id}/treasure_image":       "/hunts/1/treasure_image",
	"/admin/hunts/{id}":                "/admin/hunts/1",
	"/admin/hunts/{id}/edit":           "/admin/hunts/1/edit",
	"/admin/hunts/{id}/delete":         "/admin/hunts/1/delete",
	"/admin/hunts/{id}/treasure_image": "/admin/hunts/1/treasure_image",
	"/admin/locations/{id}":            "/admin/locations/1",
	"/admin/locations/{id}/edit":       "/admin/locations/1/edit",
	"/admin/locations/{id}/delete":     "/admin/locations/1/delete",
	"/admin/clues/{id}":                "/admin/clues/1",
	"/admin/clues/{id}/edit":           "/admin/clues/1/edit",
	"/admin/clues/{id}/delete":         "/admin/clues/1/delete",
	"/admin/attendees/{id}/delete":     "/admin/attendees/2/delete",
	"/admin/teams/{id}":                "/admin/teams/1",
}

// perfExpect is what a signed-in admin gets where it is not a page.
var perfExpect = map[string]int{
	"/":      http.StatusSeeOther,
	"/login": http.StatusSeeOther,
	"/home":  http.StatusSeeOther,
	// The admin is in a team, so the forms to make or join one redirect.
	"/team/new":  http.StatusSeeOther,
	"/team/join": http.StatusSeeOther,
}

// seedPerf writes the rows the walked screens show: an admin, and as
// much play as a busy evening of the hunt.
func seedPerf(t *testing.T, database *gorm.DB) {
	hash, err := password.Hash(testPassword)
	if err != nil {
		t.Fatal(err)
	}
	admin := core.User{Email: perfAdmin, PasswordHash: hash, Admin: true}
	if err := database.Create(&admin).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := core.SeedHunts(database, rubyconfaustria.Hunts); err != nil {
		t.Fatal(err)
	}
	game := core.NewGame(database, nil, nil)
	team, err := game.CreateTeam(t.Context(), admin.ID, "Perf crew")
	if err != nil {
		t.Fatal(err)
	}
	seedPlay(t, game, admin, 5)
	for number := range 40 {
		player := core.User{PasswordHash: hash,
			Email: fmt.Sprintf("player%d@example.com", number)}
		if err := database.Create(&player).Error; err != nil {
			t.Fatal(err)
		}
		seedPlay(t, game, player, number%10)
		if number < 7 {
			_, err := game.JoinTeam(t.Context(), player.ID, team.InviteCode)
			if err != nil {
				t.Fatal(err)
			}
		}
	}
}

// seedPhoto gives the first hunt a treasure photo to serve.
func seedPhoto(t *testing.T, database *gorm.DB, photos blobs.Store) {
	ref, err := photos.Put(t.Context(), strings.NewReader("png bytes"),
		"image/png")
	if err != nil {
		t.Fatal(err)
	}
	err = database.Model(&core.Hunt{ID: 1}).Updates(map[string]any{
		"treasure_image_key": ref.Hash, "treasure_image_type": "image/png"}).
		Error
	if err != nil {
		t.Fatal(err)
	}
}

// seedPlay starts a player on both hunts and solves some clues of each.
func seedPlay(t *testing.T, game *core.Game, player core.User, solved int) {
	for _, huntID := range []int64{1, 2} {
		adventure, err := game.Start(t.Context(), player.ID, huntID)
		if err != nil {
			t.Fatal(err)
		}
		for range solved {
			if err := game.ForceClaim(t.Context(), &adventure); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// perfSignin signs the walk's client in through the real form. Origin is
// the app's, not the test server's: csrf.Protect compares with it.
func perfSignin(t *testing.T) func(*http.Client, string) {
	return func(client *http.Client, base string) {
		page, err := client.Get(base + "/login")
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(page.Body)
		page.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(600 * time.Millisecond)
		form := powtest.Fill(t, body, url.Values{
			"email": {perfAdmin}, "password": {testPassword}})
		request, err := http.NewRequest(http.MethodPost, base+"/login",
			strings.NewReader(form.Encode()))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Content-Type",
			"application/x-www-form-urlencoded")
		request.Header.Set("Origin", testOrigin)
		answer, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		answer.Body.Close()
	}
}

func TestPerfBoot(t *testing.T) {
	perftest.Boot(t, perftest.BootConfig{
		Prepare: schema.Path,
		Build:   boot,
		Path:    "/",
	})
}

func boot(path string) (http.Handler, func(), error) {
	started := time.Now()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	database, err := db.Open(path, logger)
	if err != nil {
		return nil, nil, err
	}
	group := &background.Group{}
	photos, err := blobs.Dir(filepath.Join(filepath.Dir(path), "blobs"))
	if err != nil {
		database.Close()
		return nil, nil, err
	}
	mux, hub, err := treasurehunt.New(database, testOrigin, group, photos,
		logger)
	if err != nil {
		database.Close()
		return nil, nil, err
	}
	options := servingOptions(logger)
	treasurehunt.Configure(&options, mux, hub, started)
	options.Background = group
	handler, closeAll, err := rastrillo.Handler(options)
	if err != nil {
		database.Close()
		return nil, nil, err
	}
	// The child exits after this, so no one can report a close failure.
	return handler, func() { _ = closeAll(); database.Close() }, nil
}

// servingOptions are main.go's, so the lane measures what is served.
func servingOptions(logger *slog.Logger) rastrillo.Options {
	return rastrillo.Options{Logger: logger, Locales: genlocales.Locales,
		DefaultLocale: genlocales.DefaultLocale}
}
