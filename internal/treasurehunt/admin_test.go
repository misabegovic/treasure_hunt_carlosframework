package treasurehunt_test

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"treasurehunt/internal/treasurehunt/core"
)

// signInAdmin creates an admin and signs them in.
func (app *testApp) signInAdmin(t *testing.T) *http.Cookie {
	t.Helper()
	app.admin(t, "root@example.com")
	return app.signIn(t, "root@example.com")
}

func TestTheAdminAreaIsForAdminsOnly(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	wantStatus(t, app.get(t, "/admin"), http.StatusSeeOther)
	app.player(t, "ada@example.com")
	player := app.signIn(t, "ada@example.com")
	for _, path := range []string{"/admin", "/admin/hunts",
		"/admin/attendees", "/admin/teams/1"} {
		wantStatus(t, app.get(t, path, player), http.StatusForbidden)
	}
	wantStatus(t, app.post(t, "/admin/hunts", url.Values{
		"name": {"Sneaky"}}, player), http.StatusForbidden)
}

func TestTheAdminDashboardCountsThePlatform(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	app.playableHunt(t, "The Hidden City", 3)
	flagged := time.Now()
	app.create(t, &core.User{Email: "eve@example.com", PasswordHash: "x",
		FlaggedAt: &flagged, FlagReason: "Teleporting"})
	admin := app.signInAdmin(t)
	wantBody(t, app.get(t, "/admin", admin), "Dashboard", "Users",
		"Admin Users: <strong>1</strong>",
		"Draft: <strong>0</strong> | Approved: <strong>1</strong>",
		"Flagged Users (1)", "Teleporting", "Unflag")
	page := app.follow(t, app.post(t, "/admin/attendees/1/unflag", nil,
		admin), admin)
	if !strings.Contains(page, "eve unflagged.") ||
		strings.Contains(page, "Flagged Users") {
		t.Fatalf("not unflagged:\n%s", page)
	}
}

func TestAnAdminCreatesEditsAndDeletesALocation(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	admin := app.signInAdmin(t)
	form := url.Values{"name": {"Stephansdom"}, "lat": {"48.2085"},
		"long": {"16.3731"}, "country": {"Austria"}, "city": {"Vienna"},
		"difficulty": {"medium"}, "unlock_radius": {"40"},
		"tags": {"church, gothic"}}
	page := app.follow(t, app.post(t, "/admin/locations", form, admin),
		admin)
	for _, text := range []string{"Location was successfully created.",
		"Stephansdom", "48.2085, 16.3731", "40 meters", ">church<",
		">gothic<"} {
		if !strings.Contains(page, text) {
			t.Fatalf("the location lacks %q:\n%s", text, page)
		}
	}
	form.Set("name", "St. Stephen's Cathedral")
	page = app.follow(t, app.post(t, "/admin/locations/1", form, admin),
		admin)
	if !strings.Contains(page, "St. Stephen&#39;s Cathedral") {
		t.Fatalf("not updated:\n%s", page)
	}
	wantBody(t, app.get(t, "/admin/locations/1/delete", admin),
		"Delete this location?")
	wantRedirect(t, app.post(t, "/admin/locations/1/delete", nil, admin),
		"/admin/locations")
	wantStatus(t, app.get(t, "/admin/locations/1", admin),
		http.StatusNotFound)
}

func TestALocationFormNamesWhatIsWrong(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	admin := app.signInAdmin(t)
	recorder := app.post(t, "/admin/locations", url.Values{
		"name": {""}, "lat": {"91"}, "long": {"east"}, "country": {"AT"},
		"city": {"Vienna"}, "difficulty": {"easy"},
		"unlock_radius": {"0"}}, admin)
	wantStatus(t, recorder, http.StatusUnprocessableEntity)
	wantBody(t, recorder, "Please fix the following errors:",
		"Name can&#39;t be blank", "Lat must be between -90 and 90",
		"Long is not a number", "Unlock radius must be greater than 0",
		`value="AT"`)
}

