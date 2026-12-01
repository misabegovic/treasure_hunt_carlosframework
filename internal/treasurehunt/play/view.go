package play

import (
	"time"

	"gorm.io/gorm"

	"treasurehunt/internal/treasurehunt/core"
)

// playView is everything the adventure page shows.
type playView struct {
	Adventure core.Adventure
	Hunt      core.Hunt
	Progress  progress
	Viewer    core.Viewer
	Members   []core.User
	Current   *core.Clue
	Hints     []string
	Solved    []core.Clue
	AllSolved bool
	ClaimOpen bool
	HintWait  *time.Time
	Debug     *debug
}

// debug is the last location check against the current clue, which an
// admin sees to tell a bad fix from a misplaced location.
type debug struct {
	Lat, Long, ClueLat, ClueLong float64
	Accuracy                     *float64
	Distance                     float64
	Radius                       int64
}

func (deps *Deps) loadPlay(
	tx *gorm.DB, adventure core.Adventure, player core.Viewer,
) (playView, error) {
	shown := playView{Adventure: adventure, Viewer: player,
		ClaimOpen: deps.Game.ClaimOpen(adventure)}
	if err := tx.First(&shown.Hunt, adventure.HuntID).Error; err != nil {
		return shown, err
	}
	total, err := core.ClueCount(tx, adventure.HuntID)
	if err != nil {
		return shown, err
	}
	shown.Progress = newProgress(len(adventure.SolvedClueIDs), int(total))
	shown.AllSolved = total > 0 &&
		int64(len(adventure.SolvedClueIDs)) >= total
	if err := shown.loadClues(tx); err != nil {
		return shown, err
	}
	if until, waiting := deps.Game.HintAvailableAt(adventure); waiting {
		shown.HintWait = &until
	}
	if player.Team != nil {
		shown.Members, err = core.TeamMembers(tx, player.Team.ID)
	}
	return shown, err
}

// loadClues reads the current clue with its location, the hints of it
// already revealed, and the clues solved so far.
func (shown *playView) loadClues(tx *gorm.DB) error {
	adventure := shown.Adventure
	if id := adventure.CurrentClueID; id != nil &&
		adventure.Status == core.InProgress {
		var clue core.Clue
		if err := tx.Preload("Location").First(&clue, *id).Error; err != nil {
			return err
		}
		shown.Current = &clue
		for _, hint := range clue.Hints {
			if adventure.RevealedHints.Has(hint) {
				shown.Hints = append(shown.Hints, hint)
			}
		}
		shown.Debug = newDebug(adventure, clue)
	}
	if len(adventure.SolvedClueIDs) == 0 {
		return nil
	}
	return tx.Preload("Location").Where("id IN ?",
		[]int64(adventure.SolvedClueIDs)).Order("id").
		Find(&shown.Solved).Error
}

func newDebug(adventure core.Adventure, clue core.Clue) *debug {
	if adventure.LastCheckLat == nil || adventure.LastCheckLong == nil ||
		clue.Location == nil {
		return nil
	}
	location := *clue.Location
	radius := int64(core.DefaultUnlockRadius)
	if location.UnlockRadius != nil {
		radius = *location.UnlockRadius
	}
	return &debug{Lat: *adventure.LastCheckLat,
		Long: *adventure.LastCheckLong, ClueLat: location.Lat,
		ClueLong: location.Long, Accuracy: adventure.LastCheckAccuracy,
		Radius: radius, Distance: core.Distance(*adventure.LastCheckLat,
			*adventure.LastCheckLong, location.Lat, location.Long)}
}

// ClueNumber is the current clue's place on the route.
func (shown playView) ClueNumber() int { return shown.Progress.Solved + 1 }
