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
)

var hashedStylesheet = regexp.MustCompile(`/static/tokens\.[0-9a-f]{16}\.css`)

// The next two tests are about the placeholder index page, and yours to
// repoint or delete: putting "/" behind sign-in turns its GET into a 303.
func TestIndexRenders(t *testing.T) {
	t.Parallel()
	recorder := get(t, newApp(t), "/")
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /: status %d, want 200. Behind sign-in this "+
			"placeholder test fails: repoint or delete it", recorder.Code)
	}
	body := recorder.Body.String()
	if !strings.Contains(body, "this is a rastrillo app") {
		t.Errorf("GET /: no heading. If you replaced the placeholder index, "+
			"this test is yours to rewrite:\n%s", body)
	}
	catalog := rastrillo.BaseCatalogs()[genlocales.DefaultLocale]
	skip := template.HTMLEscapeString(catalog["rastrillo.ui.shell_skip"])
	if !strings.Contains(body, skip) {
		t.Errorf("GET /: no skip link in %s, the default language:\n%s",
			genlocales.DefaultLocale, body)
	}
}

func TestIndexLinksFingerprintedStylesheet(t *testing.T) {
	t.Parallel()
	handler := newApp(t)
	href := hashedStylesheet.FindString(get(t, handler, "/").Body.String())
	if href == "" {
		t.Fatal("the index page links no fingerprinted stylesheet. Behind " +
			"sign-in it redirects: point this test at a public page")
	}
	recorder := get(t, handler, href)
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET %s: status %d, want 200", href, recorder.Code)
	}
	const year = "public, max-age=31536000, immutable"
	if got := recorder.Header().Get("Cache-Control"); got != year {
		t.Errorf("GET %s: Cache-Control = %q, want immutable year", href, got)
	}
}

// The bare name is never cached long, so a changed file shows on reload.
func TestBareAssetNameStaysFresh(t *testing.T) {
	t.Parallel()
	recorder := get(t, newApp(t), "/static/tokens.css")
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
	handler := newApp(t)
	recorder := get(t, handler, "/menu")
	body := recorder.Body.String()
	_, index, ok := strings.Cut(body, `<div rst-shell-topbar="index">`)
	if recorder.Code != http.StatusOK || !ok ||
		!strings.Contains(index, `id="nav-home"`) {
		t.Fatalf("GET /menu: status %d, want 200 with the home row "+
			"in the index:\n%s", recorder.Code, body)
	}
	page := get(t, handler, "/").Body.String()
	if !strings.Contains(page, `href="/menu#nav-home" rel="up"`) {
		t.Errorf("GET /: no way up to the Menu's home row:\n%s", page)
	}
}
