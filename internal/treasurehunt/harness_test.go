// Package treasurehunt_test exercises
// treasurehunt with real requests, using the same
// db.Open and New calls as cmd/treasurehunt/main.go.
package treasurehunt_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo/background"
	"amadan.net/rastrillo/rastrillo/blobs"
	"amadan.net/rastrillo/rastrillo/budget"
	"amadan.net/rastrillo/rastrillo/db"
	"amadan.net/rastrillo/rastrillo/dbtest"
	"amadan.net/rastrillo/rastrillo/password"
	"amadan.net/rastrillo/rastrillo/pow/powtest"
	"amadan.net/rastrillo/rastrillo/sessions"

	"treasurehunt/internal/treasurehunt"
	"treasurehunt/internal/treasurehunt/core"
)

// testOrigin is the app's origin here, which post presents as a browser
// form would.
const testOrigin = "http://app.test"

// testPassword is every test player's password.
const testPassword = "secret-sauce"

// schema is migrated once and copied for each test: migrating per test
// cost Tito Go 207ms a test against 2.5ms for a copy.
var schema = dbtest.FromSet(treasurehunt.BootSchema)

func TestMain(suite *testing.M) {
	code := budget.Main(suite)
	schema.Remove()
	os.Exit(code)
}

// testApp is the app as main.go builds it, plus its database for
// arranging rows and checking what a request wrote.
type testApp struct {
	handler  http.Handler
	database *gorm.DB
	sessions *sessions.Sessions
}

func newApp(t *testing.T) *testApp {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	database, err := db.Open(schema.Path(t), logger)
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	group := &background.Group{}
	t.Cleanup(group.Stop)
	mux, _, err := treasurehunt.New(database, testOrigin, group,
		photoStore(t), logger)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	signins, err := sessions.New(sessions.Config{DB: database.Writer(),
		Origin: testOrigin})
	if err != nil {
		t.Fatalf("sessions.New: %v", err)
	}
	return &testApp{handler: mux, database: database.G, sessions: signins}
}

func (app *testApp) get(
	t *testing.T, target string, cookies ...*http.Cookie,
) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, target, nil)
	return app.serve(request, cookies)
}

// post sends the Origin header csrf.Protect asks of a form; a 403 does
// not say it is missing.
func (app *testApp) post(
	t *testing.T, target string, form url.Values, cookies ...*http.Cookie,
) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, target,
		strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Origin", testOrigin)
	return app.serve(request, cookies)
}

func (app *testApp) serve(
	request *http.Request, cookies []*http.Cookie,
) *httptest.ResponseRecorder {
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	app.handler.ServeHTTP(recorder, request)
	return recorder
}

// player creates an attendee whose password is testPassword.
func (app *testApp) player(t *testing.T, email string) core.User {
	t.Helper()
	hash, err := password.Hash(testPassword)
	if err != nil {
		t.Fatal(err)
	}
	user := core.User{Email: email, PasswordHash: hash}
	app.create(t, &user)
	return user
}

// admin creates an admin whose password is testPassword.
func (app *testApp) admin(t *testing.T, email string) core.User {
	t.Helper()
	user := app.player(t, email)
	app.database.Model(&user).Update("admin", true)
	user.Admin = true
	return user
}

func (app *testApp) create(t *testing.T, row any) {
	t.Helper()
	if err := app.database.Create(row).Error; err != nil {
		t.Fatalf("create %T: %v", row, err)
	}
}

// signIn mints a session for a player, as the password plugin does
// once the form checks out, and returns its cookie. signin_test.go
// drives the real form, whose proof of work waits half a second.
func (app *testApp) signIn(t *testing.T, email string) *http.Cookie {
	t.Helper()
	var user core.User
	err := app.database.Where("email = ?", email).First(&user).Error
	if err != nil {
		t.Fatalf("sign in %s: %v", email, err)
	}
	token, err := app.sessions.Mint(sessions.Session{
		Subject: strconv.FormatInt(user.ID, 10), Method: "password",
		AuthTime: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	return &http.Cookie{Name: app.sessions.CookieName(), Value: token}
}

// signInByForm signs a player in through the real form, proof of work
// and all, and returns the session cookie.
func (app *testApp) signInByForm(t *testing.T, email string) *http.Cookie {
	t.Helper()
	page := app.get(t, "/login")
	// The proof's challenge refuses a post sooner than its MinAge.
	time.Sleep(600 * time.Millisecond)
	form := powtest.Fill(t, page.Body.Bytes(), url.Values{
		"email": {email}, "password": {testPassword}})
	recorder := app.post(t, "/login", form)
	if recorder.Code != http.StatusSeeOther {
		t.Fatalf("sign in %s: status %d, want 303:\n%s", email,
			recorder.Code, recorder.Body.String())
	}
	for _, cookie := range recorder.Result().Cookies() {
		if strings.HasSuffix(cookie.Name, "rastrillo_session") {
			return cookie
		}
	}
	t.Fatalf("sign in %s: no session cookie", email)
	return nil
}

// flashOf is the flash cookie a redirect set, to carry to the next page.
func flashOf(recorder *httptest.ResponseRecorder) []*http.Cookie {
	var flashes []*http.Cookie
	for _, cookie := range recorder.Result().Cookies() {
		if strings.HasPrefix(cookie.Name, "rastrillo_flash") {
			flashes = append(flashes, cookie)
		}
	}
	return flashes
}

func wantStatus(
	t *testing.T, recorder *httptest.ResponseRecorder, status int,
) {
	t.Helper()
	if recorder.Code != status {
		t.Fatalf("status %d, want %d:\n%s", recorder.Code, status,
			recorder.Body.String())
	}
}

func wantRedirect(
	t *testing.T, recorder *httptest.ResponseRecorder, location string,
) {
	t.Helper()
	wantStatus(t, recorder, http.StatusSeeOther)
	if got := recorder.Header().Get("Location"); got != location {
		t.Fatalf("Location %q, want %q", got, location)
	}
}

func wantBody(
	t *testing.T, recorder *httptest.ResponseRecorder, texts ...string,
) {
	t.Helper()
	body := recorder.Body.String()
	for _, text := range texts {
		if !strings.Contains(body, text) {
			t.Fatalf("the page lacks %q:\n%s", text, body)
		}
	}
}

// photoStore keeps a test's treasure photos in its own directory.
func photoStore(t testing.TB) blobs.Store {
	t.Helper()
	store, err := blobs.Dir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return store
}
