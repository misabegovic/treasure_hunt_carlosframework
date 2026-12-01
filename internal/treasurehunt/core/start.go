package core

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo/op"
)

// PlayableHunt loads an approved hunt; any other is not found.
func PlayableHunt(tx *gorm.DB, huntID int64) (Hunt, error) {
	var hunt Hunt
	err := tx.Where("status = ?", Approved).First(&hunt, huntID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return hunt, op.NotFound{}
	}
	return hunt, err
}

// ActiveAdventure is the player's in-progress adventure on a hunt, if
// they have one.
func ActiveAdventure(
	tx *gorm.DB, userID, huntID int64,
) (*Adventure, error) {
	var adventure Adventure
	err := tx.Where("user_id = ? AND hunt_id = ? AND status = ?",
		userID, huntID, InProgress).First(&adventure).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &adventure, nil
}

// ErrAlreadyStarted is Start's answer when the player is already on the
// hunt: the adventure it returns is that one.
var ErrAlreadyStarted = errors.New("an adventure on this hunt is running")

// Start begins a player's adventure on an approved hunt at its first
// clue. A player has one adventure in progress per hunt.
func (game *Game) Start(
	ctx context.Context, userID, huntID int64,
) (Adventure, error) {
	tx := game.database.WithContext(ctx)
	if _, err := PlayableHunt(tx, huntID); err != nil {
		return Adventure{}, err
	}
	first, err := nextClueID(tx, huntID, nil)
	if err != nil {
		return Adventure{}, err
	}
	if first == nil {
		return Adventure{}, refuse(
			"This hunt has no clues yet and cannot be started.")
	}
	existing, err := ActiveAdventure(tx, userID, huntID)
	if err != nil || existing != nil {
		return derefOr(existing), errors.Join(err, ErrAlreadyStarted)
	}
	adventure := Adventure{UserID: userID, HuntID: huntID,
		Status: InProgress, CurrentClueID: first}
	return adventure, tx.Create(&adventure).Error
}

func derefOr(adventure *Adventure) Adventure {
	if adventure == nil {
		return Adventure{}
	}
	return *adventure
}

// Abandon ends an in-progress adventure for good. Its progress stays on
// record, and the player may start the hunt again.
func (game *Game) Abandon(ctx context.Context, adventure *Adventure) error {
	if adventure.Status != InProgress {
		return refuse("Only in-progress adventures can be abandoned.")
	}
	adventure.Status = Abandoned
	adventure.CurrentClueID = nil
	return game.database.WithContext(ctx).Model(adventure).
		Select("Status", "CurrentClueID").Updates(adventure).Error
}

// HuntSummary is a playable hunt with how many clues it has.
type HuntSummary struct {
	Hunt
	ClueCount int64
}

// PlayableHunts are the approved hunts with at least one clue, by name.
func PlayableHunts(tx *gorm.DB) ([]HuntSummary, error) {
	var summaries []HuntSummary
	err := tx.Model(&Hunt{}).
		Select("hunts.*, (SELECT count(*) FROM clues "+
			"WHERE clues.hunt_id = hunts.id) AS clue_count").
		Where("status = ? AND EXISTS (SELECT 1 FROM clues "+
			"WHERE clues.hunt_id = hunts.id)", Approved).
		Order("name").Scan(&summaries).Error
	return summaries, err
}
