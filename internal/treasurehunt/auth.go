package treasurehunt

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo"
	"amadan.net/rastrillo/rastrillo/action"
	"amadan.net/rastrillo/rastrillo/background"
	"amadan.net/rastrillo/rastrillo/carlos"
	"amadan.net/rastrillo/rastrillo/db"
	"amadan.net/rastrillo/rastrillo/flash"
	"amadan.net/rastrillo/rastrillo/password"
	"amadan.net/rastrillo/rastrillo/pow"
	"amadan.net/rastrillo/rastrillo/sessions"

	"treasurehunt/internal/treasurehunt/core"
)

// logoutPage is the Rails app's sign-out URL; sign-in keeps its /login.
const logoutPage action.Path = "/logout"

var powAssets = rastrillo.NewAssets(pow.Assets())

// newSignin builds the session store and email-and-password sign-in.
// Admins create every account, so there is no sign-up.
func newSignin(
	database *db.DB, origin string, group *background.Group,
	logger *slog.Logger,
) (*sessions.Sessions, *password.Handlers, error) {
	key, err := instanceKey()
	if err != nil {
		return nil, nil, err
	}
	signins, err := sessions.New(sessions.Config{DB: database.Writer(),
		Origin: origin, SigninPath: string(core.LoginPage), Logger: logger})
	if err != nil {
		return nil, nil, err
	}
	guard, err := pow.New(pow.Config{InstanceKey: key,
		Nonces:     pow.SQLNonces(database.Writer()),
		Difficulty: 16, MinAge: 500 * time.Millisecond,
		ScriptURL: "/pow" + powAssets.Path("pow.js"),
		WorkerURL: "/pow" + powAssets.Path("pow-worker.js")})
	if err != nil {
		return nil, nil, err
	}
	group.Loop(context.Background(), 10*time.Minute, func() {
		if err := guard.Sweep(time.Now()); err != nil {
			logger.Warn("sweep spent challenges", "err", err)
		}
	})
	passwords, err := password.New(password.Config{
		Sessions: signins, Proof: guard, Logger: logger,
		Lookup:       lookupUser(database.G),
		SignedInPath: string(core.DashboardPage),
		RenderSignin: renderSignin})
	return signins, passwords, err
}

func instanceKey() (string, error) {
	key, err := carlos.InstanceKey(os.Getenv("TREASUREHUNT_INSTANCE_KEY"))
	if errors.Is(err, carlos.ErrNotOnCarlos) {
		return "treasurehunt-development-only-instance-key", nil
	}
	// ErrNoInstanceKey: on CARLOS with no key, which must not start.
	return key, err
}

// lookupUser finds who is signing in. No owner scope: a visitor signing
// in is nobody's yet.
func lookupUser(
	database *gorm.DB,
) func(context.Context, string) (int64, string, error) {
	return func(ctx context.Context, email string) (int64, string, error) {
		var user core.User
		err := database.WithContext(ctx).
			Where("email = ?", strings.ToLower(email)).First(&user).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, "", sql.ErrNoRows
		}
		return user.ID, user.PasswordHash, err
	}
}

func renderSignin(
	response http.ResponseWriter, request *http.Request,
	data password.PageData,
) {
	renderPage(response, request, nil, "login", http.StatusOK,
		map[string]any{"Content": data})
}

func (app *App) mountSignin(routes *action.Routes) {
	routes.Handle(http.MethodGet, core.LoginPage,
		http.HandlerFunc(app.loginPage), "loginPage")
	routes.Handle(http.MethodPost, core.LoginPage,
		http.HandlerFunc(app.login), "login")
	routes.Handle(http.MethodPost, logoutPage,
		http.HandlerFunc(app.logout), "logout")
}

// loginPage sends a signed-in player on to their dashboard.
func (app *App) loginPage(response http.ResponseWriter, request *http.Request) {
	if _, signedIn := core.ViewerFrom(request.Context()); signedIn {
		http.Redirect(response, request, string(core.DashboardPage),
			http.StatusSeeOther)
		return
	}
	app.passwords.SigninPage(response, request)
}

func (app *App) login(response http.ResponseWriter, request *http.Request) {
	app.passwords.Signin(
		welcomeWriter{ResponseWriter: response, request: request}, request)
}

func (app *App) logout(response http.ResponseWriter, request *http.Request) {
	flash.Set(response, request, "notice", "Logged out successfully")
	app.passwords.Signout(response, request)
}

// welcomeWriter flashes the welcome only on the redirect a successful
// sign-in answers with: a refused one renders the form again instead.
type welcomeWriter struct {
	http.ResponseWriter
	request *http.Request
}

func (writer welcomeWriter) WriteHeader(status int) {
	if status == http.StatusSeeOther {
		flash.Set(writer.ResponseWriter, writer.request, "notice",
			"Welcome back!")
	}
	writer.ResponseWriter.WriteHeader(status)
}

// viewer resolves the signed-in player for every page: the layout shows
// their name and team.
func (app *App) viewer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(
		response http.ResponseWriter, request *http.Request,
	) {
		userID, ok := sessions.UserID(request)
		if !ok {
			next.ServeHTTP(response, request)
			return
		}
		viewer, found, err := core.LoadViewer(
			app.database.G.WithContext(request.Context()), userID)
		if err != nil {
			ErrorPage(response, request, http.StatusInternalServerError, "")
			return
		}
		if found {
			request = request.WithContext(
				core.WithViewer(request.Context(), viewer))
		}
		next.ServeHTTP(response, request)
	})
}

// requireAdmin keeps the admin area to admins.
func requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(
		response http.ResponseWriter, request *http.Request,
	) {
		viewer, _ := core.ViewerFrom(request.Context())
		if !viewer.User.Admin {
			ErrorPage(response, request, http.StatusForbidden, "")
			return
		}
		next.ServeHTTP(response, request)
	})
}
