package core

import "amadan.net/rastrillo/rastrillo/action"

// The pages more than one feature links to or redirects to. Each
// feature names its own other paths beside its actions.
const (
	HomePage        action.Path = "/"
	LoginPage       action.Path = "/login"
	DashboardPage   action.Path = "/dashboard"
	LeaderboardPage action.Path = "/leaderboard"
	HuntPage        action.Path = "/hunts/{id}"
	AdventurePage   action.Path = "/adventures/{id}"
	TeamPage        action.Path = "/team"
	NewTeamPage     action.Path = "/team/new"
	AdminPage       action.Path = "/admin"
)
