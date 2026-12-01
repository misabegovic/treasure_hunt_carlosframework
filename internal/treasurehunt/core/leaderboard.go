package core

import (
	"cmp"
	"slices"
	"time"

	"gorm.io/gorm"
)

// Entry is one team, or one player on their own, on a hunt's board:
// their best adventure on it.
type Entry struct {
	Key         string
	Name        string
	Team        bool
	MemberCount int64
	Solved      int
	Total       int
	Completed   bool
	LastSolveAt time.Time
}

// Board is one hunt's ranking.
type Board struct {
	Hunt    HuntSummary
	Entries []Entry
}

// Leaderboard ranks, per playable hunt, each team or solo player by
// their best adventure: most clues solved first, and the earlier last
// progress breaks a tie.
func Leaderboard(tx *gorm.DB) ([]Board, error) {
	hunts, err := PlayableHunts(tx)
	if err != nil {
		return nil, err
	}
	sizes, err := teamSizes(tx)
	if err != nil {
		return nil, err
	}
	boards := make([]Board, len(hunts))
	for index, hunt := range hunts {
		rows, err := playingRows(tx, &hunt.ID)
		if err != nil {
			return nil, err
		}
		boards[index] = Board{Hunt: hunt,
			Entries: rank(rows, int(hunt.ClueCount), sizes)}
	}
	return boards, nil
}

func rank(rows []playerRow, total int, sizes map[int64]int64) []Entry {
	best := map[string]Entry{}
	var order []string
	for _, row := range rows {
		key, name, team := row.standingKey()
		entry, seen := best[key]
		if seen && len(row.SolvedClueIDs) <= entry.Solved {
			continue
		}
		if !seen {
			order = append(order, key)
		}
		size := int64(1)
		if team {
			size = sizes[*row.TeamID]
		}
		best[key] = Entry{Key: key, Name: name, Team: team,
			MemberCount: size, Solved: len(row.SolvedClueIDs), Total: total,
			Completed: row.Status == Completed, LastSolveAt: row.UpdatedAt}
	}
	entries := make([]Entry, 0, len(order))
	for _, key := range order {
		entries = append(entries, best[key])
	}
	slices.SortStableFunc(entries, func(left, right Entry) int {
		return cmp.Or(cmp.Compare(right.Solved, left.Solved),
			left.LastSolveAt.Compare(right.LastSolveAt))
	})
	return entries
}

// teamSizes is how many members each team has.
func teamSizes(tx *gorm.DB) (map[int64]int64, error) {
	var counts []struct{ TeamID, Members int64 }
	err := tx.Model(&TeamMembership{}).
		Select("team_id, count(*) AS members").Group("team_id").
		Scan(&counts).Error
	sizes := map[int64]int64{}
	for _, count := range counts {
		sizes[count.TeamID] = count.Members
	}
	return sizes, err
}

// StandingKey is how a board names the viewer's entry: their team's,
// or their own when they play alone.
func (viewer Viewer) StandingKey() string {
	row := playerRow{Adventure: Adventure{UserID: viewer.User.ID}}
	if viewer.Team != nil {
		row.TeamID, row.TeamName = &viewer.Team.ID, &viewer.Team.Name
	}
	key, _, _ := row.standingKey()
	return key
}

// TeamHunt is a team's progress on one hunt: its best adventure there.
type TeamHunt struct {
	Hunt      Hunt
	Solved    int
	Total     int64
	Completed bool
}

// TeamProgress is a team's progress on each hunt any member played.
func TeamProgress(tx *gorm.DB, teamID int64) ([]TeamHunt, error) {
	var adventures []Adventure
	err := tx.Preload("Hunt").Where("user_id IN (?)",
		tx.Model(&TeamMembership{}).Select("user_id").
			Where("team_id = ?", teamID)).Order("hunt_id, id").
		Find(&adventures).Error
	if err != nil {
		return nil, err
	}
	var progress []TeamHunt
	for _, adventure := range adventures {
		last := len(progress) - 1
		if last < 0 || progress[last].Hunt.ID != adventure.HuntID {
			total, err := ClueCount(tx, adventure.HuntID)
			if err != nil {
				return nil, err
			}
			progress = append(progress, TeamHunt{Hunt: *adventure.Hunt,
				Total: total})
			last++
		}
		progress[last].Solved = max(progress[last].Solved,
			len(adventure.SolvedClueIDs))
		progress[last].Completed = progress[last].Completed ||
			adventure.Status == Completed
	}
	return progress, nil
}

// Stats are the platform's numbers, as /stats serves them.
type Stats struct {
	Hunts       int64  `json:"hunts"`
	Clues       int64  `json:"clues"`
	Locations   int64  `json:"locations"`
	Cities      int64  `json:"cities"`
	Countries   int64  `json:"countries"`
	GeneratedAt string `json:"generated_at"`
}

// CountStats counts approved hunts and their clues, and the locations,
// cities and countries there are.
func CountStats(tx *gorm.DB, now time.Time) (Stats, error) {
	stats := Stats{GeneratedAt: now.UTC().Format(time.RFC3339)}
	approved := tx.Model(&Hunt{}).Select("id").Where("status = ?", Approved)
	return stats, firstError(
		tx.Model(&Hunt{}).Where("status = ?", Approved).Count(&stats.Hunts),
		tx.Model(&Clue{}).Where("hunt_id IN (?)", approved).
			Count(&stats.Clues),
		tx.Model(&Location{}).Count(&stats.Locations),
		tx.Model(&Location{}).Distinct("city").Count(&stats.Cities),
		tx.Model(&Location{}).Distinct("country").Count(&stats.Countries))
}

func firstError(results ...*gorm.DB) error {
	for _, result := range results {
		if result.Error != nil {
			return result.Error
		}
	}
	return nil
}
