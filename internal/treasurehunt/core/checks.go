package core

import (
	"context"
	"fmt"
	"math"

	"gorm.io/gorm"
)

// Reading is one position the player's device reported.
type Reading struct {
	Lat, Long float64
	Accuracy  *float64
}

// Check is what a location check found.
type Check struct {
	CanClaim    bool
	Distance    float64
	Radius      int64
	Temperature Temperature
	Target      Location
}

// CheckLocation measures a reading against the current clue. Inside the
// unlock radius it issues a claim token that lives two minutes, so the
// claim that follows needs no second fix.
func (game *Game) CheckLocation(
	ctx context.Context, adventure *Adventure, reading Reading,
) (Check, error) {
	if err := game.screen(ctx, adventure, reading); err != nil {
		return Check{}, err
	}
	tx := game.database.WithContext(ctx)
	target, radius, err := currentTarget(tx, adventure)
	if err != nil {
		return Check{}, err
	}
	distance := Distance(reading.Lat, reading.Long, target.Lat, target.Long)
	check := Check{Distance: math.Round(distance*100) / 100,
		Radius: radius, Temperature: TemperatureAt(distance),
		Target: target, CanClaim: distance <= float64(radius)}
	if !check.CanClaim {
		return check, nil
	}
	expires := game.now().Add(ClaimTokenLifetime)
	adventure.ClaimToken, adventure.ClaimTokenExpiresAt =
		newClaimToken(), &expires
	return check, tx.Model(adventure).
		Select("ClaimToken", "ClaimTokenExpiresAt").Updates(adventure).Error
}

// screen is the anti-cheat pass: it refuses a vague fix or checks too
// close together, and records every check it lets through.
func (game *Game) screen(
	ctx context.Context, adventure *Adventure, reading Reading,
) error {
	if reading.Accuracy != nil && *reading.Accuracy > MaxAccuracyMeters {
		return refuse(fmt.Sprintf("GPS signal too weak (±%.0fm). "+
			"Move outdoors for better accuracy.", *reading.Accuracy))
	}
	now := game.now()
	if last := adventure.LastCheckAt; last != nil &&
		now.Sub(*last) < MinCheckInterval {
		return refuse(
			"Too many location checks. Wait a few seconds and try again.")
	}
	adventure.LastCheckAt = &now
	adventure.LastCheckLat, adventure.LastCheckLong =
		&reading.Lat, &reading.Long
	adventure.LastCheckAccuracy = reading.Accuracy
	return game.database.WithContext(ctx).Model(adventure).
		Select("LastCheckAt", "LastCheckLat", "LastCheckLong",
			"LastCheckAccuracy").Updates(adventure).Error
}

// currentTarget is the location of the adventure's current clue and the
// radius that unlocks it.
func currentTarget(
	tx *gorm.DB, adventure *Adventure,
) (Location, int64, error) {
	if adventure.CurrentClueID == nil {
		return Location{}, 0, refuse("No clue to solve")
	}
	var clue Clue
	err := tx.Preload("Location").First(&clue, *adventure.CurrentClueID).Error
	if err != nil || clue.Location == nil {
		return Location{}, 0, refuse("No clue to solve")
	}
	radius := int64(DefaultUnlockRadius)
	if clue.Location.UnlockRadius != nil {
		radius = *clue.Location.UnlockRadius
	}
	return *clue.Location, radius, nil
}

// ClaimOpen reports whether the adventure holds a claim token that has
// not expired: the player checked in close enough, a moment ago.
func (game *Game) ClaimOpen(adventure Adventure) bool {
	return adventure.ClaimToken != "" &&
		adventure.ClaimTokenExpiresAt != nil &&
		!adventure.ClaimTokenExpiresAt.Before(game.now())
}
