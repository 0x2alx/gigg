# Developing gigg

Everything below runs with Podman (Docker works the same way: replace `podman` with `docker`). With
Go 1.27 and Node.js 24 installed locally, you can also run the Go and web steps directly.

## Checks and tests

```sh
# gofmt, go vet, the "server never runs commands or calls out" guard, the Go tests
podman run --rm -v "$PWD":/src:ro -v gigg-gomod:/go/pkg/mod -w /src docker.io/library/golang:1.27-alpine sh dev/check.sh
# the web UI: type check, build, unit tests
podman run --rm -v "$PWD":/w -w /w/web docker.io/library/node:24-alpine sh -c "npm ci && npx tsc -b && npx vite build && npx vitest run"
```

CI (`.github/workflows/check.yml`) runs these two, in the same pinned images.

The Go tests above run on SQLite. `dev/check-pg.sh` runs the store and api tests against PostgreSQL,
which catches dialect bugs SQLite lets through (an empty `IN ()`, a text compared with a number), and
compares the migrated PostgreSQL schema with SQLite's (`TestPGSchemaParity`: a column, default or index
missing from one migration tree).
Give it a throwaway server on its own network:

```sh
podman network create gigg-pg
podman run -d --rm --name gigg-pg --network gigg-pg --network-alias pg --tmpfs /var/lib/postgresql \
  -e POSTGRES_USER=gigg -e POSTGRES_PASSWORD=gigg-test -e POSTGRES_DB=gigg docker.io/library/postgres:18-alpine
podman run --rm --network gigg-pg -v "$PWD":/src:ro -v gigg-gomod:/go/pkg/mod -w /src \
  -e GIGG_TEST_DATABASE_URL='postgres://gigg:gigg-test@pg:5432/gigg?sslmode=disable' \
  docker.io/library/golang:1.27-alpine sh dev/check-pg.sh
podman rm -f gigg-pg
```

It waits for the server to answer, and each test makes its own schema, so one server serves any
number of runs.

The rest is for when the source is mounted read-only into the container (with a writable tree, plain
`gofmt -w` and `go mod tidy` do the same): `dev/fmt.sh <out-dir>` gofmts a copy of the tree and
writes only the changed files to `<out-dir>`; `dev/tidy.sh <out-dir> [module@version ...]` runs
`go get` and `go mod tidy` on a copy and writes `go.mod` and `go.sum` there; `make sync DEST=<dir>`
puts a clean copy of the source (no `.git`, local dependencies or build output) in `<dir>`, for a
container to mount. `dev/secret-scan.sh` checks staged changes for
anything that looks like a secret (it prints file, line and length only); run it before committing.

## One-command test loop

`dev/compose.test.yml` runs the sequence of the next three sections (build, bootstrap on a fresh
volume, the server, the end-to-end test, UI scenarios) with one command each:

```sh
podman compose -f dev/compose.test.yml -p gigg-test run --build --rm e2e
podman compose -f dev/compose.test.yml -p gigg-test --profile ui run --build --rm --no-deps ui   # optional
podman compose -f dev/compose.test.yml -p gigg-test down -v
```

`run e2e` builds the image, makes the network and volumes, runs the bootstrap, starts the server and
runs `dev/e2e.sh`; its exit code is the test's (nonzero when a check fails). `run --no-deps ui` runs
UI scenarios against that same instance; pick them with `-e`, in order:

```sh
podman compose -f dev/compose.test.yml -p gigg-test --profile ui run --rm --no-deps -e GIGG_SCENARIOS="smoke cards" ui
```

Without `--no-deps`, `run ui` starts a fresh instance of its own and skips the e2e test (for
scenarios that make their own data, such as `viewer`). The server's log: `logs server`, before the
`down`.

Always finish with `down -v` (add `--profile ui` if you ran `ui`), also after a failure: it removes
the containers, the network and the data and scratch volumes, so the next run starts fresh. A second
`run e2e` without it fails at the bootstrap (its users already exist).

The loop uses `run` rather than `up --abort-on-container-exit`: with Podman's Docker API, compose may
never see the test container exit and waits forever. And `run` starts a service's own dependencies
without waiting for their health check, so `e2e.sh` and the `ui` service wait for the server
themselves (up to 30 seconds).