func TestAnAdminRunsAHuntAndItsTreasure(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	admin := app.signInAdmin(t)
	page := app.follow(t, app.post(t, "/admin/hunts", url.Values{
		"name": {"Vienna Reinvented"}, "status": {"approved"},
		"difficulty": {"challenging"}, "hunt_type": {"reward"},
		"language": {"en"}, "estimated_duration_min": {"90"},
		"treasure_location":    {"Wangari-Maathai-Platz 3"},
		"treasure_access_code": {"1234"}}, admin), admin)
	for _, text := range []string{"Hunt was successfully created.",
		"Vienna Reinvented", "Approved", "90 minutes",
		"Wangari-Maathai-Platz 3", "Available", "Mark as Claimed"} {
		if !strings.Contains(page, text) {
			t.Fatalf("the hunt lacks %q:\n%s", text, page)
		}
	}
	page = app.follow(t, app.post(t, "/admin/hunts/1/treasure_claim", nil,
		admin), admin)
	if !strings.Contains(page, "Claimed by Admin at") {
		t.Fatalf("not claimed:\n%s", page)
	}
	page = app.follow(t, app.post(t, "/admin/hunts/1/treasure_available",
		nil, admin), admin)
	if !strings.Contains(page, "Mark as Claimed") {
		t.Fatalf("not available again:\n%s", page)
	}
	wantStatus(t, app.post(t, "/admin/hunts", url.Values{
		"name": {"Bad"}, "status": {"live"}, "difficulty": {"easy"},
		"hunt_type": {"for_fun"}, "language": {"en"}}, admin),
		http.StatusUnprocessableEntity)
}

// upload posts a photo to the treasure photo form.
func (app *testApp) upload(
	t *testing.T, path, kind string, session *http.Cookie,
) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := make(map[string][]string)
	header["Content-Disposition"] = []string{
		`form-data; name="treasure_image"; filename="chest.png"`}
	header["Content-Type"] = []string{kind}
	part, err := writer.CreatePart(header)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("not really a png")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, path, &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Origin", testOrigin)
	return app.serve(request, []*http.Cookie{session})
}

func TestTheTreasurePhotoIsForAdminsAndFinishers(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	hunt := app.playableHunt(t, "The Hidden City", 1)
	admin := app.signInAdmin(t)
	photo := fmt.Sprintf("/admin/hunts/%d/treasure_image", hunt.ID)
	wantStatus(t, app.upload(t, photo, "text/plain", admin),
		http.StatusUnprocessableEntity)
	wantRedirect(t, app.upload(t, photo, "image/png", admin),
		fmt.Sprintf("/admin/hunts/%d", hunt.ID))
	served := fmt.Sprintf("/hunts/%d/treasure_image", hunt.ID)
	recorder := app.get(t, served, admin)
	wantStatus(t, recorder, http.StatusOK)
	if recorder.Header().Get("Content-Type") != "image/png" ||
		recorder.Body.String() != "not really a png" {
		t.Fatalf("served %q as %s", recorder.Body.String(),
			recorder.Header().Get("Content-Type"))
	}
	session, adventure := app.startAdventure(t, hunt)
	wantStatus(t, app.get(t, served, session), http.StatusNotFound)
	app.database.Model(&adventure).Update("status", core.Completed)
	wantStatus(t, app.get(t, served, session), http.StatusOK)
}

