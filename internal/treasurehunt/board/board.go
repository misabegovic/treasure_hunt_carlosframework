// Package board is the public standings: the leaderboard of every
// playable hunt, and the platform's numbers as JSON.
package board

import (
	"embed"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo/action"

	"treasurehunt/internal/treasurehunt/core"
)

//go:embed templates
var Templates embed.FS

// Prefix starts each of this package's page names.
const Prefix = "board/"

// Pages are this package's pages, each templates/<name>.html.
var Pages = []string{"board/leaderboard"}

// Topic is the live topic every change to the standings notifies.
const Topic = "leaderboard"

// perPage is how many entries each hunt's board shows at once.
const perPage = 5

const (
	statsPage     action.Path = "/stats"
	statsJSONPage action.Path = "/stats.json"
)

// Deps is what the standings need.
type Deps struct {
	Database *gorm.DB
	Now      func() time.Time
	stats    statsCache
}

// Mount adds the leaderboard and the stats, all public.
func Mount(routes *action.Routes, deps *Deps) {
	routes.Get(core.LeaderboardPage, deps.leaderboard)
	routes.Get(statsPage, deps.statsShow)
	routes.Get(statsJSONPage, deps.statsShow)
}

// page is one hunt's board as the page shows it: one page of entries,
// and the viewer's own entry when it is on another page.
type page struct {
	Board  core.Board
	Rank   int
	Shown  []core.Entry
	Pager  core.Pager
	Items  []core.PageItem
	Mine   *core.Entry
	MyRank int
}

func (deps *Deps) leaderboard(visit *action.Visit) {
	boards, err := core.Leaderboard(deps.Database.WithContext(
		visit.Context()))
	if visit.Refused(err) {
		return
	}
	viewer, signedIn := core.ViewerFrom(visit.Context())
	pages := make([]page, len(boards))
	for index, board := range boards {
		pages[index] = paged(board, visit.Request(), viewer, signedIn)
	}
	visit.Render("board/leaderboard", http.StatusOK, map[string]any{
		"Section": "leaderboard", "Boards": pages, "Topic": Topic})
}

func paged(
	board core.Board, request *http.Request, viewer core.Viewer,
	signedIn bool,
) page {
	param := fmt.Sprintf("page_%d", board.Hunt.ID)
	pager := core.NewPager(request.URL.Query().Get(param), perPage,
		len(board.Entries))
	from, to := pager.Bounds()
	shown := page{Board: board, Rank: from, Pager: pager,
		Shown: board.Entries[from:to]}
	shown.Items = pager.Items(func(number int) string {
		query := request.URL.Query()
		query.Set(param, fmt.Sprint(number))
		return fmt.Sprintf("%s?%s#hunt-%d", core.LeaderboardPage,
			query.Encode(), board.Hunt.ID)
	})
	if !signedIn {
		return shown
	}
	key := viewer.StandingKey()
	for rank, entry := range board.Entries {
		if entry.Key == key && (rank < from || rank >= to) {
			shown.Mine, shown.MyRank = &board.Entries[rank], rank
		}
	}
	return shown
}

// statsCache keeps the numbers for five minutes, as Rails cached them.
type statsCache struct {
	lock  sync.Mutex
	stats core.Stats
	until time.Time
}

func (deps *Deps) statsShow(visit *action.Visit) {
	stats, err := deps.currentStats(visit)
	response := visit.Response()
	response.Header().Set("Content-Type", "application/json")
	if err != nil {
		response.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(response).Encode(map[string]string{
			"error": "Stats temporarily unavailable"})
		return
	}
	_ = json.NewEncoder(response).Encode(stats)
}

func (deps *Deps) currentStats(visit *action.Visit) (core.Stats, error) {
	deps.stats.lock.Lock()
	defer deps.stats.lock.Unlock()
	now := deps.Now()
	if now.Before(deps.stats.until) {
		return deps.stats.stats, nil
	}
	stats, err := core.CountStats(
		deps.Database.WithContext(visit.Context()), now)
	if err == nil {
		deps.stats.stats, deps.stats.until = stats, now.Add(5*time.Minute)
	}
	return stats, err
}
