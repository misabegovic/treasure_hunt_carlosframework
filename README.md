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

## Benchmarks: three implementations compared

The same treasure hunt exists three times: the original [Rails app](https://github.com/Ruby-Austria/treasure_hunt) and its ports to [Laravel for Rust](https://github.com/misabegovic/treasure_hunt_laravel_rust) and to [Carlos / Rastrillo in Go](https://github.com/misabegovic/treasure_hunt_carlosframework). This section is the same in all three READMEs. It was measured on 2 December 2026, at Rails `37d632e`, Laravel for Rust `592b1f9` and Carlos `fad118e`.

### How it was measured

- **One machine:** 4 vCPUs, 16 GB RAM, Linux. The load generator ([hey](https://github.com/rakyll/hey)) shared those cores. Absolute numbers would be higher on dedicated hardware; compare the ratios.
- **Each app ran as its production setup ships it,** on its own database, seeded with the Vienna example hunts and the admin user:
  - **Rails:** Ruby 4.0.10 with YJIT and jemalloc, Thruster in front of Puma (one process, three threads, the shipped defaults), Solid Queue inside Puma, PostgreSQL 16.
  - **Laravel for Rust:** the release binary with the Inertia SSR server (Node) beside it, plus the queue worker and Reverb, PostgreSQL 16.
  - **Carlos:** the release binary, with SQLite inside the process.
- **The same screens in each app,** signed in as the admin with one adventure in progress. Each run lasted 10 s after a 2 s warm-up. Every request in every run answered 200.

### Server performance

Median latency with one client (ms) / throughput with 50 concurrent clients (requests/s):

| Screen | Rails | Laravel for Rust | Carlos |
|---|---|---|---|
| Landing | 3.4 / 325 | 2.2 / 1,733 | 0.5 / 5,957 |
| Sign-in | 2.4 / 541 | 1.8 / 2,602 | 0.3 / 18,584 |
| Dashboard | 8.1 / 136 | 2.8 / 1,281 | 1.1 / 2,538 |
| Hunt brief | 5.3 / 177 | 2.8 / 1,301 | 1.0 / 2,412 |
| Adventure | 7.7 / 168 | 3.7 / 1,003 | 0.9 / 3,019 |
| Leaderboard | 5.4 / 191 | 3.1 / 1,199 | 1.2 / 1,520 |
| Admin dashboard | 5.5 / 197 | 3.7 / 1,033 | 0.9 / 2,621 |

| With 50 concurrent clients | Rails | Laravel for Rust | Carlos |
|---|---|---|---|
| p99 latency across the screens | 120–560 ms | 52–111 ms | 15–70 ms |
| Server CPU time per request | 2.5–8.1 ms | 0.8–2.3 ms | 0.1–1.7 ms |

A successful location check is the game's main action. It took a median of 11.8 ms in Rails (a JSON answer), 5.6 ms in Laravel for Rust and 2.0 ms in Carlos (12 checks each, spaced past the 3 s anti-cheat window). Both ports redirect back afterwards, so the browser then loads the page.

### Resources and operations

| | Rails | Laravel for Rust | Carlos |
|---|---|---|---|
| Memory after load, all app processes (PSS) | 427 MB: web 178, Solid Queue 249 | 205 MB: web 53, SSR 87, queue 34, Reverb 32 | 131 MB in one process (76 MB idle) |
| Separate database server | PostgreSQL | PostgreSQL | none (a SQLite file) |
| Cold boot to the first 200 | 1.5 s | 35 ms, plus 0.2 s for the SSR server and 29 ms to migrate | 140 ms, migrations included |
| Docker image, on disk / compressed | 919 MB / 246 MB | 912 MB / 220 MB | 41 MB / 10.7 MB |
| Docker build from scratch | 70 s | 254 s | 33 s |
| Production dependencies | 101 gems, 5 importmap pins | 415 crates, 66 npm packages (257 with dev tools) | 30 Go modules |

### Frontend

Weight of a first visit with an empty cache, in kB over the network:

| | Rails | Laravel for Rust | Carlos |
|---|---|---|---|
| Landing / adventure / admin dashboard | 212 / 200 / 75 | 718 / 693 / 585 | 261 / 266 / 132 |
| JavaScript on a player screen | 57 | about 460 | 7–12 (37 on the live leaderboard) |
| CSS / fonts | 17 / 114 | 68 / 121 | 72 / 159 |
| Compressed responses | yes (Thruster) | no | the framework's files only |

Lighthouse 12, median of three runs. Each cell shows the performance score, then the Largest Contentful Paint time:

| | Rails | Laravel for Rust | Carlos |
|---|---|---|---|
| Desktop: landing / adventure | 99 / 99 · 0.74–0.77 s | 97 / 97 · 1.0 s | 100 / 100 · 0.60–0.68 s |
| Mobile, throttled: landing / adventure | 93 / 91 · 2.8 s | 69 / 69 · 4.9–5.2 s | 94 / 91 · 2.9–3.0 s |
| Accessibility · best practices | 96 · 100 | 96–100 · 100 | 96–100 · 100 |

### Codebase and tests

Lines of code counted with [scc](https://github.com/boyter/scc), without docs, generated files or vendored files:

| | Rails | Laravel for Rust | Carlos |
|---|---|---|---|
| Server code | 1.3k Ruby (app, config, lib) | 3.1k Rust | 4.6k Go |
| Views and frontend | 2.5k ERB, 0.5k JS | 4.1k TypeScript (React) | 0.9k templates, 1.2k CSS, 0.1k JS |
| Migrations | 3.7k Ruby (83 migration and schema files) | 0.2k | 0.1k |
| Tests | 4.2k lines: 419 tests + 9 system tests | 2.1k lines: 116 tests | 2.2k lines: 81 tests + perf and browser tests |
| Test suite run | 10.6 s, plus 8.9 s for the system tests | 3 s | 2.5 s |
| Full CI gate, cold / warm cache | 28 s (lint, audits, tests; no compiling), plus 15 s for the system tests | 115 s / 8 s | 156 s / 20 s (`make ci`) |
| Rebuild after a one-line change | not needed | 3.7 s debug, 40 s release | 0.4–1.5 s |

### Feature parity

The game rules are the same in all three: a 150 m GPS accuracy limit, 3 s between checks, 2-minute claim tokens, a 30-minute hint cooldown, a 50 m default unlock radius, shared team progress, and the treasure photo watermarked with the player's email. The main differences:

| | Rails | Laravel for Rust | Carlos |
|---|---|---|---|
| Frontend | Hotwire (Turbo + Stimulus), Tailwind | Inertia + React + TypeScript with SSR, Tailwind | Server-rendered templates that work without JavaScript (except sign-in's proof of work) |
| Gameplay requests | JSON endpoints | Inertia form posts, no JSON API | HTML form posts |
| Live leaderboard | No, the page refreshes | Yes, over WebSockets (Reverb) | Yes, pushed from the app process |
| Background processes | Solid Queue | Queue worker and Reverb | None |
| Destructive actions | Confirmation modals | Confirmation modals | A confirmation page each |

Both ports dropped the unused hunt price and made the estimated duration and each clue's title and riddle editable. Each port's `docs/decisions.md` lists every deliberate difference from Rails.

### Caveats and known gaps

- **Rails** runs one Puma process, the shipped default, so it uses about one core. Setting `WEB_CONCURRENCY` to the core count would raise its throughput, at the cost of memory.
- **Laravel for Rust** serves its HTML, JavaScript and CSS uncompressed: its JavaScript is 536 kB raw and 155 kB gzipped. This is most of its gap on mobile. Its image also carries all of `node_modules` (349 MB, dev tools included) and an unstripped 58 MB binary.
- **Carlos** compresses only the framework's own files. Its `app.css` (69 kB, 13 kB gzipped) and its HTML go out uncompressed, and its self-hosted fonts are served with `Cache-Control: no-cache`. On CARLOS the platform's edge may compress responses; these numbers come from the binary directly. The repository has no CI workflow yet, so `make ci` runs only locally.
- Rails' system tests broke on current Chrome: Capybara 3.40 resets the browser with a `*` origin that Chrome now rejects. `test/application_system_test_case.rb` works around it, and the timings above were taken with that fix.
- Docker build times include pulling the base images. The Rust and Go timings start from an empty build cache.

## License

MIT, as the Rails app.
