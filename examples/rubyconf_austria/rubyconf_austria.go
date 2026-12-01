// Package rubyconfaustria is the example the app ships with: the two
// hunts that ran in Vienna at RubyConf Austria, May 29–31 2026.
//
// hunts.json was exported from the Rails app's
// examples/rubyconf-austria/seeds.rb by the Laravel for Rust port, and
// is shared with it unchanged: 2 hunts, 34 locations, 39 clues, in the
// order the Rails seeds created them, which is the order clues are
// played in.
package rubyconfaustria

import _ "embed"

// Hunts is the example as JSON, for core.SeedHunts.
//
//go:embed hunts.json
var Hunts []byte