Each project name (`-p`) gets its own image tag (`localhost/gigg:<name>`), network and volumes, so
two loops with different names can run side by side. The scratch volume (the admin's password and
the runner key) is made fresh on every run; nothing is written to the source tree.

Settings come from the environment or from a file passed with `--env-file`; relative paths are
relative to `dev/`:

| Variable | Default | |
|---|---|---|
| `GIGG_TLS_CERT` | `../scratch/tls.crt` | certificate for the name `gigg-dev` |
| `GIGG_TLS_KEY` | `../scratch/tls.key` | its key, readable by UID 65532 |
| `GIGG_DEV_CA` | `../scratch/ca` | directory with the CA's `root.crt` |
| `GIGG_SHOT_OUT` | `../out/shots` | where the scenarios write (one folder per scenario) |
| `GIGG_SCENARIOS` | `smoke` | UI scenarios to run, in order (names in `dev/shot/scenarios/`) |

A missing certificate, key or CA directory stops the run: Docker refuses it, Podman creates an empty
directory in its place and fails to mount it ("not a directory"; remove that directory). The
scenarios that want a fresh `e2e.sh` instance because they add gigs (`cards`, `batch`, `mobile`,
`pass-extra`, `pass-metrics`, `topbar`, `accents`) take at most one per loop, as the last name in `GIGG_SCENARIOS`.

## A dev instance

The same steps by hand, for an instance you keep running and poke at:

```sh
podman build -t localhost/gigg:dev .
podman network create gigg-dev
podman volume create gigg-devdata
mkdir -p scratch && echo 'gigg-dev-password' > scratch/pw
podman run --rm -v gigg-devdata:/data -v "$PWD/scratch":/s -v "$PWD/dev/e2e":/b:ro localhost/gigg:dev admin batch /b/bootstrap.txt
podman run -d --name gigg-dev --network gigg-dev \
  -e GIGG_LISTEN=:8443 -e GIGG_TLS_CERT=/run/gigg/tls.crt -e GIGG_TLS_KEY=/run/gigg/tls.key \
  -e GIGG_LISTEN_INTERNAL=:8080 -e GIGG_PUBLIC_URL=https://gigg-dev:8443 -e GIGG_ALLOWED_HOSTS=gigg \
  -v "$PWD/scratch/tls.crt":/run/gigg/tls.crt:ro -v "$PWD/scratch/tls.key":/run/gigg/tls.key:ro \
  -v gigg-devdata:/data --read-only --tmpfs /tmp --cap-drop ALL --security-opt no-new-privileges \
  --health-cmd '["/gigg","healthcheck"]' localhost/gigg:dev
```

`dev/e2e/bootstrap.txt` creates an admin (`ada`, password from `scratch/pw`) and an agent (`scout`) with
a runner key (written to `scratch/scout.token`). The main listener needs a certificate for the name
`gigg-dev`, signed by a CA whose root is in `scratch/ca/root.crt` (any local CA works, for example
mkcert). Without TLS, drop `GIGG_TLS_CERT` and `GIGG_TLS_KEY` and use an `http://` `GIGG_PUBLIC_URL`;
`dev/e2e.sh` and `dev/probe.sh` expect HTTPS on `gigg-dev:8443`, though.

The image runs as UID 65532: with rootless Podman, make `scratch/` writable for it (for example
`podman unshare chown -R 65532 scratch`), so `admin batch` can write the key file, and the TLS key
readable.

The image is `scratch`: there is no shell, so health checks must use the exec form
(`["/gigg","healthcheck"]`).

## End-to-end API test

