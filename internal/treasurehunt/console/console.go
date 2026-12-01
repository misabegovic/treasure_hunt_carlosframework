// Package console is the app's maintenance commands, run by the same
// binary as the server so `carlos run` reaches them on an instance:
//
//	treasurehunt seed rubyconf-austria [-db path]
//	treasurehunt admin [-db path] <email>
package console

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo/db"
	"amadan.net/rastrillo/rastrillo/migrate"
	"amadan.net/rastrillo/rastrillo/password"

	rubyconfaustria "treasurehunt/examples/rubyconf_austria"
	"treasurehunt/internal/treasurehunt/core"
)

// Commands are the console's command names, which main.go hands here
// instead of serving.
var Commands = map[string]bool{"seed": true, "admin": true}

// Run runs one command against the database the server would open.
func Run(
	args []string, schema *migrate.Set, stdout io.Writer,
	logger *slog.Logger,
) error {
	path, rest, err := databasePath(args[1:])
	if err != nil {
		return err
	}
	database, err := open(path, schema, logger)
	if err != nil {
		return err
	}
	defer database.Close()
	switch args[0] {
	case "seed":
		return seed(database.G, rest, stdout)
	default:
		return admin(database.G, rest, stdout)
	}
}

// databasePath takes -db from anywhere in the arguments, before or
// after the command's own, as the usage lines write it.
func databasePath(args []string) (string, []string, error) {
	path, rest := "treasurehunt.db", []string{}
	for index := 0; index < len(args); index++ {
		switch name, value, hasValue := strings.Cut(args[index], "="); name {
		case "-db", "--db":
			if !hasValue {
				index++
				if index == len(args) {
					return "", nil, errors.New("-db needs a path")
				}
				value = args[index]
			}
			path = value
		default:
			rest = append(rest, args[index])
		}
	}
	return path, rest, nil
}

// open finds the database where Resolve would, inside $STATE_DIRECTORY
// for a relative path, and brings its schema up to date.
func open(
	path string, schema *migrate.Set, logger *slog.Logger,
) (*db.DB, error) {
	if state := os.Getenv("STATE_DIRECTORY"); state != "" &&
		!filepath.IsAbs(path) {
		path = filepath.Join(state, path)
	}
	database, err := db.Open(path, logger)
	if err != nil {
		return nil, err
	}
	_, err = migrate.Apply(context.Background(), database, schema)
	if err != nil {
		database.Close()
	}
	return database, err
}

func seed(database *gorm.DB, args []string, stdout io.Writer) error {
	if len(args) != 1 || args[0] != "rubyconf-austria" {
		return errors.New("usage: treasurehunt seed rubyconf-austria " +
			"[-db path]: rubyconf-austria is the one example there is")
	}
	counts, err := core.SeedHunts(database, rubyconfaustria.Hunts)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "Seeded %d hunts, %d locations and "+
		"%d clues.\n", counts.Hunts, counts.Locations, counts.Clues)
	return err
}

// admin makes an account an admin, creating it with ADMIN_PASSWORD, or a
// generated password it prints once, when there is none.
func admin(database *gorm.DB, args []string, stdout io.Writer) error {
	if len(args) != 1 || !strings.Contains(args[0], "@") {
		return errors.New("usage: treasurehunt admin [-db path] <email>")
	}
	email := strings.ToLower(strings.TrimSpace(args[0]))
	secret := os.Getenv("ADMIN_PASSWORD")
	if secret == "" {
		secret = rand.Text()[:16]
	}
	created, err := core.EnsureAdmin(database, email, func() (string, error) {
		return password.Hash(secret)
	})
	if err != nil || !created {
		return errors.Join(err, report(stdout, "%s is now an admin.\n", email))
	}
	if os.Getenv("ADMIN_PASSWORD") != "" {
		return report(stdout, "Created admin %s with ADMIN_PASSWORD.\n", email)
	}
	return report(stdout, "Created admin %s. Password: %s\n", email, secret)
}

func report(stdout io.Writer, format string, values ...any) error {
	_, err := fmt.Fprintf(stdout, format, values...)
	return err
}
