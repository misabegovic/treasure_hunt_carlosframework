package treasurehunt_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"amadan.net/rastrillo/rastrillo/pow/powtest"
)

func TestSignInWelcomesThePlayerAtTheDashboard(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	app.player(t, "ada@example.com")
	page := app.get(t, "/login")
	time.Sleep(600 * time.Millisecond)
	recorder := app.post(t, "/login", powtest.Fill(t, page.Body.Bytes(),
		url.Values{"email": {"ADA@example.com"},
			"password": {testPassword}}))
	wantRedirect(t, recorder, "/dashboard")
	cookies := append(recorder.Result().Cookies(), flashOf(recorder)...)
	wantBody(t, app.get(t, "/dashboard", cookies...), "Welcome back!")
}

func TestSignInRefusesAWrongPassword(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	app.player(t, "ada@example.com")
	page := app.get(t, "/login")
	time.Sleep(600 * time.Millisecond)
	recorder := app.post(t, "/login", powtest.Fill(t, page.Body.Bytes(),
		url.Values{"email": {"ada@example.com"}, "password": {"nope"}}))
	wantStatus(t, recorder, http.StatusUnprocessableEntity)
	wantBody(t, recorder, "ada@example.com")
}

func TestSignedOutVisitorsAreSentToSignIn(t *testing.T) {
	t.Parallel()
	recorder := newApp(t).get(t, "/dashboard")
	wantStatus(t, recorder, http.StatusSeeOther)
	if got := recorder.Header().Get("Location"); got[:6] != "/login" {
		t.Fatalf("Location %q, want the sign-in page", got)
	}
}

func TestSignedInPlayersSkipTheLandingAndSignInPages(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	app.player(t, "ada@example.com")
	session := app.signInByForm(t, "ada@example.com")
	wantRedirect(t, app.get(t, "/", session), "/dashboard")
	wantRedirect(t, app.get(t, "/login", session), "/dashboard")
}

func TestLogOutEndsTheSession(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	app.player(t, "ada@example.com")
	session := app.signInByForm(t, "ada@example.com")
	recorder := app.post(t, "/logout", nil, session)
	wantStatus(t, recorder, http.StatusSeeOther)
	wantStatus(t, app.get(t, "/dashboard", session), http.StatusSeeOther)
	landing := app.get(t, "/", flashOf(recorder)...)
	wantBody(t, landing, "Logged out successfully")
}
