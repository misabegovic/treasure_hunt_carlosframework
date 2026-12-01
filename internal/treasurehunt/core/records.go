package core

import "strings"

// DisplayName is the full name, or the email's local part without one.
func (user User) DisplayName() string {
	if user.FirstName != "" {
		return strings.TrimSpace(user.FirstName + " " + user.LastName)
	}
	local, _, _ := strings.Cut(user.Email, "@")
	return local
}

// Flagged reports whether an admin should look at this player.
func (user User) Flagged() bool { return user.FlaggedAt != nil }

// HasTreasure reports whether the hunt ends at a hidden treasure.
func (hunt Hunt) HasTreasure() bool { return hunt.TreasureLocation != "" }

// TreasureClaimed reports whether someone has taken the treasure.
func (hunt Hunt) TreasureClaimed() bool {
	return hunt.TreasureClaimedAt != nil
}

// Text is what a player reads: the riddle, or the description without one.
func (clue Clue) Text() string {
	if clue.Riddle != "" {
		return clue.Riddle
	}
	return clue.Description
}

// Numeral is a route's number as the Rails app wrote it: I, II, III.
func Numeral(index int) string {
	numerals := []string{"I", "II", "III", "IV", "V", "VI", "VII",
		"VIII", "IX", "X"}
	if index < len(numerals) {
		return numerals[index]
	}
	return strings.Repeat("I", index+1)
}
