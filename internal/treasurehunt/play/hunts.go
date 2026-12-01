package play

import (
	"fmt"
	"net/http"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo/action"

	"treasurehunt/internal/treasurehunt/core"
)

const pastPerPage = 5

// brief is a hunt's page: the route, and the player's own runs of it.
type brief struct {
	Hunt     core.Hunt
	Total    int64
	Active   *core.Adventure
	Progress progress
	Past     []core.Adventure
	Pager    core.Pager
	Pages    []core.PageItem
}

func (deps *Deps) huntShow(visit *action.Visit) {
	id, err := visit.PathID("id")
	if visit.Refused(err) {
		return
	}
	shown, err := loadBrief(deps.tx(visit), id, visit)
	if visit.Refused(err) {
		return
	}
	visit.Render("play/hunt", http.StatusOK, map[string]any{
		"Brief": shown, "Back": backFrom(visit)})
}

func loadBrief(tx *gorm.DB, id int64, visit *action.Visit) (brief, error) {
	hunt, err := core.PlayableHunt(tx, id)
	if err != nil {
		return brief{}, err
	}
	total, err := core.ClueCount(tx, id)
	shown := brief{Hunt: hunt, Total: total,
		Progress: newProgress(0, int(total))}
	player, signedIn := core.ViewerFrom(visit.Context())
	if err != nil || !signedIn {
		return shown, err
	}
	shown.Active, err = core.ActiveAdventure(tx, player.User.ID, id)
	if err != nil {
		return shown, err
	}
	if shown.Active != nil {
		shown.Progress = newProgress(len(shown.Active.SolvedClueIDs),
			int(total))
	}
	return shown, loadPast(tx, &shown, player.User.ID,
		visit.Request().URL.Query().Get("past_page"))
}

// loadPast pages through the player's finished runs of the hunt.
func loadPast(tx *gorm.DB, shown *brief, userID int64, page string) error {
	finished := tx.Model(&core.Adventure{}).Where(
		"user_id = ? AND hunt_id = ? AND status = ?",
		userID, shown.Hunt.ID, core.Completed)
	var count int64
	if err := finished.Count(&count).Error; err != nil {
		return err
	}
	shown.Pager = core.NewPager(page, pastPerPage, int(count))
	shown.Pages = shown.Pager.Items(func(page int) string {
		return fmt.Sprintf("%s?past_page=%d",
			core.HuntPage.For(shown.Hunt.ID), page)
	})
	return finished.Order("created_at DESC").
		Offset(shown.Pager.Offset()).Limit(pastPerPage).
		Find(&shown.Past).Error
}

// backFrom is where a hunt's Back link goes: the dashboard for a
// player, the landing page for a visitor.
func backFrom(visit *action.Visit) string {
	if _, signedIn := core.ViewerFrom(visit.Context()); signedIn {
		return string(core.DashboardPage)
	}
	return string(core.HomePage)
}
