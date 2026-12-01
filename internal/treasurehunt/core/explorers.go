package core

import (
	"cmp"
	"slices"
	"strconv"

	"gorm.io/gorm"
)

// Standing is one team, or one player on their own, across every
// playable hunt: the dashboard's "fellow explorers".
type Standing struct {
	Name      string
	Team      bool
	Solved    int
	Completed int
}

// playerRow is one adventure with the names the standings need.
type playerRow struct {
	Adventure
	FirstName, LastName, Email string
	TeamID                     *int64
	TeamName                   *string
}

// Explorers ranks teams and solo players by the hunts they finished and
// then the clues they solved, over every running and finished adventure
// on a playable hunt, and keeps the first few.
func Explorers(tx *gorm.DB, keep int) ([]Standing, error) {
	rows, err := playingRows(tx, nil)
	if err != nil {
		return nil, err
	}
	byKey := map[string]*Standing{}
	var order []string
	for _, row := range rows {
		key, name, team := row.standingKey()
		standing, seen := byKey[key]
		if !seen {
			standing = &Standing{Name: name, Team: team}
			byKey[key], order = standing, append(order, key)
		}
		standing.Solved += len(row.SolvedClueIDs)
		if row.Status == Completed {
			standing.Completed++
		}
	}
	standings := make([]Standing, 0, len(order))
	for _, key := range order {
		standings = append(standings, *byKey[key])
	}
	slices.SortStableFunc(standings, func(left, right Standing) int {
		return cmp.Or(cmp.Compare(right.Completed, left.Completed),
			cmp.Compare(right.Solved, left.Solved))
	})
	return standings[:min(keep, len(standings))], nil
}

// standingKey is who a row counts for: the team, or the player alone.
func (row playerRow) standingKey() (key, name string, team bool) {
	if row.TeamID != nil && row.TeamName != nil {
		return "team_" + strconv.FormatInt(*row.TeamID, 10), *row.TeamName,
			true
	}
	user := User{FirstName: row.FirstName, LastName: row.LastName,
		Email: row.Email}
	return "user_" + strconv.FormatInt(row.UserID, 10), user.DisplayName(),
		false
}

// playingRows are the running and finished adventures on playable hunts,
// hunts by name, each hunt's adventures by id; only one hunt's when
// huntID is set.
func playingRows(tx *gorm.DB, huntID *int64) ([]playerRow, error) {
	query := tx.Table("adventures").
		Select("adventures.*, users.first_name, users.last_name, "+
			"users.email, teams.id AS team_id, teams.name AS team_name").
		Joins("JOIN users ON users.id = adventures.user_id").
		Joins("JOIN hunts ON hunts.id = adventures.hunt_id").
		Joins("LEFT JOIN team_memberships ON "+
			"team_memberships.user_id = users.id").
		Joins("LEFT JOIN teams ON teams.id = team_memberships.team_id").
		Where("adventures.status IN ? AND hunts.status = ?",
			[]AdventureStatus{InProgress, Completed}, Approved).
		Where("EXISTS (SELECT 1 FROM clues WHERE clues.hunt_id = hunts.id)")
	if huntID != nil {
		query = query.Where("adventures.hunt_id = ?", *huntID)
	}
	var rows []playerRow
	err := query.Order("hunts.name, adventures.id").Scan(&rows).Error
	return rows, err
}
