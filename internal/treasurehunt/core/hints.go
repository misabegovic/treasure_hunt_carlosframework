package core

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// HintCooldownError refuses a hint asked for too soon: Until is when
// the next one may be revealed.
type HintCooldownError struct{ Until time.Time }

func (HintCooldownError) Error() string {
	return "Please wait before revealing another hint"
}

// Hint is what revealing a hint did. Text is empty when every hint of
// the clue was already revealed.
type Hint struct {
	Text      string
	NextAt    time.Time
	HintsUsed int64
}

// RevealHint reveals one of the current clue's hints at random, at most
// one every thirty minutes.
func (game *Game) RevealHint(
	ctx context.Context, adventure *Adventure,
) (Hint, error) {
	tx := game.database.WithContext(ctx)
	if err := game.EnsureCurrentClue(ctx, adventure); err != nil {
		return Hint{}, err
	}
	unrevealed, err := unrevealedHints(tx, *adventure)
	if err != nil || len(unrevealed) == 0 {
		return Hint{HintsUsed: adventure.HintsUsed}, err
	}
	now := game.now()
	if until, waiting := game.HintAvailableAt(*adventure); waiting {
		return Hint{}, HintCooldownError{Until: until}
	}
	text := unrevealed[game.pick(len(unrevealed))]
	adventure.RevealedHints = append(adventure.RevealedHints, text)
	adventure.HintsUsed++
	adventure.LastHintRevealedAt = &now
	err = tx.Model(adventure).Select("RevealedHints", "HintsUsed",
		"LastHintRevealedAt").Updates(adventure).Error
	return Hint{Text: text, NextAt: now.Add(HintCooldown),
		HintsUsed: adventure.HintsUsed}, err
}

// HintAvailableAt is when the next hint may be revealed, and whether
// that is still to come.
func (game *Game) HintAvailableAt(adventure Adventure) (time.Time, bool) {
	if adventure.LastHintRevealedAt == nil {
		return time.Time{}, false
	}
	until := adventure.LastHintRevealedAt.Add(HintCooldown)
	return until, game.now().Before(until)
}

// unrevealedHints are the current clue's hints the player has not seen.
func unrevealedHints(tx *gorm.DB, adventure Adventure) ([]string, error) {
	if adventure.CurrentClueID == nil {
		return nil, refuse("No current clue available")
	}
	var clue Clue
	if err := tx.First(&clue, *adventure.CurrentClueID).Error; err != nil {
		return nil, refuse("No current clue available")
	}
	if len(clue.Hints) == 0 {
		return nil, refuse("No hints available for this clue")
	}
	var unrevealed []string
	for _, hint := range clue.Hints {
		if !adventure.RevealedHints.Has(hint) {
			unrevealed = append(unrevealed, hint)
		}
	}
	return unrevealed, nil
}
