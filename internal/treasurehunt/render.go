package treasurehunt

import (
	"embed"
	"fmt"
	"html/template"
	"maps"
	"math"
	"net/http"
	"strconv"
	"strings"

	"amadan.net/rastrillo/rastrillo"
	"amadan.net/rastrillo/rastrillo/flash"
	"amadan.net/rastrillo/rastrillo/live"
	"amadan.net/rastrillo/rastrillo/locales"
	"amadan.net/rastrillo/rastrillo/ui"

	genlocales "treasurehunt/gen/locales"
	"treasurehunt/internal/treasurehunt/core"
	"treasurehunt/internal/treasurehunt/icons"
)

//go:embed templates static
var appFS embed.FS

// assets fingerprints static/: {{asset "static/tokens.css"}} is a URL
// with the content's hash in it, so it is cached for a year.
var assets = rastrillo.NewAssets(appFS)

var pages, pagesErr = newPages()

// rootPages are the pages this package draws; each feature package
// brings its own.
var rootPages = []string{"index", "errors", "tokens", "login"}

func newPages() (*ui.Pages, error) {
	config, err := locales.CheckConfig(
		genlocales.DefaultLocale, genlocales.Locales)
	if err != nil {
		return nil, err
	}
	files := map[string]ui.PageFile{}
	for _, name := range rootPages {
		files[name] = ui.PageFile{Path: "templates/" + name + ".html"}
	}
	for _, feature := range features {
		for _, name := range feature.pages {
			files[name] = ui.PageFile{FS: feature.templates,
				Path: "templates/" + strings.TrimPrefix(name,
					feature.prefix) + ".html"}
		}
	}
	funcs := template.FuncMap{"icon": icons.Icon,
		"iconAssets": icons.Assets, "asset": assets.Path}
	maps.Copy(funcs, pageFuncs)
	maps.Copy(funcs, adminFuncs)
	return ui.NewPages(ui.PagesConfig{
		App: appFS, Layout: "templates/layout.html",
		Shared: []string{"templates/shared.html"},
		Pages:  files, Locale: config, Assets: assets,
		// Both icon seams, always: icon alone breaks cdn and js icons.
		Funcs: funcs,
	})
}

// pageFuncs word the game's values for its pages.
var pageFuncs = template.FuncMap{"initial": initial, "add": add,
	"plural": plural, "deref": deref, "accuracy": accuracy,
	"numeral": core.Numeral, "medal": medal, "ordinal": ordinal,
	"percent": percent, "difficulties": core.DifficultyChoices,
	"hasPrefix":    strings.HasPrefix,
	"huntStatuses": core.HuntStatusChoices, "huntTypes": core.HuntTypeChoices}

// contextFor is each request's Ctx. Its Render draws through the request
// it was built for, so a page has that request's language and base path.
func (app *App) contextFor(request *http.Request) (*rastrillo.Ctx, error) {
	return &rastrillo.Ctx{
		DB: app.database.Writer(), Logger: app.logger, Assets: assets,
		Authorize: authorize, ErrorPage: ErrorPage,
		Render: func(_ *rastrillo.Ctx, response http.ResponseWriter,
			page string, status int, data any) {
			renderPage(response, request, app.live, page, status, data)
		},
	}, nil
}

func renderPage(
	response http.ResponseWriter, request *http.Request, hub *live.Hub,
	page string, status int, data any,
) {
	ok := status == http.StatusOK
	if ok {
		status = 0 // writes no 200, so a status already sent stands
	}
	err := pages.Render(response, request, status, page,
		func(takeFlash bool) (any, error) {
			values, isMap := data.(map[string]any)
			if !isMap && data != nil {
				return data, nil
			}
			values = withRequest(request, values)
			values["Live"] = hub.View(request)
			if takeFlash && ok { // a flash follows a 303
				showFlash(values, response, request)
			}
			return values, nil
		})
	if err != nil {
		http.Error(response, "Something went wrong.",
			http.StatusInternalServerError)
	}
}

// showFlash files the flash by its kind: a notice is the calm line the
// layout keeps for live.js, an alert a problem, and a check-<level> the
// result of a location check, worded by how close it came.
func showFlash(
	values map[string]any, response http.ResponseWriter,
	request *http.Request,
) {
	message, found := flash.Take(response, request)
	if !found {
		return
	}
	switch level, isCheck := strings.CutPrefix(message.Kind, "check-"); {
	case isCheck:
		values["Check"] = core.Temperature{Level: level,
			Message: message.Message}
	case message.Kind == "alert":
		values["Alert"] = message.Message
	default:
		values["Notice"] = message.Message
	}
}

// withRequest copies data, so a map the caller reuses never carries one
// request's language into the next.
func withRequest(request *http.Request, data map[string]any) map[string]any {
	values := map[string]any{"Section": ""}
	maps.Copy(values, data)
	localized := ui.ForRequest(request)
	values["L"] = pages.LocalizerFor(request)
	values["Locales"], values["Return"] = localized.Locales, localized.Return
	values["Scheme"], values["Base"] = localized.Scheme, localized.Base
	values["Conference"] = core.DefaultConference()
	values["Path"] = request.URL.Path
	if viewer, signedIn := core.ViewerFrom(request.Context()); signedIn {
		values["Viewer"], values["SignedIn"] = viewer, true
		values["Admin"] = viewer.User.Admin
	}
	return values
}

// ErrorPage draws templates/errors.html for a refusal and, through
// Options.ErrorPage, for a panic.
func ErrorPage(
	response http.ResponseWriter, request *http.Request, status int,
	ref string,
) {
	if pagesErr != nil {
		http.Error(response, "Something went wrong.",
			http.StatusInternalServerError)
		return
	}
	renderPage(response, request, nil, "errors", status,
		map[string]any{"Status": status, "Ref": ref})
}

// initial is the first letter of a name, for an avatar.
func initial(name string) string {
	for _, letter := range name {
		return strings.ToUpper(string(letter))
	}
	return ""
}

func add(left, right int) int { return left + right }

// plural writes a count with its noun, as Rails' pluralize does.
func plural(count any, one, many string) string {
	text := fmt.Sprint(count)
	if text == "1" {
		return text + " " + one
	}
	return text + " " + many
}

// deref reads an optional number for a page.
func deref(value *int64) int64 {
	if value == nil {
		return 0
	}
	return *value
}

// accuracy words a GPS accuracy, or says the device gave none.
func accuracy(meters *float64) string {
	if meters == nil {
		return "Not reported"
	}
	return fmt.Sprintf("±%.2f meters", *meters)
}

// medal is a rank's marker on a board: a medal for the first three.
func medal(rank int) string {
	medals := []string{"🏆", "🥈", "🥉"}
	if rank < len(medals) {
		return medals[rank]
	}
	return fmt.Sprintf("%02d", rank+1)
}

// ordinal words a place: 1st, 2nd, 3rd, 4th.
func ordinal(place int) string {
	suffix := "th"
	if place%100 < 11 || place%100 > 13 {
		suffix = map[int]string{1: "st", 2: "nd", 3: "rd"}[place%10]
		if suffix == "" {
			suffix = "th"
		}
	}
	return fmt.Sprintf("%d%s", place, suffix)
}

// percent is how much of total done is, rounded, for a meter.
func percent(done int, total any) int {
	whole, _ := strconv.Atoi(fmt.Sprint(total))
	if whole <= 0 {
		return 0
	}
	return int(math.Round(float64(done) / float64(whole) * 100))
}
