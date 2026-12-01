package treasurehunt

import "treasurehunt/internal/treasurehunt/core"

// Models is every model rastrillo migration generate manages; migration
// check fails the gate when it and migrations/ disagree. The structs
// live in core, which every feature package shares.
var Models = core.Models
