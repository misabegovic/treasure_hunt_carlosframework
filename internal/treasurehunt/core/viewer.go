package core

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

// Viewer is who is signed in on this request, with their team.
type Viewer struct {
	User User
	Team *Team
}

type viewerKey struct{}

// WithViewer puts the signed-in player on a context.
func WithViewer(ctx context.Context, viewer Viewer) context.Context {
	return context.WithValue(ctx, viewerKey{}, viewer)
}

// ViewerFrom is the signed-in player, if there is one.
func ViewerFrom(ctx context.Context) (Viewer, bool) {
	viewer, ok := ctx.Value(viewerKey{}).(Viewer)
	return viewer, ok
}

// LoadViewer reads a user and their team. A user deleted since signing
// in is not found.
func LoadViewer(tx *gorm.DB, userID int64) (Viewer, bool, error) {
	var user User
	err := tx.First(&user, userID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Viewer{}, false, nil
	}
	if err != nil {
		return Viewer{}, false, err
	}
	team, err := TeamOf(tx, userID)
	return Viewer{User: user, Team: team}, true, err
}

// TeamOf is the team a user belongs to, or nil.
func TeamOf(tx *gorm.DB, userID int64) (*Team, error) {
	var team Team
	err := tx.Where("id IN (?)", tx.Model(&TeamMembership{}).
		Select("team_id").Where("user_id = ?", userID)).First(&team).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &team, nil
}

// TeamMembers are a team's players in the order they joined.
func TeamMembers(tx *gorm.DB, teamID int64) ([]User, error) {
	var members []User
	err := tx.Joins("JOIN team_memberships ON "+
		"team_memberships.user_id = users.id").
		Where("team_memberships.team_id = ?", teamID).
		Order("team_memberships.created_at, users.id").Find(&members).Error
	return members, err
}

// EnsureAdmin makes the account with this email an admin, creating it
// with the password hash makes when there is none. It reports whether
// it created the account.
func EnsureAdmin(
	tx *gorm.DB, email string, hash func() (string, error),
) (bool, error) {
	var user User
	err := tx.Where("email = ?", email).First(&user).Error
	if err == nil {
		return false, tx.Model(&user).Update("admin", true).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, err
	}
	hashed, err := hash()
	if err != nil {
		return false, err
	}
	user = User{Email: email, PasswordHash: hashed, Admin: true}
	return true, tx.Create(&user).Error
}
