// Command treasurehunt serves the app.
package main

import (
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"amadan.net/rastrillo/rastrillo"
	"amadan.net/rastrillo/rastrillo/background"
	"amadan.net/rastrillo/rastrillo/basepath"
	"amadan.net/rastrillo/rastrillo/blobs"
	"amadan.net/rastrillo/rastrillo/db"

	genlocales "treasurehunt/gen/locales"
	"treasurehunt/internal/treasurehunt"
	"treasurehunt/internal/treasurehunt/console"
)

func main() {
	// First, so perf's cold budget counts the whole start.
	started := time.Now()
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if len(os.Args) > 1 && console.Commands[os.Args[1]] {
		exitOnError(logger, os.Args[1], console.Run(os.Args[1:],
			treasurehunt.BootSchema, os.Stdout, logger))
		return
	}
	options, err := rastrillo.Resolve(rastrillo.Options{
		DBPath:        "treasurehunt.db",
		Logger:        logger,
		Locales:       genlocales.Locales,
		DefaultLocale: genlocales.DefaultLocale,
	})
	exitOnError(logger, "resolve activation", err)
	database, err := db.Open(options.DBPath, logger)
	exitOnError(logger, "open database", err)
	defer database.Close()
	origin := rastrillo.Origin("TREASUREHUNT_ORIGIN", logger)
	// RASTRILLO_SLUG serves under /<slug>; README.md's Deploy says more.
	options.BasePath, err = basepath.FromEnv(origin, os.Getenv)
	exitOnError(logger, "base path", err)
	if options.BasePath.Enabled() {
		logger.Info("base path", "path", "/"+options.BasePath.Slug)
	}
	photos, err := photoStore(options.DBPath)
	exitOnError(logger, "photo store", err)
	group := &background.Group{}
	mux, hub, err := treasurehunt.New(database, origin, group, photos, logger)
	exitOnError(logger, "build app", err)
	treasurehunt.Configure(&options, mux, hub, started)
	// Serve's shutdown stops the group's loops.
	options.Background = group
	// The app opened the database itself: Serve must not open another.
	options.DBPath = ""
	exitOnError(logger, "serve", rastrillo.Serve(options))
}

// photoStore is the platform's bucket when CARLOS delivers one, and a
// directory beside the database otherwise: an instance's disk does not
// outlive it, so production photos belong in the bucket.
func photoStore(databasePath string) (blobs.Store, error) {
	bucket, err := blobs.S3FromEnv()
	if err != nil || bucket != nil {
		return bucket, err
	}
	return blobs.Dir(filepath.Join(filepath.Dir(databasePath), "blobs"))
}

func exitOnError(logger *slog.Logger, step string, err error) {
	if err != nil {
		logger.Error(step, "err", err)
		os.Exit(1)
	}
}
