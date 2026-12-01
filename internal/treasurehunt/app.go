package treasurehunt

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"amadan.net/rastrillo/rastrillo"
	"amadan.net/rastrillo/rastrillo/action"
	"amadan.net/rastrillo/rastrillo/background"
	"amadan.net/rastrillo/rastrillo/blobs"
	"amadan.net/rastrillo/rastrillo/db"
	"amadan.net/rastrillo/rastrillo/live"
	"amadan.net/rastrillo/rastrillo/migrate"
	"amadan.net/rastrillo/rastrillo/password"
	"amadan.net/rastrillo/rastrillo/perf"
	"amadan.net/rastrillo/rastrillo/sessions"

	// Here, not in main, so the app's tests link the packs too.
	_ "treasurehunt/gen/locales"
	"treasurehunt/internal/treasurehunt/admin"
	"treasurehunt/internal/treasurehunt/board"
	"treasurehunt/internal/treasurehunt/core"
	"treasurehunt/internal/treasurehunt/play"
	"treasurehunt/internal/treasurehunt/teams"
)

type App struct {
	database   *db.DB
	logger     *slog.Logger
	origin     string
	api        http.Handler
	mcp        http.Handler
	live       *live.Hub
	sessions   *sessions.Sessions
	passwords  *password.Handlers
	game       *core.Game
	play       *play.Deps
	teams      *teams.Deps
	board      *board.Deps
	admin      *admin.Deps
	conference core.Conference
	install    installKit
}

// New migrates the database and builds the app, as one router inside the
// ServeMux that rastrillo.Options.Mux takes.
func New(
	database *db.DB, origin string, group *background.Group,
	photos blobs.Store, logger *slog.Logger,
) (*http.ServeMux, *live.Hub, error) {
	router, hub, err := Router(database, origin, group, photos, logger)
	if err != nil {
		return nil, nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("/", router)
	return mux, hub, nil
}

// Router is New's router, apart so that the perf test can walk it.
func Router(
	database *db.DB, origin string, group *background.Group,
	photos blobs.Store, logger *slog.Logger,
) (chi.Router, *live.Hub, error) {
	if pagesErr != nil {
		return nil, nil, pagesErr
	}
	// BootSchema, not Schema: migrations.go says why.
	migrated, err := migrate.Apply(context.Background(), database, BootSchema)
	if err != nil {
		return nil, nil, err
	}
	logger.Info("migrate", "applied", migrated.Applied,
		"skipped", migrated.Skipped, "adopted", migrated.Adopted)
	app, err := build(database, origin, group, logger)
	if err != nil {
		return nil, nil, err
	}
	app.admin = &admin.Deps{Database: database.G, Photos: photos,
		Notify: app.live.Notify}
	if err != nil {
		return nil, nil, err
	}
	router := chi.NewRouter()
	// First, so a page never misses a write.
	router.Use(app.live.Middleware)
	Routes(action.NewRoutes(router, app.contextFor), app)
	return router, app.live, nil
}

func build(
	database *db.DB, origin string, group *background.Group,
	logger *slog.Logger,
) (*App, error) {
	api, mcp, err := newDoors(database, logger)
	if err != nil {
		return nil, err
	}
	signins, passwords, err := newSignin(database, origin, group, logger)
	if err != nil {
		return nil, err
	}
	app := &App{database: database, logger: logger, origin: origin,
		api: api, mcp: mcp, sessions: signins, passwords: passwords,
		game:       core.NewGame(database.G, nil, nil),
		conference: core.DefaultConference()}
	if app.install, err = newInstallKit(app.conference); err != nil {
		return nil, err
	}
	app.live, err = live.New(live.Config{
		Path: string(livePage),
		// The standings are public: anyone may hear they moved.
		Topics: map[string]live.Allow{board.Topic: everyone},
	})
	app.play = &play.Deps{Database: database.G, Game: app.game,
		Notify: app.live.Notify}
	app.teams = &teams.Deps{Database: database.G, Game: app.game,
		Notify: app.live.Notify}
	app.board = &board.Deps{Database: database.G, Now: time.Now}
	return app, err
}

func everyone(*http.Request, string) bool { return true }

// Configure sets the serving options for main.go and the perf test, so
// what the perf lane measures is what production serves.
func Configure(
	options *rastrillo.Options, mux *http.ServeMux, hub *live.Hub,
	started time.Time,
) {
	options.Mux = mux
	options.Live = hub
	options.ErrorPage = ErrorPage
	var recorder perf.Recorder
	options.Wrap = perf.Middleware(&recorder,
		perf.Options{Started: started, Logger: options.Logger})
}
