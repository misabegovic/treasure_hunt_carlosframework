package treasurehunt

import (
	"io/fs"

	"treasurehunt/internal/treasurehunt/admin"
	"treasurehunt/internal/treasurehunt/board"
	"treasurehunt/internal/treasurehunt/play"
	"treasurehunt/internal/treasurehunt/teams"
)

// feature is one feature package's templates: its page names, each
// prefix plus the file's name under templates/.
type feature struct {
	templates fs.FS
	prefix    string
	pages     []string
}

// features lists every feature package's pages, so newPages parses them
// with the layout once at boot.
var features = []feature{
	{play.Templates, play.Prefix, play.Pages},
	{teams.Templates, teams.Prefix, teams.Pages},
	{board.Templates, board.Prefix, board.Pages},
	{admin.Templates, admin.Prefix, admin.Pages},
}
