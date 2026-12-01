package treasurehunt

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"

	"amadan.net/rastrillo/pwa"
	"amadan.net/rastrillo/rastrillo/action"

	"treasurehunt/internal/treasurehunt/core"
)

// The install and offline pieces. /manifest and /service-worker are the
// Rails app's own paths, kept so phones that installed it still update.
const (
	manifestPage       action.Path = "/manifest.webmanifest"
	legacyManifestPage action.Path = "/manifest"
	workerPage         action.Path = "/sw.js"
	legacyWorkerPage   action.Path = "/service-worker"
)

// installKit is the manifest and the worker, built once at boot.
type installKit struct {
	manifest, worker http.Handler
}

func newInstallKit(conference core.Conference) (installKit, error) {
	manifest, err := appManifest(conference).Handler()
	if err != nil {
		return installKit{}, err
	}
	worker, err := serviceWorker(conference)
	return installKit{manifest: manifest, worker: worker}, err
}

// mountPWA serves the manifest, the worker and its helper scripts,
// outside sign-in: an installed app's first launch has no session.
func (app *App) mountPWA(routes *action.Routes) {
	kit := app.install
	routes.Mount("/pwa", http.StripPrefix("/pwa", pwa.Assets()), "pwa")
	routes.Handle(http.MethodGet, manifestPage, kit.manifest, "manifest")
	routes.Handle(http.MethodGet, legacyManifestPage, kit.manifest,
		"legacyManifest")
	routes.Handle(http.MethodGet, workerPage, kit.worker, "serviceWorker")
	routes.Handle(http.MethodGet, legacyWorkerPage, kit.worker,
		"legacyServiceWorker")
}

// appManifest is the installed app's identity, named for the event.
func appManifest(conference core.Conference) pwa.Manifest {
	return pwa.Manifest{ID: "/", Name: conference.ShortName,
		ShortName: "Treasure Hunt", StartURL: "/", Scope: "/",
		Display: "standalone", ThemeColor: conference.ThemeColor,
		BackgroundColor: "#faf9f7", Icons: []pwa.Icon{
			{Src: "/static/icon-192.png", Sizes: "192x192",
				Type: "image/png"},
			{Src: "/static/icon-512.png", Sizes: "512x512",
				Type: "image/png"},
			{Src: "/static/icon-512.png", Sizes: "512x512",
				Type: "image/png", Purpose: "maskable"}}}
}

// offlinePage is what a navigation shows with no network: public, the
// same for everyone, and free of scripts. The worker serves it under its
// own policy, which allows its inline styles and nothing else, so it
// lives in _offline/, where the page CSP check (rastrillo csp) does not
// look: no page of the app's renders it.
//
//go:embed _offline/page.html
var offlineFS embed.FS

var offlinePage = template.Must(
	template.ParseFS(offlineFS, "_offline/page.html"))

// serviceWorker is the app's one worker: the kit's offline fallback,
// fed the event's offline page.
func serviceWorker(conference core.Conference) (http.Handler, error) {
	var page bytes.Buffer
	if err := offlinePage.Execute(&page, conference); err != nil {
		return nil, err
	}
	offline, err := json.Marshal(page.String())
	if err != nil {
		return nil, err
	}
	script := fmt.Sprintf("importScripts(\"/pwa/worker.js\");\n"+
		"RastrilloPWA.install({offlineHTML: %s});\n", offline)
	return http.HandlerFunc(func(
		response http.ResponseWriter, _ *http.Request,
	) {
		response.Header().Set("Content-Type", "text/javascript")
		response.Header().Set("Cache-Control", "no-cache")
		_, _ = response.Write([]byte(script))
	}), nil
}
