# Development

## Backend (Go)

```bash
go generate ./internal/db   # sqlc: internal/db/queries → internal/db/sqlc
go test ./...
go test -tags integration ./internal/httpserver/integration   # HTTP server tests, slow
go run .
```

The tests of `internal/httpserver/integration` start a whole app per test and take about a minute, so they carry the build tag `integration` and are left out of `go test ./...`. CI runs them on demand with the *CI Go integration* workflow. Tests in other packages open stores with `sqlitetest.Open` (`internal/store/sqlite/sqlitetest`), which copies a database migrated once per test binary instead of migrating each time.

`go run .` listens on `localhost:8080`. Data and the generated `config.toml` go to `./savvy-data`, see [Data and backups](data-and-backups.md) and [Configuration](deployment.md#configuration). A plain `go build` or `go run` serves the frontend from `public/` on disk; release builds embed it, see [Build tasks](#build-tasks).

### Code shape checks

`internal/archtest` fails `go test ./...` on code that is clearly out of hand: a function over 200 lines, nesting deeper than 8, a name over 8 words, a line over 160 characters and similar. A justified exception goes in the doc comment: `//archtest:ignore funcLines <reason>`.

`mage test:audit` (or `go test -tags audit ./internal/archtest -run Audit -v`, `npm run audit`) prints everything above the softer limits, worst first. It never fails; use it as a cleanup worklist.

The frontend has the same two layers in `resources/ts/lib/code-shape` (`npm test` runs the hard one). Limits differ where the language does: a component may be 500 lines, and test titles count words. Opt out with `// archtest:ignore funcLines <reason>` above the declaration.

### Demo data

With `--seed-config <file>` (any TOML file, even empty), the first boot creates demo users, three spaces with ~12 months of data, linked spaces and open invitations:

| Email              | Password   | Server role |
|--------------------|------------|-------------|
| `admin@savvy.app`  | `password` | admin       |
| `editor@savvy.app` | `password` | user        |
| `guest@savvy.app`  | `password` | guest       |

The data covers the transaction model, not only plain expenses. Most are one payment on one account for one category; next to them are:

- an expense paid from three accounts (cash, debit and credit card), and one paid in euros with the change back in dollars, on a EUR account;
- a basket over several categories, whose lines carry **markdown notes**: product lists, a list with done and open items, a link;
- an income split between two accounts, and a transfer between currencies with a wire fee;
- a **pending shopping list** in each space (a task list in the notes of its lines, items ticked off or not yet) that moves no balance until it is confirmed.
- **reconciliation points** in the Demo space: checking, savings, cash and the euro account are pinned on the last day of each of the three previous months; the second month leaves checking 46.50 short, the other points match the ledger.
- **envelopes** in the Demo space: an emergency fund, a trip in dollars and euros, a laptop whose capped sources can never cover it (so it is always short) and closed winter tires.

Categories have subcategories: Demo splits groceries, eating out and transport into several (with transactions in them) and Pets into vet and pet food, Family Budget has two under School & kids, and Studio GmbH has some under software and travel. Demo's budgets list the subcategories of their category.

Roles differ per space, so each user sees a different view. Every space has its own emoji and color. Family Budget and Demo are in one sync group, each with a category and a tag the other lacked. Studio GmbH is outside it and has a set of categories and tags of its own (clients, retainers, VAT) instead of the presets. About a dozen transfers cross the links between the spaces, some in the last few days and some between currencies. All addresses are verified except the guest's, which shows as unverified once mail is set up.

Example `seed.toml`:

```toml
# All keys are optional; an empty file seeds with the defaults.

# Set to false to keep the file but skip seeding. Default: true.
enabled = true

# Place the data relative to this day (YYYY-MM-DD) instead of today.
date = "2026-06-05"

# Months of history in the Demo space, counted back from the date. Default: 12.
# 120 is ten years, for performance tests.
months = 12

# Extra sets of users and spaces next to the regular one. Default: 0.
# 2 adds admin1, editor1, guest1, demo1 and admin2, ... each with their own
# copy of the three spaces ("Demo 1", "Family Budget 1", ...).
copies = 0

# Write the seeded users, spaces and invitation tokens to this file.
manifest = "./savvy-data/manifest.json"
```

```bash
go run . --seed-config seed.toml
```

`enabled` (default `true`) turns seeding off without removing the flag. `date` places the data relative to that day instead of today. `months` sets how much history the Demo space gets (the other two spaces stay small). `copies` seeds that many more sets of users and spaces, so a server can be loaded with many spaces: the users are `admin1@savvy.app`, `editor1@savvy.app`, `guest1@savvy.app`, `demo1@demo.com` (same passwords), then `admin2@…`, and so on, and the spaces get the same number after their name. Each copy has its own links, sync group and invitations. `manifest` is a file the seed writes users (with whether their address is verified), spaces (emoji, color, sync group) and invitation tokens to; [Scripts](scripts.md) uses it. Unknown keys are an error. Seeding only happens on an empty database: if the server already has a user, or was seeded before, the flag does nothing, so start from a fresh data directory.

## Architecture

One Go process serves the API, the React frontend, the scheduler and workers. Server data is in `server.sqlite`, each space has its own SQLite file. Business logic uses the storage interface in `internal/store` and asks the repositories in `internal/db/repo/<area>` for rows, so it holds no SQL; SQLite code stays in `internal/store/sqlite`, and operations spanning two spaces use `store.InSpaces`. Migrations run on startup.

The HTTP layer in `internal/httpserver` is split by role: `api/<resource>` holds one thin handler package per resource (each with its own `routes.go` and `openapi.yaml`), `auth/` the sign-in, two-factor, OAuth and SSO flows, `admin/` what only server admins use (server backups, signing keys, spaces overview, users, mail, SSO providers, checks, monitoring) and `httpx/` what they share (JSON replies, request and scope helpers, `dto`, `guard`, `routing`). Handlers only adapt HTTP; the logic that scheduled jobs also need lives in the top-level `internal/` packages. A new handler package is linked in from `httpserver/modules*.go`.

`config.toml` is owned by `internal/config`, the only package that knows the file. The builder (`internal/app/builder.go`) calls `config.Init(path)`, asks for each section with `config.Of(section)`, then calls `config.Finish()`, which reports unknown keys and writes the file. A package declares its sections next to the code that uses them, and can have several. A section is a `config.Section[Table, Value]`: `Table` is the TOML struct and `Decode` turns it into the value the package works with (units, trimming, checks). When `Table` implements `Defaults()`, the defaults fill the keys the file lacks and the section is always written. Without them, it is written only when the file has it, and a table that only holds subsections is never written on its own. `config.OfOptional` is for one of several alternatives, such as `[mail.smtp]`. A `*config.Ref` gives the decoded value with `Get`. `Subscribe` is there for the rare package that must react to a change. Tests use `config.Fixed(value)`.

## Frontend

React, Vite, react-query, ShadCN/UI. Source in `resources/ts`; run from the repo root:

```bash
npm install
npm run dev     # Vite dev server
npx tsc --noEmit
npm run build   # into public/build
```

### Frontend tests

```bash
npm test                  # unit tests (Vitest, no browser)
npm run stories           # every Storybook story, as a test in Chromium (English, light theme), in Docker
npm run stories:full      # the same stories again in every other language and in the dark theme
npm run storybook         # the stories in the browser, with a language and theme switch
```

Components are tested through Storybook (`*.stories.tsx` next to the component). A story is one state of a component: loading, empty, error, read-only, a currency with 0 or 3 decimals. `npm run stories` runs each story twice, at a desktop size (1280×800, project `stories-desktop`) and a phone size (390×844, project `stories-mobile`), so a responsive break fails the same way a logic bug does. Story tags narrow that: `tags: ['mobile-only']` skips the desktop run, `tags: ['desktop-only']` (on `meta`, for a component with no responsive classes or `use-mobile` in its tree, or on a story that uses a control the phone layout lacks, like a row's "more actions" button) skips the phone run. Untagged stories run at both sizes. Tag names and the projects live in `.storybook/tags.ts` and `vitest.stories.config.ts`. A story with a `play` function also clicks and types, and asserts. Every story is checked for accessibility (axe) as well, and a violation fails it.

`stories` and `stories:full` run in Docker by default ([`scripts/stories/Dockerfile`](../scripts/stories/Dockerfile), the Playwright image with the sources copied in; see [Docker or local](scripts.md#docker-or-local)). `--local` runs them here; that needs a browser first: `npx playwright install chromium`. Other arguments go to vitest: a file, `--reporter=dot`, or `--project stories-mobile-ru` instead of the two English projects. The first Docker run builds the image; later runs only redo the layers whose files changed. CI does not use these commands: its workflow calls vitest on the runner.

#### Language and theme matrix

The language and the theme are Storybook globals (`locale`, `theme`; the toolbar switches them in `npm run storybook`), not separate stories. Do not write an `InRussian` or `InDarkTheme` story: the matrix runs every story in them.

| Run | Projects | Language, theme | Size |
| --- | --- | --- | --- |
| `npm run stories` | `stories-desktop`, `stories-mobile` | English, light | desktop, phone |
| `npm run stories:full` (`ci-frontend-stories.yaml`, manual only: "Run workflow" on the Actions tab) | the two above, plus `stories-mobile-<locale>` for every other language and `stories-desktop-dark` | each project sets its own | phone for a language (longest text, narrowest screen), desktop for dark |

`stories:full` ([`scripts/stories/main.mts`](../scripts/stories/main.mts)) runs the projects one after another, because starting a browser for every project at once hung on a CI-sized host. Extra arguments go to every vitest run, e.g. `npm run stories:full -- --reporter=dot`. The workflow does not use this loop: it takes the project list from `node scripts/stories/main.mts --list` and runs each project on its own runner, in parallel.

A project picks its globals from environment variables set in `vitest.stories.config.ts` (`STORYBOOK_LOCALE`, `STORYBOOK_THEME`), which `initialGlobals` in `.storybook/preview.tsx` reads. A story can still set `globals: { locale: 'ru' }` itself, for a check that is about Russian (number format, a Russian label), like `ApplicationInRussian` in `Layout.stories.tsx`.

In a project that is not English and light, `.storybook/matrix-checks.ts` fails a story that:

- shows a translation key (`forms:save`) or calls `t()` with a key the language lacks (English would fill it in silently),
- scrolls the page sideways (`documentElement.scrollWidth > clientWidth`; the message names the widest elements).

The language projects leave out the `play` function (it finds elements by English text); the English run covers it. The dark project runs everything, play included.

To add a language: add the folder `resources/ts/locales/<code>/` with the same files as `en`, and add the code to `SUPPORTED_LOCALES` and `LOCALE_LABELS` in `resources/ts/lib/i18n/i18n.ts`. The matrix projects come from the folder names, so there is no story and no test config to change. `lib/i18n/i18n-keys.test.ts` checks that the files match `en`.

The browser size is not taken from the project: addon-vitest resets it before each story to the story's `viewport` global, so `vitest.stories.config.ts` also sets `STORYBOOK_VIEWPORT` and the preview has a `desktop` and a `mobile` viewport option.

Coverage of the stories: `npx vitest run --config vitest.stories.config.ts --project stories-desktop --project stories-mobile --coverage.enabled --coverage.provider=v8` (needs `@vitest/coverage-v8`, not a dependency). Which files it counts is set under `coverage` in `vite.config.ts`.

- **Data.** Components read the API through the real client; a story answers it with MSW (`resources/ts/test/api-mocks.ts`: `reply`, `fail`, `hang` for a request that never ends). A request a story did not mock fails the story. Sample data is in `resources/ts/test/fixtures.ts`.
- **Forms.** Components built on the ShadCN form parts need a form around them: `decorators: [withForm({ label: 'Currency' })]` from `resources/ts/test/form-decorator.tsx`.
- **Menus and selects.** Radix hides the page behind an open menu, which axe reports. Add `parameters: { a11y: overlayA11y }` from `resources/ts/test/a11y.ts`.
- **Colour contrast is checked** (WCAG AA, axe `color-contrast`) in every run. `STORYBOOK_CONTRAST=off npm run stories` skips it (passed into the container too) while you chase another failure. Toasts take their colours from the status tokens in `components/providers/AppToaster.tsx`.
- **Status colours are tokens.** Use `text-destructive`, `text-success`, `text-warning`, `text-info` and tints like `bg-success/10` (defined per theme in `resources/ts/index.css`, checked against WCAG AA), not `text-red-600` plus a `dark:` variant. Do not dim text with `opacity-*`: use `text-muted-foreground`, or `aria-disabled` for a disabled control.
- **Language and theme.** See "Language and theme matrix" above.
- **Animations are off**, so a check never sees an element half faded in.

## Build tasks

[Mage](https://magefile.org) runs the builds from `magefile.go`, pinned in `go.mod` so nothing is installed globally. `go tool mage -l` lists the targets:

```bash
go tool mage build:release   # frontend + dist/savvy-go with the frontend embedded
go tool mage build:dev       # dist/savvy-go that serves public/ from disk
go tool mage build:embed     # release without rebuilding the frontend
go tool mage test:all        # Go (with and without the embed tag) and frontend tests
go tool mage probe:oauth     # OAuth sign-in against a running server (OAUTH_SERVER, see mcp.md)
go tool mage generate        # sqlc
go tool mage release         # everything a release ships, into dist/ (needs APP_VERSION and nfpm)
```

`build:release` honors `APP_VERSION`, `APP_ENV` (default `production`), `TARGET_GOOS` and `TARGET_GOARCH`. The target falls back to `GOOS` and `GOARCH`, but those also change how Mage itself is compiled, so cross-building from Windows or macOS needs `TARGET_*`. It copies `public/` to `internal/httpserver/ui/dist` (git-ignored) and builds with the `embed` tag; without the tag the Go build never touches the frontend, so `go test ./...` needs no frontend build.

Logo and screenshot scripts: [Scripts](scripts.md).

AI agent setup: [Agentic development](agentic-development.md).

## Workflows

In `.github/workflows`. All of them can also be started manually.

### Testing

Run on PRs and pushes to `main`, only when relevant files change.

- `ci-go`: backend tests.
- `ci-frontend`: frontend type checking, unit tests and story tests.

### Package check

`ci-packages` runs it on every push to `main` (not on tags). Run it by hand after changing anything in `deploy/`. Needs Docker, Go and Node; works the same on Linux, macOS and Windows:

```sh
go tool mage test:packages     # deb, rpm and apk
go tool mage test:deb          # one format (test:rpm, test:apk)
SKIP_FRONTEND=1 go tool mage test:packages   # reuse public/build (set the variable your shell's way on Windows)
```

It builds the Linux binary with the frontend embedded on the host, runs the `package:deb`, `package:rpm` and `package:apk` targets (a compiled Mage, so no Go is needed) in a container that has nfpm, then installs the package in a Debian (deb) or Rocky Linux (rpm) container with systemd as PID 1, or an Alpine (apk) container where the test starts the OpenRC service itself, then checks install, health endpoints, the service user, crash restart, upgrade and removal (plus purge for deb). The systemd containers are privileged, so only run it on a machine you trust. The docker commands go to the active Docker context, and the test mounts the working tree, so it needs a local daemon (`DOCKER_CONTEXT=default`, not a remote host).

### Release

Usually run on a `v*` tag push.

#### dist

Runs `mage release`: builds the Linux packages (`.deb`, `.rpm`, `.apk`), the standalone Linux and Windows binaries and `SHA256SUMS`, and publishes a GitHub release. The frontend is built once and shared by all of them. To run it locally, install [nfpm](https://nfpm.goreleaser.com) and set `APP_VERSION`.

#### pages

Separate workflow (`pages.yaml`), run when `dist` succeeds for a stable tag, or by hand. Tags with a `-` (like `v1.2.0-rc1`) are pre-releases and the repository skips them. `deploy/repo/build.sh` downloads the packages of the last 5 stable releases, builds a signed apt, dnf and apk repository and publishes it to GitHub Pages, replacing the whole site each time. A release deleted on GitHub therefore disappears from the repository on the next run. Packages are not kept anywhere else, so the releases are the source of truth. Like every `workflow_run` workflow, it runs from the default branch. The landing page is plain static files in `deploy/repo/site/` (`index.html`, `style.css`, `app.js`, `icons.svg`); only `index.html` has `@REPO@`, `@SITE_URL@` and `@VERSION@` placeholders, which `build.sh` fills in with `sed`. There is no bundler.

One-time setup:

1. Settings → Pages → Source: **GitHub Actions**.
2. Make a signing key without a passphrase: `gpg --quick-generate-key "Go Savvy <you@example.com>" ed25519 sign 3y`.
3. Add its private key (`gpg --armor --export-secret-keys <id>`) as the secret `PACKAGES_GPG_PRIVATE_KEY`.
4. For the Alpine repository, make a separate RSA key (apk cannot use gpg): `openssl genrsa -out savvy-go.rsa 4096`, and add the file's contents as the secret `PACKAGES_APK_PRIVATE_KEY`. Without it the apk repository is skipped with a warning. Keep the key safe and do not commit it.

Rotating the key means changing the secret and asking users to fetch the new public key, so set an expiry and note the date. The script needs `gh`, `gpg`, `apt-ftparchive` and `createrepo_c`, and signs with the default secret key of the keyring. The apk index is built and signed in an `alpine` container (`docker`), since the apk tools exist only there; `openssl` derives the public key `savvy-go.rsa.pub` from the private one. Releases made before the apk existed have none, and are left out of the apk repository.

#### docker

Builds and pushes the Docker Hub image. Also runs on every push to `main`.

Before pushing, it builds the amd64 image locally and scans it with [Trivy](https://trivy.dev). Fixable `CRITICAL` and `HIGH` vulnerabilities fail the job, so nothing is pushed. To report only, set `exit-code: '0'` on the scan step.

Skipped while the `DOCKER_IMAGE` variable is unset, so forks don't fail. To enable, set under Settings → Secrets and variables → Actions:

- variable `DOCKER_IMAGE`: Docker Hub repository, e.g. `chiririll/savvy-go`
- secret `DOCKERHUB_USERNAME`: Docker Hub username
- secret `DOCKERHUB_TOKEN`: Docker Hub API token
