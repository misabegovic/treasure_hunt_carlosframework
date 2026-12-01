package admin

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"net/mail"
	"regexp"
	"strings"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo/action"
	"amadan.net/rastrillo/rastrillo/op"
	"amadan.net/rastrillo/rastrillo/password"

	"treasurehunt/internal/treasurehunt/core"
)

const (
	attendeesPage      action.Path = "/admin/attendees"
	newAttendeePage    action.Path = "/admin/attendees/new"
	bulkNewPage        action.Path = "/admin/attendees/bulk_new"
	bulkCreatePage     action.Path = "/admin/attendees/bulk_create"
	deleteAttendeePage action.Path = "/admin/attendees/{id}/delete"
	unflagPage         action.Path = "/admin/attendees/{id}/unflag"
)

var attendeeFields = fields("first_name", "last_name", "email")

func mountAttendees(routes *action.Routes, deps *Deps) {
	routes.Get(attendeesPage, deps.attendees)
	routes.Post(attendeesPage, deps.attendeeCreate)
	routes.Get(newAttendeePage, deps.attendeeNew)
	routes.Get(bulkNewPage, deps.bulkNew)
	routes.Post(bulkCreatePage, deps.bulkCreate)
	routes.Get(deleteAttendeePage, deps.attendeeDeleteConfirm)
	routes.Post(deleteAttendeePage, deps.attendeeDelete)
}

// attendeeRow is a player in the attendee list, with how many
// adventures they have started.
type attendeeRow struct {
	core.User
	Adventures int64
}

func (deps *Deps) attendees(visit *action.Visit) {
	var rows []attendeeRow
	err := deps.tx(visit).Model(&core.User{}).Select("users.*, "+
		"(SELECT count(*) FROM adventures WHERE adventures.user_id = "+
		"users.id) AS adventures").Where("admin = ?", false).
		Order("created_at DESC, id DESC").Scan(&rows).Error
	if visit.Refused(err) {
		return
	}
	visit.Render("admin/attendees", http.StatusOK, map[string]any{
		"Section": "admin", "Attendees": rows})
}

func (deps *Deps) attendeeNew(visit *action.Visit) {
	visit.Render("admin/attendee-form", http.StatusOK,
		formData(values{}, 0))
}

func (deps *Deps) attendeeCreate(visit *action.Visit) {
	parsed, err := visit.ReadForm(attendeeFields...)
	shown := again{"admin/attendee-form", parsed, formData(nil, 0)}
	if visit.RefusedShowing(err, shown) {
		return
	}
	user, secret, err := addAttendee(deps.tx(visit), echoOf(parsed))
	if visit.RefusedShowing(err, shown) {
		return
	}
	visit.Flash(fmt.Sprintf("Attendee %s created. Password: %s",
		user.Email, secret))
	visit.Redirect(string(attendeesPage))
}

func (deps *Deps) bulkNew(visit *action.Visit) {
	visit.Render("admin/bulk-form", http.StatusOK, map[string]any{
		"Section": "admin"})
}

// bulkCreate answers with the results page itself, not a redirect: the
// passwords are shown once and kept nowhere.
func (deps *Deps) bulkCreate(visit *action.Visit) {
	parsed, err := visit.ReadForm(fields("emails")...)
	if visit.Refused(err) {
		return
	}
	created, refused := importAttendees(deps.tx(visit),
		parsed.String("emails"))
	visit.Response().Header().Set("Cache-Control", "no-store")
	visit.Render("admin/bulk-results", http.StatusOK, map[string]any{
		"Section": "admin", "Created": created, "Refused": refused})
}

func (deps *Deps) attendeeDeleteConfirm(visit *action.Visit) {
	user, err := deps.loadAttendee(visit)
	if visit.Refused(err) {
		return
	}
	visit.Render("admin/delete", http.StatusOK, deletion("attendee",
		user.Email, string(attendeesPage), deleteAttendeePage.For(user.ID),
		"Their adventures and team place are removed with them."))
}

func (deps *Deps) attendeeDelete(visit *action.Visit) {
	user, err := deps.loadAttendee(visit)
	if visit.Refused(err) {
		return
	}
	err = deleteRow(deps.tx(visit), &core.User{}, user.ID)
	if visit.Refused(err) {
		return
	}
	deps.Notify(standingsTopic)
	visit.Flash("Attendee removed.")
	visit.Redirect(string(attendeesPage))
}

// loadAttendee is a player in the path; an admin account is not an
// attendee, and is never removed from here.
func (deps *Deps) loadAttendee(visit *action.Visit) (core.User, error) {
	var user core.User
	id, err := visit.PathID("id")
	if err != nil {
		return user, err
	}
	err = found(deps.tx(visit).First(&user, id).Error)
	if err == nil && user.Admin {
		err = op.Forbidden{Reason: "admins are not attendees"}
	}
	return user, err
}

func (deps *Deps) unflag(visit *action.Visit) {
	var user core.User
	id, err := visit.PathID("id")
	if err == nil {
		err = found(deps.tx(visit).First(&user, id).Error)
	}
	if err == nil {
		err = deps.tx(visit).Model(&user).Updates(map[string]any{
			"flagged_at": nil, "flag_reason": ""}).Error
	}
	if visit.Refused(err) {
		return
	}
	visit.Flash(user.DisplayName() + " unflagged.")
	visit.Redirect(string(core.AdminPage))
}

// emailFormat is close to Ruby's URI::MailTo::EMAIL_REGEXP, which the
// Rails app validated with.
var emailFormat = regexp.MustCompile(`^[a-zA-Z0-9.!#$%&'*+/=?^_` + "`" +
	`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?` +
	`(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`)

// addAttendee creates a player with a random ten-character password,
// which it returns: the only time anyone sees it.
func addAttendee(tx *gorm.DB, input values) (core.User, string, error) {
	email := strings.ToLower(strings.TrimSpace(input["email"]))
	if problem := emailProblem(tx, email); problem != "" {
		return core.User{}, "", op.Invalid{
			Fields: map[string]string{"email": problem}}
	}
	secret := newPassword()
	hash, err := password.Hash(secret)
	if err != nil {
		return core.User{}, "", err
	}
	user := core.User{Email: email, PasswordHash: hash,
		FirstName: strings.TrimSpace(input["first_name"]),
		LastName:  strings.TrimSpace(input["last_name"])}
	return user, secret, tx.Create(&user).Error
}

// emailProblem is what is wrong with an address, in Rails' words.
func emailProblem(tx *gorm.DB, email string) string {
	if email == "" {
		return "Email can't be blank"
	}
	if _, err := mail.ParseAddress(email); err != nil ||
		!emailFormat.MatchString(email) {
		return "Email is invalid"
	}
	var taken int64
	tx.Model(&core.User{}).Where("email = ?", email).Count(&taken)
	if taken > 0 {
		return "Email has already been taken"
	}
	return ""
}

// newPassword is ten random letters and digits, as Rails' was.
func newPassword() string {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ" +
		"abcdefghijklmnopqrstuvwxyz0123456789"
	bytes := make([]byte, 10)
	_, _ = rand.Read(bytes)
	for index, value := range bytes {
		bytes[index] = alphabet[int(value)%len(alphabet)]
	}
	return string(bytes)
}