From a client container on the same network (it needs the dev CA and the bootstrap's files):

```sh
podman build -t localhost/gigg-client dev/client
podman run --rm --user 65532 --network gigg-dev -v "$PWD/scratch":/s:ro -v "$PWD/scratch/ca":/ca:ro \
  -v "$PWD/dev/e2e.sh":/e2e.sh:ro localhost/gigg-client sh /e2e.sh
```

It needs a fresh data volume (it expects the first gig to be `GIG-1`): rerun the bootstrap on a new
volume before each run. It waits up to 30 seconds for the server, and exits nonzero when a check fails. `--user 65532`: the key file the bootstrap wrote is readable only by the
image's user. `dev/probe.sh` checks the
listeners the same way (TLS, headers, host checks).

## UI scenarios and screenshots

`dev/shot/run.js` drives Chromium through a JSON scenario (log in, click, type, wait, check values,
take screenshots) and fails on page errors and CSP violations. Build its image from
`dev/shot/Containerfile` and run a scenario against the dev instance:

```sh
podman build -t localhost/ui-shot dev/shot
podman run --rm --network gigg-dev -v "$PWD/dev/shot":/shot:ro -v "$PWD/out":/out localhost/ui-shot \
  node /shot/run.js /shot/scenarios/batch.json /out/shots/batch
```

`topbar.json` checks that the page scrolls up behind the transparent app bar (board at both widths, a sticky bar stopping just under it). `accents.json` checks a theme's calm accents (tabs, column heads, Needs review amber, panel headers, board at both widths), the server dropping an invalid value, the switch back to full on a built-in theme, and the editor's Accents control. `phone-fit.json` checks things that must fit, at 1440 and 390 px: the 24-hour time box shows its whole *HH:MM* hint, the panel's date and time pairs stay on one line, the phone's column tabs don't cut a name, the errand form's time zone box and repeat dropdowns take the standard field width, and the card's Needs answer badge is amber; it adds one gig and deletes it at the end. `controls.json` checks the filter menus (a click anywhere on a Where or More filters row ticks it, with real mouse input), the waiting amber, the form control widths (theme editor and profile, desktop and phone) and the theme editor's preview under full and calm accents; it needs more than one workspace, so run it after `where`. `epic-strip.json` checks an epic's gigs on the board: the strip above adjacent cards, none for a card dragged away or in a sorted column, a new subgig and a move from the card's menu landing with their epic, in columns, rows and at phone width in both built-in themes; it makes a project of its own and deletes it at the end. `smoke.json` is the quick check (sign in, the board, a gig's panel, phone width; it needs one gig,
which `dev/e2e.sh` leaves behind). `cards.json` checks the cards (the key in the top right corner, the gear and a done card's
archive button always shown at the foot's start and level with its row within 1 px, a recurring card's badge and tint) at both widths in both built-in themes, and the **More filters** panel on the board and the table (it fits the window, the always-run filter works and is counted); run it on a fresh `e2e.sh` instance, since it adds gigs. `batch.json` (desktop) and `mobile.json` (phone width) are the
longer regression scenarios (the gig panel, collapsed columns, live updates, the pages at phone width); they pass against the
current UI, on a fresh `e2e.sh` instance since they add gigs. `pass-extra.json` is the combined visual pass: it seeds workspaces, schedules, templates and an errand, then shoots the board
(bolt pill, robot badge and its tooltip), the Where panel and shortcut row, the Schedules and Templates action rows, the Import JSON
and Make shared dialogs and the errand panel, at 1440 and 390 px in both built-in themes, and logs button sizes and
overflow checks (read `log.json`). `pass-shared.json` makes one schedule shared and shoots its three-button action row at phone width (run it after `pass-extra`). `pass-metrics.json` takes tall shots of the Metrics page in the same four combinations. Run both
on a fresh `e2e.sh` instance (the metrics shots want its run); the pages load with `domcontentloaded`, since several workspaces keep
their event streams open. `viewer.json` checks the attachment viewer: stepping by buttons, keys and swipe
across images and text files, wheel and pinch zoom, drag pan, double-click and double tap, fullscreen and
the Esc order, and stepping through a description's images, at 1440 and 390 px; it creates its own gig, so
it runs on any instance. `deps-crossws.json` checks a dependency across workspaces: the admin sees
both gigs in the panel, then a member of one workspace only sees the blocked card's badge and the
panel's "a gig you can't see" entry (no key, title or button), at 1440 and 390 px; it adds a
workspace, gigs and a user, so run it on its own fresh instance (`run ui` without `--no-deps`). Besides clicks and keys, a scenario can send real mouse input (`"mouse"`: move,
down, up, click, dblclick, wheel) and multi-finger touch (`"touch"`: start, move, end); see the top of
`run.js`. The
documentation's screenshots come from a demo instance; see `dev/demo/README.md`.
