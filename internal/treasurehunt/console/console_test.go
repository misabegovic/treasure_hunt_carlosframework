package console

import (
	"os"
	"slices"
	"testing"

	"amadan.net/rastrillo/rastrillo/budget"
)

func TestMain(suite *testing.M) { os.Exit(budget.Main(suite)) }

func TestTheDatabasePathMayComeBeforeOrAfterTheCommand(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{
		{"rubyconf-austria", "-db", "/data/app.db"},
		{"-db", "/data/app.db", "rubyconf-austria"},
		{"--db=/data/app.db", "rubyconf-austria"},
	} {
		path, rest, err := databasePath(args)
		if err != nil || path != "/data/app.db" ||
			!slices.Equal(rest, []string{"rubyconf-austria"}) {
			t.Errorf("%q: got %q, %q, %v", args, path, rest, err)
		}
	}
	if path, _, _ := databasePath(nil); path != "treasurehunt.db" {
		t.Errorf("default path %q", path)
	}
	if _, _, err := databasePath([]string{"-db"}); err == nil {
		t.Error("-db with no path was taken")
	}
}