func TestAnAdminWritesClues(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	hunt := app.playableHunt(t, "The Hidden City", 1)
	taken := app.clues(t, hunt)[0].Location
	spare := app.location(t, "Karlskirche", 48.1983, 16.3717)
	admin := app.signInAdmin(t)
	wantBody(t, app.get(t, fmt.Sprintf("/admin/clues/new?hunt_id=%d",
		hunt.ID), admin), "Select a location", "Karlskirche")
	duplicate := app.post(t, "/admin/clues", url.Values{
		"hunt_id": {fmt.Sprint(hunt.ID)}, "difficulty": {"easy"},
		"location_id": {fmt.Sprint(taken.ID)}}, admin)
	wantStatus(t, duplicate, http.StatusUnprocessableEntity)
	wantBody(t, duplicate,
		"Hunt can only have one clue per location in a hunt")
	page := app.follow(t, app.post(t, "/admin/clues", url.Values{
		"hunt_id": {fmt.Sprint(hunt.ID)}, "difficulty": {"hard"},
		"location_id": {fmt.Sprint(spare.ID)}, "title": {"The Dome"},
		"riddle": {"Two columns, one dome."},
		"hints":  {"Look up, then left\nIt has two columns"}}, admin), admin)
	for _, text := range []string{"Clue was successfully created.",
		"The Dome", "Two columns, one dome.", "Look up, then left",
		"It has two columns", "Karlskirche"} {
		if !strings.Contains(page, text) {
			t.Fatalf("the clue lacks %q:\n%s", text, page)
		}
	}
	wantBody(t, app.get(t, fmt.Sprintf("/admin/clues?hunt_id=%d", hunt.ID),
		admin), "Karlskirche", "Show every hunt")
}

func TestAnAdminAddsAttendeesOneOrManyAtATime(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	admin := app.signInAdmin(t)
	page := app.follow(t, app.post(t, "/admin/attendees", url.Values{
		"first_name": {"Ada"}, "email": {"Ada@Example.com"}}, admin), admin)
	if !strings.Contains(page, "Attendee ada@example.com created. "+
		"Password: ") {
		t.Fatalf("no password shown:\n%s", page)
	}
	taken := app.post(t, "/admin/attendees", url.Values{
		"email": {"ada@example.com"}}, admin)
	wantStatus(t, taken, http.StatusUnprocessableEntity)
	wantBody(t, taken, "Email has already been taken")
	results := app.post(t, "/admin/attendees/bulk_create", url.Values{
		"emails": {"bob@example.com\ncarol@example.com; bob@example.com," +
			"not-an-email\nada@example.com"}}, admin)
	wantStatus(t, results, http.StatusOK)
	wantBody(t, results, "Created (2)", "bob@example.com",
		"carol@example.com", "Errors (2)", "Email is invalid",
		"Email has already been taken", "cannot be retrieved later")
	wantBody(t, app.get(t, "/admin/attendees", admin), "3 registered")
}

func TestAnAdminRemovesAnAttendeeButNeverAnAdmin(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	ada := app.player(t, "ada@example.com")
	admin := app.signInAdmin(t)
	remove := fmt.Sprintf("/admin/attendees/%d/delete", ada.ID)
	wantBody(t, app.get(t, remove, admin), "Delete this attendee?")
	page := app.follow(t, app.post(t, remove, nil, admin), admin)
	if !strings.Contains(page, "Attendee removed.") {
		t.Fatalf("not removed:\n%s", page)
	}
	var root core.User
	app.database.Where("email = ?", "root@example.com").First(&root)
	wantStatus(t, app.post(t, fmt.Sprintf("/admin/attendees/%d/delete",
		root.ID), nil, admin), http.StatusForbidden)
}

func TestAnAdminSeesTheTeams(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	ada := app.player(t, "ada@example.com")
	team := core.Team{Name: "Ruby Hunters", InviteCode: "ABC123"}
	app.create(t, &team)
	app.create(t, &core.TeamMembership{TeamID: team.ID, UserID: ada.ID})
	admin := app.signInAdmin(t)
	wantBody(t, app.get(t, "/admin/teams", admin), "1 total",
		"Ruby Hunters", "<td>1</td>", "ABC123")
	wantBody(t, app.get(t, fmt.Sprintf("/admin/teams/%d", team.ID), admin),
		"Members (1)", "ada@example.com", "No hunts started yet.")
}
