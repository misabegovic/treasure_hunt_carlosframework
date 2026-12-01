//go:build browser

// The browser drive: the whole app in a real Chromium, loud on any
// console error or failed request. With no browser it fails, unless
// RASTRILLO_BROWSER_OPTIONAL is set. README.md says how to run it.
package treasurehunt_test

import (
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"amadan.net/rastrillo/rastrillo/background"
	"amadan.net/rastrillo/rastrillo/db"
	"amadan.net/rastrillo/rastrillo/harness"
	"amadan.net/rastrillo/rastrillo/password"

	rubyconfaustria "treasurehunt/examples/rubyconf_austria"
	"treasurehunt/internal/treasurehunt"
	"treasurehunt/internal/treasurehunt/core"
)

// TestBrowserWalk walks a player's evening on the Vienna example: the
// landing page, signing in through the proof of work, the dashboard, a
// hunt's brief, starting it, the standings and the admin area.
func TestBrowserWalk(t *testing.T) {
	rig := harness.New(t, func(origin string) http.Handler {
		logger := slog.New(slog.NewTextHandler(io.Discard, nil))
		path := filepath.Join(t.TempDir(), "app.db")
		database, err := db.Open(path, logger)
		if err != nil {
			t.Fatalf("db.Open: %v", err)
		}
		t.Cleanup(func() { database.Close() })
		group := &background.Group{}
		t.Cleanup(group.Stop)
		mux, _, err := treasurehunt.New(database, origin, group,
			photoStore(t), logger)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		seedWalk(t, database)
		return mux
	})
	rig.Run(chromedp.Navigate(rig.Origin + "/"))
	rig.Screen(".hero", "landing")
	rig.Run(chromedp.Navigate(rig.Origin+"/login"),
		chromedp.SendKeys(`input[name=email]`, "root@example.com"),
		chromedp.SendKeys(`input[name=password]`, testPassword),
		// The proof of work solves while the form is filled in.
		chromedp.Sleep(1500*time.Millisecond),
		chromedp.Click(`main button[type=submit]`))
	rig.Screen(".route-card", "dashboard")
	rig.Run(chromedp.Navigate(rig.Origin + "/hunts/1"))
	rig.Screen(".brief-action", "hunt brief")
	rig.Run(chromedp.Click(`.brief-action button[type=submit]`))
	rig.Screen("form[data-locate]", "adventure")
	rig.Run(chromedp.Navigate(rig.Origin + "/leaderboard"))
	rig.Screen("#boards", "leaderboard")
	rig.Run(chromedp.Navigate(rig.Origin + "/admin/hunts/1"))
	rig.Screen(".treasure-photo, [rst-detail-list], dl", "admin hunt")
}

// seedWalk loads the Vienna example and an admin to walk it with.
func seedWalk(t *testing.T, database *db.DB) {
	if _, err := core.SeedHunts(database.G, rubyconfaustria.Hunts); err != nil {
		t.Fatal(err)
	}
	hash, err := password.Hash(testPassword)
	if err != nil {
		t.Fatal(err)
	}
	admin := core.User{Email: "root@example.com", PasswordHash: hash,
		Admin: true}
	if err := database.G.Create(&admin).Error; err != nil {
		t.Fatal(err)
	}
}
