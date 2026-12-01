# TreasureHunt on CARLOS

A location-based treasure hunt for conferences: players walk to real places, check in with their phone's location, solve riddles, team up and race for the treasure at the end. It is a port of the Rails app [Ruby-Austria/treasure_hunt](https://github.com/Ruby-Austria/treasure_hunt) to [Rastrillo](https://rastrillo.org), the Go framework of the [CARLOS platform](https://carlosframework.com/platform/), with SQLite and the Fiesta design system. `docs/decisions.md` records what changed against Rails and why.

## Run it

You need Go 1.26 (the Makefile pins the toolchain).

```sh
go run ./cmd/treasurehunt -addr :8080
```

The app migrates its SQLite file (`treasurehunt.db`) at boot. Set `TREASUREHUNT_ORIGIN=http://localhost:8080` when it is not served at its default origin; the CSRF check and the cookies go by it.

## Check it

```sh
make ci             # the whole gate, as CI runs it
go test -short ./...  # while editing
```

`AGENTS.md` has the working rules, and `make ci` is the gate every change passes before it is pushed.

## Branding

Every conference detail comes from `CONFERENCE_*` environment variables: `NAME`, `SHORT_NAME`, `CITY`, `DATES`, `THEME_COLOR`, `WEBSITE_URL` and `CONTACT_EMAIL`. The defaults are RubyConf Austria 2026's.

## Browser drive

`internal/treasurehunt/browser_test.go` walks the app in a real Chromium. It fails on any console error, failed request, or JS value shown on the page:

```sh
go test -tags browser ./...
```

It finds Chromium on PATH, through `RASTRILLO_CHROME`, or in a Playwright cache. **A skip is not a pass:** with no browser it fails. Set `RASTRILLO_BROWSER_OPTIONAL=1` to skip it on purpose. `make ci` does not run it.

## License

MIT, as the Rails app.
