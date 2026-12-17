# Development

## Backend (Go)

```bash
go generate ./internal/db   # sqlc: internal/db/queries → internal/db/sqlc
go test ./...
go test -tags integration ./internal/httpserver/integration   # HTTP server tests, slow
go run .
```

- **Integration tests** start a whole app per test and take about a minute, so they carry the build tag `integration` and are left out of `go test ./...`. CI runs them on demand with the *CI Go integration* workflow.
- **Other tests** open stores with `sqlitetest.Open` (`internal/store/sqlite/sqlitetest`), which copies a database migrated once per test binary.
- **`go run .`** listens on `localhost:8080`. Data and the generated `config.toml` go to `./savvy-data`, see [Data and backups](data-and-backups.md) and [Configuration](deployment.md#configuration).
- A plain `go build` or `go run` serves the frontend from `public/` on disk. Release builds embed it, see [Build tasks](#build-tasks).

### Code shape checks

Two layers, in Go (`internal/archtest`) and in the frontend (`resources/ts/lib/code-shape`):

- **Hard limits** fail `go test ./...` and `npm test` on code that is clearly out of hand: a function over 200 lines, nesting deeper than 8, a name over 8 words, a line over 160 characters and similar. Limits differ where the language does: a component may be 500 lines, and test titles count words.
- **Soft limits** never fail. `mage test:audit` (or `go test -tags audit ./internal/archtest -run Audit -v`, `npm run audit`) prints everything above them, worst first, as a cleanup worklist.

Type width counts direct fields or members, not nested or inherited ones. A count above the soft limit appears in the audit; a count above the hard limit fails the code-shape test.

| Rule | Soft limit | Hard limit |
| --- | ---: | ---: |
| Go struct (`structFields`) | 12 | 18 |
| Go interface (`interfaceMembers`) | 8 | 18 |
| TypeScript interface or object type alias (`typeMembers`) | 12 | 24 |
| TypeScript class (`classMembers`) | 15 | 15 |
| Go function parameters (`params`) | 5 | 8 |
| TypeScript function parameters (`params`) | 5 | 6 |

Split types along responsibility boundaries. If a type must stay wide (for example, to match a fixed API payload), use a justified exception.

A justified exception goes in the doc comment, `//archtest:ignore funcLines <reason>`, or in the frontend above the declaration, `// archtest:ignore funcLines <reason>`.

### Demo data

With `--seed-config <file>` (any TOML file, even empty), the first boot creates demo users, three spaces with ~12 months of data, linked spaces and open invitations:

| Email              | Password   | Server role |
|--------------------|------------|-------------|
| `admin@savvy.app`  | `password` | admin       |
| `editor@savvy.app` | `password` | user        |
| `guest@savvy.app`  | `password` | guest       |

Most transactions are one payment on one account for one category. Next to them the data has:

- **Split payments**: an expense paid from three accounts (cash, debit and credit card), and one paid in euros with the change back in dollars.
- **Lines with markdown notes**: a basket over several categories with product lists, a list with done and open items, a link.
- An income split between two accounts, and a transfer between currencies with a wire fee.
- **A pending shopping list** in each space: a task list in the notes of its lines, moving no balance until confirmed.
- **Reconciliation points** (Demo): checking, savings, cash and the euro account are pinned on the last day of each of the three previous months. The second month leaves checking 46.50 short; the other points match the ledger.
- **Envelopes** (Demo): an emergency fund, a trip in dollars and euros, a laptop whose capped sources can never cover it, and closed winter tires.
- **Subcategories**: Demo splits groceries, eating out and transport (with transactions in them) and Pets into vet and pet food. Family Budget has two under School & kids, Studio GmbH some under software and travel. Demo's budgets list the subcategories of their category.

The spaces:

- Roles differ per space, so each user sees a different view. Every space has its own emoji and color.
- Family Budget and Demo are in one sync group, each with a category and a tag the other lacked. Studio GmbH is outside it, with its own categories and tags (clients, retainers, VAT) instead of the presets.
- About a dozen transfers cross the links between the spaces, some in the last few days and some between currencies.
- All addresses are verified except the guest's.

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

- `months` applies to the Demo space only; the other two stay small.
- The users of a copy are `admin1@savvy.app`, `editor1@savvy.app`, `guest1@savvy.app` and `demo1@demo.com` (same passwords), then `admin2@…`, and so on. Each copy has its own links, sync group and invitations.
- The manifest lists users (with whether their address is verified), spaces (emoji, color, sync group) and invitation tokens. [Scripts](scripts.md) uses it.
- Unknown keys are an error.
- Seeding happens only on an empty database. If the server already has a user, or was seeded before, the flag does nothing: start from a fresh data directory.

## Architecture

One Go process serves the API, the React frontend, the scheduler and workers. Migrations run on startup.

**Storage.** Server data is in `server.sqlite`; each space has its own SQLite file. Business logic holds no SQL: it uses the storage interface in `internal/store` and asks the repositories in `internal/db/repo/<area>` for rows. Handwritten dynamic SQL lives in `internal/db/filter` for transaction filters and in `internal/db/reports` for report queries. The report calculations and responses live in `internal/reports`. The SQLite store implementation lives in `internal/store/sqlite`. Operations spanning two spaces use `store.InSpaces`.

**HTTP.** `internal/httpserver` is split by role:

| Package | Holds |
|---------|-------|
| `api/<resource>` | one thin handler package per resource, each with its own `routes.go` and `openapi.yaml` |
| `auth/` | sign-in, two-factor, OAuth and SSO flows |
| `admin/` | what only server admins use: server backups, signing keys, spaces overview, users, mail, SSO providers, checks, monitoring |
| `httpx/` | what they share: JSON replies, request and scope helpers, `dto`, `guard`, `routing` |

Handlers only adapt HTTP. Logic that scheduled jobs also need lives in the top-level `internal/` packages. A new handler package is linked in from `httpserver/modules*.go`.

**Config.** `internal/config` is the only package that knows `config.toml`. The builder (`internal/app/builder.go`) calls `config.Init(path)`, asks for each section with `config.Of(section)`, then calls `config.Finish()`, which reports unknown keys and writes the file.

- A package declares its sections next to the code that uses them.
- A section is a `config.Section[Table, Value]`: `Table` is the TOML struct, and `Decode` turns it into the value the package works with (units, trimming, checks).
- When `Table` implements `Defaults()`, the defaults fill missing keys and the section is always written. Without them it is written only when the file has it. A table that only holds subsections is never written on its own.
- `config.OfOptional` is for one of several alternatives, such as `[mail.smtp]`.
- A `*config.Ref` gives the decoded value with `Get`. `Subscribe` is for the rare package that must react to a change. Tests use `config.Fixed(value)`.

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

Components are tested through Storybook (`*.stories.tsx` next to the component). A story is one state of a component: loading, empty, error, read-only, a currency with 0 or 3 decimals.

- **Two sizes.** `npm run stories` runs each story at a desktop size (1280×800, project `stories-desktop`) and a phone size (390×844, project `stories-mobile`), so a responsive break fails like a logic bug.
- **Tags** narrow that. `tags: ['mobile-only']` skips the desktop run. `tags: ['desktop-only']` skips the phone run: put it on `meta` for a component with no responsive classes or `use-mobile` in its tree, or on a story that uses a control the phone layout lacks, like a row's "more actions" button. Tag names and projects live in `.storybook/tags.ts` and `vitest.stories.config.ts`.
- **`play`.** A story with a `play` function also clicks, types and asserts.
- **Accessibility.** Every story is checked with axe, and a violation fails it. A picker’s trigger and pop-up listbox each need an accessible name; exercise the open state in a story to check the listbox.

`stories` and `stories:full` run in Docker by default ([`scripts/stories/Dockerfile`](../scripts/stories/Dockerfile), the Playwright image with the sources copied in), see [Docker or local](scripts.md#docker-or-local).

- `--local` runs them here. It needs a browser first: `npx playwright install chromium`.
- Other arguments go to vitest: a file, `--reporter=dot`, or `--project stories-mobile-ru` instead of the two English projects.
- CI does not use these commands: its workflow calls vitest on the runner.

#### Language and theme matrix

The language and the theme are Storybook globals (`locale`, `theme`; the toolbar switches them in `npm run storybook`), not separate stories. Do not write an `InRussian` or `InDarkTheme` story: the matrix runs every story in them.

| Run | Projects | Language, theme | Size |
| --- | --- | --- | --- |
| `npm run stories` | `stories-desktop`, `stories-mobile` | English, light | desktop, phone |
| `npm run stories:full` (`ci-frontend-stories.yaml`, manual only: "Run workflow" on the Actions tab) | the two above, plus `stories-mobile-<locale>` for every other language and `stories-desktop-dark` | each project sets its own | phone for a language (longest text, narrowest screen), desktop for dark |

- `stories:full` ([`scripts/stories/main.mts`](../scripts/stories/main.mts)) runs the projects one after another, because starting a browser for every project at once hung on a CI-sized host. Extra arguments go to every vitest run: `npm run stories:full -- --reporter=dot`.
- The workflow takes the project list from `node scripts/stories/main.mts --list` and runs each project on its own runner, in parallel.
- A project picks its globals from environment variables set in `vitest.stories.config.ts` (`STORYBOOK_LOCALE`, `STORYBOOK_THEME`), which `initialGlobals` in `.storybook/preview.tsx` reads.
- A story can still set `globals: { locale: 'ru' }` itself for a check that is about Russian (number format, a Russian label), like `ApplicationInRussian` in `Layout.stories.tsx`.
- The browser size is not taken from the project: addon-vitest resets it before each story to the story's `viewport` global. So `vitest.stories.config.ts` also sets `STORYBOOK_VIEWPORT`, and the preview has a `desktop` and a `mobile` viewport option.

In a project that is not English and light, `.storybook/matrix-checks.ts` fails a story that:

- shows a translation key (`forms:save`) or calls `t()` with a key the language lacks (English would fill it in silently),
- scrolls the page sideways (`documentElement.scrollWidth > clientWidth`; the message names the widest elements).

The language projects leave out the `play` function, which finds elements by English text; the English run covers it. The dark project runs everything, play included.

**Adding a language.** Add the folder `resources/ts/locales/<code>/` with the same files as `en`, and add the code to `SUPPORTED_LOCALES` and `LOCALE_LABELS` in `resources/ts/lib/i18n/i18n.ts`. The matrix projects come from the folder names, so no story or test config changes. `lib/i18n/i18n-keys.test.ts` checks that the files match `en`.

#### Writing stories

- **Data.** Components read the API through the real client; a story answers it with MSW (`resources/ts/test/api-mocks.ts`: `reply`, `fail`, `hang` for a request that never ends). A request a story did not mock fails the story. Sample data is in `resources/ts/test/fixtures.ts`.
- **Forms.** Components built on the ShadCN form parts need a form around them: `decorators: [withForm({ label: 'Currency' })]` from `resources/ts/test/form-decorator.tsx`.
- **Menus and selects.** Radix hides the page behind an open menu, which axe reports. Add `parameters: { a11y: overlayA11y }` from `resources/ts/test/a11y.ts`.
- **Colour contrast** (WCAG AA, axe `color-contrast`) is checked in every run. `STORYBOOK_CONTRAST=off npm run stories` skips it while you chase another failure. Toasts take their colours from the status tokens in `components/providers/AppToaster.tsx`.
- **Status colours are tokens.** Use `text-destructive`, `text-success`, `text-warning`, `text-info` and tints like `bg-success/10` (defined per theme in `resources/ts/index.css`), not `text-red-600` plus a `dark:` variant. Do not dim text with `opacity-*`: use `text-muted-foreground`, or `aria-disabled` for a disabled control.
- **Animations are off**, so a check never sees an element half faded in.

**Coverage.** `npx vitest run --config vitest.stories.config.ts --project stories-desktop --project stories-mobile --coverage.enabled --coverage.provider=v8` (needs `@vitest/coverage-v8`, not a dependency). Which files it counts is set under `coverage` in `vite.config.ts`.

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

`build:release`:

- honors `APP_VERSION`, `APP_ENV` (default `production`), `TARGET_GOOS` and `TARGET_GOARCH`. The target falls back to `GOOS` and `GOARCH`, but those also change how Mage itself is compiled, so cross-building from Windows or macOS needs `TARGET_*`.
- copies `public/` to `internal/httpserver/ui/dist` (git-ignored) and builds with the `embed` tag. Without the tag the Go build never touches the frontend, so `go test ./...` needs no frontend build.

See also: [Scripts](scripts.md) for logos and screenshots, [Agentic development](agentic-development.md) for AI agent setup.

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

What it does:

1. Builds the Linux binary with the frontend embedded, on the host.
2. Runs the `package:deb`, `package:rpm` and `package:apk` targets in a container that has nfpm (a compiled Mage, so no Go is needed there).
3. Installs the package in a Debian (deb) or Rocky Linux (rpm) container with systemd as PID 1, or an Alpine (apk) container where the test starts the OpenRC service itself.
4. Checks install, health endpoints, the service user, crash restart, upgrade and removal (plus purge for deb).

The systemd containers are privileged, so run it only on a machine you trust. The test mounts the working tree, so it needs a local Docker daemon (`DOCKER_CONTEXT=default`, not a remote host).

### Release

Usually run on a `v*` tag push.

#### dist

Runs `mage release`: builds the Linux packages (`.deb`, `.rpm`, `.apk`), the standalone Linux and Windows binaries and `SHA256SUMS`, and publishes a GitHub release. The frontend is built once and shared by all of them. To run it locally, install [nfpm](https://nfpm.goreleaser.com) and set `APP_VERSION`.

#### pages

Separate workflow (`pages.yaml`), run when `dist` succeeds for a stable tag, or by hand. Tags with a `-` (like `v1.2.0-rc1`) are pre-releases and are skipped. Like every `workflow_run` workflow, it runs from the default branch.

- `deploy/repo/build.sh` downloads the packages of the last 5 stable releases, builds a signed apt, dnf and apk repository and publishes it to GitHub Pages, replacing the whole site each time.
- The GitHub releases are the source of truth: packages are kept nowhere else, so a release deleted on GitHub disappears from the repository on the next run.
- The landing page is plain static files in `deploy/repo/site/` (`index.html`, `style.css`, `app.js`, `icons.svg`), with no bundler. Only `index.html` has placeholders (`@REPO@`, `@SITE_URL@`, `@VERSION@`), which `build.sh` fills in with `sed`.

One-time setup:

1. Settings → Pages → Source: **GitHub Actions**.
2. Make a signing key without a passphrase: `gpg --quick-generate-key "Go Savvy <you@example.com>" ed25519 sign 3y`.
3. Add its private key (`gpg --armor --export-secret-keys <id>`) as the secret `PACKAGES_GPG_PRIVATE_KEY`.
4. For the Alpine repository, make a separate RSA key (apk cannot use gpg): `openssl genrsa -out savvy-go.rsa 4096`, and add the file's contents as the secret `PACKAGES_APK_PRIVATE_KEY`. Without it the apk repository is skipped with a warning. Keep the key safe and do not commit it.

- Rotating the key means changing the secret and asking users to fetch the new public key, so set an expiry and note the date.
- The script needs `gh`, `gpg`, `apt-ftparchive` and `createrepo_c`, and signs with the default secret key of the keyring.
- The apk index is built and signed in an `alpine` container, since the apk tools exist only there. `openssl` derives the public key `savvy-go.rsa.pub` from the private one.
- Releases made before the apk existed are left out of the apk repository.

#### docker

Builds and pushes the Docker Hub image. Also runs on every push to `main`.

Before pushing, it builds the amd64 image locally and scans it with [Trivy](https://trivy.dev). Fixable `CRITICAL` and `HIGH` vulnerabilities fail the job, so nothing is pushed. To report only, set `exit-code: '0'` on the scan step.

Skipped while the `DOCKER_IMAGE` variable is unset, so forks don't fail. To enable, set under Settings → Secrets and variables → Actions:

- variable `DOCKER_IMAGE`: Docker Hub repository, e.g. `chiririll/savvy-go`
- secret `DOCKERHUB_USERNAME`: Docker Hub username
- secret `DOCKERHUB_TOKEN`: Docker Hub API token
