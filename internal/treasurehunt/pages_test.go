package treasurehunt_test

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"amadan.net/rastrillo/rastrillo"

	genlocales "treasurehunt/gen/locales"
	"treasurehunt/internal/treasurehunt"
	"treasurehunt/internal/treasurehunt/core"
)

var hashedStylesheet = regexp.MustCompile(`/static/app\.[0-9a-f]{16}\.css`)

func TestLandingNamesTheConferenceAndItsHunts(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	hunt := app.playableHunt(t, "The Hidden City", 2)
	app.create(t, &core.Hunt{Name: "Secret draft", Status: core.Draft})
	recorder := app.get(t, "/")
	wantStatus(t, recorder, http.StatusOK)
	wantBody(t, recorder, "Hunt for treasure across",
		"RubyConf Austria 2026", hunt.Name, "2 clues")
	if strings.Contains(recorder.Body.String(), "Secret draft") {
		t.Error("the landing page lists a draft hunt")
	}
	catalog := rastrillo.BaseCatalogs()[genlocales.DefaultLocale]
	skip := template.HTMLEscapeString(catalog["rastrillo.ui.shell_skip"])
	wantBody(t, recorder, skip)
}

func TestLandingLinksFingerprintedStylesheet(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	href := hashedStylesheet.FindString(app.get(t, "/").Body.String())
	if href == "" {
		t.Fatal("the landing page links no fingerprinted stylesheet")
	}
	recorder := app.get(t, href)
	wantStatus(t, recorder, http.StatusOK)
	const year = "public, max-age=31536000, immutable"
	if got := recorder.Header().Get("Cache-Control"); got != year {
		t.Errorf("GET %s: Cache-Control = %q, want immutable year", href, got)
	}
}

// The bare name is never cached long, so a changed file shows on reload.
func TestBareAssetNameStaysFresh(t *testing.T) {
	t.Parallel()
	recorder := newApp(t).get(t, "/static/tokens.css")
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /static/tokens.css: status %d, want 200",
			recorder.Code)
	}
	if got := recorder.Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("Cache-Control = %q, want no-cache", got)
	}
}

// A panic's page is the framework's error-page partial, not net/http's.
func TestErrorPageRendersFrameworkPartial(t *testing.T) {
	t.Parallel()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	treasurehunt.ErrorPage(recorder, request,
		http.StatusInternalServerError, "abc123")
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("ErrorPage: status %d, want %d", recorder.Code,
			http.StatusInternalServerError)
	}
	catalog := rastrillo.BaseCatalogs()[genlocales.DefaultLocale]
	title := template.HTMLEscapeString(catalog["rastrillo.ui.error_500_title"])
	body := recorder.Body.String()
	if !strings.Contains(body, title) || !strings.Contains(body, "abc123") {
		t.Errorf("ErrorPage: no 500 title or ref:\n%s", body)
	}
}

func TestMenuRenders(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	recorder := app.get(t, "/menu")
	body := recorder.Body.String()
	_, index, ok := strings.Cut(body, `<div rst-shell-topbar="index">`)
	if recorder.Code != http.StatusOK || !ok ||
		!strings.Contains(index, `id="nav-leaderboard"`) {
		t.Fatalf("GET /menu: status %d, want 200 with the home row "+
			"in the index:\n%s", recorder.Code, body)
	}
	page := app.get(t, "/login").Body.String()
	if !strings.Contains(page, `href="/menu#nav-login" rel="up"`) {
		t.Errorf("GET /login: no way up to the Menu's row:\n%s", page)
	}
}
