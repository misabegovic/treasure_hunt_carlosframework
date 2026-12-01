# TreasureHunt on CARLOS

A location-based treasure hunt for conferences: players walk to real places, check in with their phone's location, solve riddles, team up and race for the treasure at the end. It is a port of the Rails app [Ruby-Austria/treasure_hunt](https://github.com/Ruby-Austria/treasure_hunt) to [Rastrillo](https://rastrillo.org), the Go framework of the [CARLOS platform](https://carlosframework.com/platform/), with SQLite, drawn in the Rails app's own look (D-011). `docs/decisions.md` records what changed against Rails and why.

## Run it

You need Go 1.26 (the Makefile pins the toolchain).

```sh
go run ./cmd/treasurehunt seed rubyconf-austria   # the two Vienna hunts
ADMIN_PASSWORD=change-me go run ./cmd/treasurehunt admin you@example.com
go run ./cmd/treasurehunt -addr :8080
```

The app migrates its SQLite file (`treasurehunt.db`) at boot, and keeps treasure photos in `blobs/` beside it. Set `TREASUREHUNT_ORIGIN` when it is not served at `http://localhost:8080`: the CSRF check and the cookies go by it. Every console command takes `-db path` to work on another database.

Players get their accounts from an admin (Admin → Attendees, one at a time or in bulk); there is no sign-up. Checking in uses the phone's location, so try the game on a phone, or with your browser's location override.

## Check it

```sh
make ci             # the whole gate, as CI runs it
go test -short ./...  # while editing
```

`AGENTS.md` has the working rules, and `make ci` is the gate every change passes before it is pushed.

## Deploy on CARLOS

The app is one static Go binary. On [CARLOS](https://carlosframework.com/platform/) (or Carloku, its hosted version) the platform runs it, keeps its SQLite file replicated with Litestream, and hibernates it when idle; the binary speaks the activation contract through `rastrillo.Resolve` and `rastrillo.Serve`.

```sh
carlos auth login
carlos apps create --app treasurehunt
carlos store create --app treasurehunt        # a bucket for treasure photos
carlos env set --app treasurehunt CONFERENCE_NAME="RubyConf Austria 2026"
make release                                   # releases/treasurehunt-linux-arm64
carlos deploy --app treasurehunt ./releases/treasurehunt-linux-arm64
```

`make release` prints the exact `carlos deploy` line for the version it stamped. Then load the example and make yourself an admin with the binary's console commands on the instance (`carlos run` runs a command there; see `carlos run --help` for your platform version):

```sh
treasurehunt seed rubyconf-austria
ADMIN_PASSWORD=… treasurehunt admin you@example.com
```

- **Photos** need the bucket: the instance's disk does not outlive it, and `blobs.S3FromEnv` picks up the `CARLOS_STORE_*` variables the store delivers.
- **A custom domain** (`carlos domains attach`) needs `TREASUREHUNT_ORIGIN=https://<your domain>`.
- **The sign-in key** comes from the platform. Set `TREASUREHUNT_INSTANCE_KEY` to a long random secret to use your own.

## Host it elsewhere

The same binary runs anywhere that keeps one process up with a persistent disk. `./treasurehunt -addr :8080 -db /data/treasurehunt.db` (or `$PORT`, which hosts such as Railway set), behind a proxy for TLS, with `GET /healthz` as the health check. Set `TREASUREHUNT_ORIGIN`, `TREASUREHUNT_INSTANCE_KEY`, and the `CARLOS_STORE_*` variables for an S3-compatible bucket if you want photos to survive the disk. The `Dockerfile` builds a distroless image that keeps its database at `/data`; `railway.toml` deploys it on Railway. Rastrillo's [hosting guide](https://rastrillo.org/docs/hosting-elsewhere/) covers systemd, backups with Litestream and the rest.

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
