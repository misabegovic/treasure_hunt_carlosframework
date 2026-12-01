package treasurehunt_test

import (
	"net/http"
	"testing"
)

func TestTheAppInstallsWithTheConferencesName(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	for _, path := range []string{"/manifest.webmanifest", "/manifest"} {
		recorder := app.get(t, path)
		wantStatus(t, recorder, http.StatusOK)
		wantBody(t, recorder, `"name":"RubyConf Treasure Hunt"`,
			`"start_url":"/"`, `"theme_color":"#e30818"`,
			`"src":"/static/icon-512.png"`)
	}
	wantStatus(t, app.get(t, "/static/icon-512.png"), http.StatusOK)
	wantBody(t, app.get(t, "/"), `rel="manifest" href="/manifest.webmanifest"`)
}

func TestTheServiceWorkerFallsBackToAnOfflinePage(t *testing.T) {
	t.Parallel()
	app := newApp(t)
	for _, path := range []string{"/sw.js", "/service-worker"} {
		recorder := app.get(t, path)
		wantStatus(t, recorder, http.StatusOK)
		if recorder.Header().Get("Content-Type") != "text/javascript" ||
			recorder.Header().Get("Cache-Control") != "no-cache" {
			t.Fatalf("%s served with %v", path, recorder.Header())
		}
		wantBody(t, recorder, `importScripts("/pwa/worker.js")`,
			"RastrilloPWA.install", "You're offline",
			"RubyConf Austria 2026 · Vienna")
	}
	wantStatus(t, app.get(t, "/pwa/worker.js"), http.StatusOK)
	wantStatus(t, app.get(t, "/pwa/client.mjs"), http.StatusOK)
}
