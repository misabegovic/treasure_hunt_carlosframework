package core

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo/op"
)

const maxTeamName = 50

// CreateTeam starts a team with the player as its first member, with a
// fresh invite code.
func (game *Game) CreateTeam(
	ctx context.Context, userID int64, name string,
) (Team, error) {
	name = strings.TrimSpace(name)
	team := Team{Name: name, InviteCode: inviteCode()}
	err := game.database.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {
			if err := refuseIfInTeam(tx, userID,
				"You are already in a team."); err != nil {
				return err
			}
			if err := validTeamName(tx, name); err != nil {
				return err
			}
			if err := tx.Create(&team).Error; err != nil {
				return err
			}
			return tx.Create(&TeamMembership{TeamID: team.ID,
				UserID: userID}).Error
		})
	return team, err
}

func validTeamName(tx *gorm.DB, name string) error {
	problem := ""
	switch {
	case name == "":
		problem = "Name can't be blank"
	case utf8.RuneCountInString(name) > maxTeamName:
		problem = "Name is too long (maximum is 50 characters)"
	default:
		var taken int64
		err := tx.Model(&Team{}).Where("lower(name) = lower(?)", name).
			Count(&taken).Error
		if err != nil {
			return err
		}
		if taken > 0 {
			problem = "Name has already been taken"
		}
	}
	if problem == "" {
		return nil
	}
	return op.Invalid{Fields: map[string]string{"name": problem}}
}

func refuseIfInTeam(tx *gorm.DB, userID int64, message string) error {
	team, err := TeamOf(tx, userID)
	if err != nil {
		return err
	}
	if team != nil {
		return refuse(message)
	}
	return nil
}

// JoinTeam puts the player in the team with this invite code, and
// brings their running adventures level with their new teammates'.
func (game *Game) JoinTeam(
	ctx context.Context, userID int64, code string,
) (Team, error) {
	var team Team
	err := game.database.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {
			if err := refuseIfInTeam(tx, userID,
				"You must leave your current team first."); err != nil {
				return err
			}
			err := tx.Where("invite_code = ?",
				strings.ToUpper(strings.TrimSpace(code))).First(&team).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return refuse("Invalid invite code.")
			}
			if err != nil {
				return err
			}
			err = tx.Create(&TeamMembership{TeamID: team.ID,
				UserID: userID}).Error
			if err != nil {
				return err
			}
			return catchUp(tx, team.ID, userID)
		})
	return team, err
}

// catchUp gives a new member's running adventures every clue their
// teammates solved on the same hunts.
func catchUp(tx *gorm.DB, teamID, userID int64) error {
	var shared []Adventure
	err := tx.Where("user_id IN (?) AND user_id <> ? AND status = ?",
		tx.Model(&TeamMembership{}).Select("user_id").
			Where("team_id = ?", teamID), userID, InProgress).
		Order("id").Find(&shared).Error
	if err != nil {
		return err
	}
	for _, teammate := range shared {
		mine, err := ActiveAdventure(tx, userID, teammate.HuntID)
		if err != nil {
			return err
		}
		if mine != nil {
			if err := merge(tx, mine, teammate.SolvedClueIDs); err != nil {
				return err
			}
		}
	}
	return nil
}

// merge adds clues solved elsewhere to an adventure and moves it on,
// completing it when nothing is left.
func merge(tx *gorm.DB, adventure *Adventure, solved IDList) error {
	changed := false
	for _, id := range solved {
		if !adventure.SolvedClueIDs.Has(id) {
			adventure.SolvedClueIDs = append(adventure.SolvedClueIDs, id)
			changed = true
		}
	}
	if !changed {
		return nil
	}
	if err := advance(tx, adventure); err != nil {
		return err
	}
	return tx.Model(adventure).Select("SolvedClueIDs", "CurrentClueID",
		"Status").Updates(adventure).Error
}

// LeaveTeam takes the player out of their team, and deletes the team
// once nobody is left. A team that finished a hunt is locked: the
// treasure was claimed in its name.
func (game *Game) LeaveTeam(ctx context.Context, userID int64) error {
	return game.database.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {
			team, err := TeamOf(tx, userID)
			if err != nil || team == nil {
				return errors.Join(err, refuse("You are not in a team."))
			}
			finished, err := TeamFinished(tx, team.ID)
			if err != nil {
				return err
			}
			if finished {
				return refuse(
					"You cannot leave a team that has claimed treasure.")
			}
			return leave(tx, team.ID, userID)
		})
}

func leave(tx *gorm.DB, teamID, userID int64) error {
	err := tx.Where("user_id = ?", userID).Delete(&TeamMembership{}).Error
	if err != nil {
		return err
	}
	var left int64
	err = tx.Model(&TeamMembership{}).Where("team_id = ?", teamID).
		Count(&left).Error
	if err != nil || left > 0 {
		return err
	}
	return tx.Delete(&Team{}, teamID).Error
}

// TeamFinished reports whether any member completed an adventure.
func TeamFinished(tx *gorm.DB, teamID int64) (bool, error) {
	var finished int64
	err := tx.Model(&Adventure{}).Where("status = ? AND user_id IN (?)",
		Completed, tx.Model(&TeamMembership{}).Select("user_id").
			Where("team_id = ?", teamID)).Count(&finished).Error
	return finished > 0, err
}

// RegenerateInviteCode replaces the team's invite code, so the old one
// stops letting people in.
func (game *Game) RegenerateInviteCode(
	ctx context.Context, team *Team,
) error {
	team.InviteCode = inviteCode()
	return game.database.WithContext(ctx).Model(team).
		Select("InviteCode").Updates(team).Error
}

// inviteCode is six upper-case letters and digits, as Rails' was.
func inviteCode() string {
	return strings.ToUpper(rand.Text()[:6])
}
