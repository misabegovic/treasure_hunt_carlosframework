package core

import (
	"context"
	cryptorand "crypto/rand"
	"encoding/hex"
	"errors"
	"math/rand/v2"
	"time"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo/op"
)

// Game holds the rules of play and the database work behind them. Its
// operations return op refusals and never touch HTTP.
type Game struct {
	database *gorm.DB
	now      func() time.Time
	pick     func(count int) int
}

// NewGame builds the rules over a database. now is the clock, and pick
// chooses which unrevealed hint comes next; nil means the real ones.
func NewGame(
	database *gorm.DB, now func() time.Time, pick func(int) int,
) *Game {
	if now == nil {
		now = time.Now
	}
	if pick == nil {
		pick = rand.IntN
	}
	return &Game{database: database, now: now, pick: pick}
}

// The rules' numbers, as the Rails app had them.
const (
	MaxAccuracyMeters   = 150
	MinCheckInterval    = 3 * time.Second
	ClaimTokenLifetime  = 2 * time.Minute
	HintCooldown        = 30 * time.Minute
	DefaultUnlockRadius = 50
)

// refuse is a refusal a player reads: the page says it as an alert.
func refuse(message string) error { return op.Conflict{Message: message} }

// Clock is the game's current time, for pages that show a countdown.
func (game *Game) Clock() time.Time { return game.now() }

// clueIDs lists a hunt's clues in the order players meet them.
func clueIDs(tx *gorm.DB, huntID int64) ([]int64, error) {
	var ids []int64
	err := tx.Model(&Clue{}).Where("hunt_id = ?", huntID).
		Order("id").Pluck("id", &ids).Error
	return ids, err
}

// nextClueID is the first clue of the hunt not yet solved, or nil.
func nextClueID(tx *gorm.DB, huntID int64, solved IDList) (*int64, error) {
	ids, err := clueIDs(tx, huntID)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		if !solved.Has(id) {
			return &id, nil
		}
	}
	return nil, nil
}

// ClueCount is how many clues a hunt has.
func ClueCount(tx *gorm.DB, huntID int64) (int64, error) {
	var count int64
	err := tx.Model(&Clue{}).Where("hunt_id = ?", huntID).Count(&count).Error
	return count, err
}

// AllCluesSolved reports whether an adventure has solved every clue of
// a hunt that has at least one.
func AllCluesSolved(tx *gorm.DB, adventure Adventure) (bool, error) {
	total, err := ClueCount(tx, adventure.HuntID)
	if err != nil {
		return false, err
	}
	return total > 0 && int64(len(adventure.SolvedClueIDs)) >= total, nil
}

// reload reads an adventure again, inside whatever transaction tx is.
func reload(tx *gorm.DB, adventure *Adventure) error {
	err := tx.First(adventure, adventure.ID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return op.NotFound{}
	}
	return err
}

// EnsureCurrentClue gives an in-progress adventure with no current clue
// the next unsolved one, as Rails' ensure_current_clue! did.
func (game *Game) EnsureCurrentClue(
	ctx context.Context, adventure *Adventure,
) error {
	if adventure.CurrentClueID != nil || adventure.Status != InProgress {
		return nil
	}
	tx := game.database.WithContext(ctx)
	next, err := nextClueID(tx, adventure.HuntID, adventure.SolvedClueIDs)
	if err != nil || next == nil {
		return err
	}
	adventure.CurrentClueID = next
	return tx.Model(adventure).Select("CurrentClueID").
		Updates(adventure).Error
}

func newClaimToken() string {
	bytes := make([]byte, 32)
	_, _ = cryptorand.Read(bytes)
	return hex.EncodeToString(bytes)
}
