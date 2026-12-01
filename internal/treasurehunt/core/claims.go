package core

import (
	"context"

	"gorm.io/gorm"
)

// Claim solves the current clue with the token a location check issued.
// An expired token is cleared, so the player checks in again.
func (game *Game) Claim(
	ctx context.Context, adventure *Adventure, token string,
) error {
	if adventure.CurrentClueID == nil {
		return refuse("No clue to solve")
	}
	if token == "" {
		return refuse("Claim token is required")
	}
	if expires := adventure.ClaimTokenExpiresAt; expires != nil &&
		expires.Before(game.now()) {
		if err := game.clearToken(ctx, adventure); err != nil {
			return err
		}
		return refuse("Claim token has expired")
	}
	return game.database.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {
			// Again inside the transaction: two claims must not both pass.
			if err := reload(tx, adventure); err != nil {
				return err
			}
			if adventure.ClaimToken != token {
				return refuse("Invalid claim token")
			}
			return solveCurrent(tx, adventure)
		})
}

// ForceClaim solves the current clue without a location check, for an
// admin standing in for a player whose phone cannot get a fix.
func (game *Game) ForceClaim(ctx context.Context, adventure *Adventure) error {
	return game.database.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {
			if err := reload(tx, adventure); err != nil {
				return err
			}
			if adventure.CurrentClueID == nil {
				return refuse("Could not claim clue")
			}
			return solveCurrent(tx, adventure)
		})
}

func (game *Game) clearToken(ctx context.Context, adventure *Adventure) error {
	adventure.ClaimToken, adventure.ClaimTokenExpiresAt = "", nil
	return game.database.WithContext(ctx).Model(adventure).
		Select("ClaimToken", "ClaimTokenExpiresAt").Updates(adventure).Error
}

// solveCurrent marks the current clue solved, moves on to the next one
// or completes the adventure, and shares the solve with the team.
func solveCurrent(tx *gorm.DB, adventure *Adventure) error {
	solved := *adventure.CurrentClueID
	if !adventure.SolvedClueIDs.Has(solved) {
		adventure.SolvedClueIDs = append(adventure.SolvedClueIDs, solved)
	}
	if err := advance(tx, adventure); err != nil {
		return err
	}
	adventure.ClaimToken, adventure.ClaimTokenExpiresAt = "", nil
	err := tx.Model(adventure).Select("SolvedClueIDs", "CurrentClueID",
		"Status", "ClaimToken", "ClaimTokenExpiresAt").Updates(adventure).Error
	if err != nil {
		return err
	}
	return shareSolve(tx, *adventure, solved)
}

// advance points the adventure at its next unsolved clue, or completes
// it when there is none.
func advance(tx *gorm.DB, adventure *Adventure) error {
	next, err := nextClueID(tx, adventure.HuntID, adventure.SolvedClueIDs)
	if err != nil {
		return err
	}
	adventure.CurrentClueID = next
	if next == nil {
		adventure.Status = Completed
	}
	return nil
}

// shareSolve gives each teammate's in-progress adventure on the same
// hunt the clue just solved.
func shareSolve(tx *gorm.DB, adventure Adventure, clueID int64) error {
	teammates, err := teammateAdventures(tx, adventure)
	if err != nil {
		return err
	}
	for _, teammate := range teammates {
		if teammate.SolvedClueIDs.Has(clueID) {
			continue
		}
		teammate.SolvedClueIDs = append(teammate.SolvedClueIDs, clueID)
		if err := advance(tx, &teammate); err != nil {
			return err
		}
		err := tx.Model(&teammate).Select("SolvedClueIDs",
			"CurrentClueID", "Status").Updates(&teammate).Error
		if err != nil {
			return err
		}
	}
	return nil
}

// teammateAdventures are the in-progress adventures on the same hunt of
// everyone else in the player's team.
func teammateAdventures(
	tx *gorm.DB, adventure Adventure,
) ([]Adventure, error) {
	var adventures []Adventure
	teamOf := tx.Model(&TeamMembership{}).Select("team_id").
		Where("user_id = ?", adventure.UserID)
	members := tx.Model(&TeamMembership{}).Select("user_id").
		Where("team_id IN (?)", teamOf)
	err := tx.Where("user_id IN (?) AND user_id <> ? AND hunt_id = ? "+
		"AND status = ?", members, adventure.UserID, adventure.HuntID,
		InProgress).Order("id").Find(&adventures).Error
	return adventures, err
}
