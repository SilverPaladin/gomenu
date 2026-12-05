# GoMenu

GoMenu is a menu-board and product-display application built with Laravel for Go, Inertia, React, TypeScript, and Tailwind CSS.

It provides:

- A public viewer for displaying menu screens.
- An authenticated dashboard for managing screens, screen columns, collections, and collection items.
- Collection images, optional puff-count/volume metadata, font sizing, item active states, and item ordering.
- A public, unauthenticated viewer editing API used by the viewer interface.
- A legacy import command for migrating data from the original Laravel PHP SQLite application.

## Tech stack

- **Backend:** Go 1.27, Laravel for Go
- **Frontend:** Inertia v3, React 19, TypeScript, Tailwind CSS 4, Vite Plus
- **Database:** SQLite by default
- **Queues/cache/sessions:** Database-backed in local configuration; memory/sync fakes in tests

## Requirements

- Go 1.27 or newer
- Node.js `^22.18.0`, `^24.11.0`, or `>=26.0.0`
- npm
- A shell capable of running `build.sh` for release builds, such as Git Bash on Windows

No separate database server is required for the default SQLite setup.

## Initial setup

1. Install dependencies:

   ```bash
   npm ci
   go mod download
   ```

2. Create the environment file:

   ```bash
   cp .env.example .env
   ```

   On Windows Command Prompt, use:

   ```cmd
   copy .env.example .env
   ```

3. Configure `.env` for SQLite:

   ```env
   APP_NAME=GoMenu
   APP_URL=http://localhost:8000
   DATABASE_URL=sqlite:storage/database.sqlite
   ```

4. Generate an application key:

   ```bash
   go run . key:generate
   ```

5. Run migrations:

   ```bash
   go run . migrate --force
   ```

6. Optionally seed a test user:

   ```bash
   go run . db:seed
   ```

   The included seeder creates `test@example.com` with the password `password`. Use this only for local development.

## Development

Start the backend, queue worker, and Vite dev server together:

```bash
npm run dev
```

This runs three processes:

- `dev:server` — Go backend with automatic rebuilds through Air
- `dev:queue` — queue worker with automatic rebuilds through Air
- `dev:vite` — Vite frontend dev server

Open the app at the URL shown by the backend, normally:

```text
http://localhost:8000
```

If you install the Laravel CLI, you can use `laravel dev` instead of `npm run dev` to start the application, queue worker, and Vite together. Follow the [Laravel for Go installation guide](https://laravel.com/go/docs/installation#installing-the-laravel-cli) to install the CLI, then open a new terminal so the `laravel` command is available on your `PATH`.

Useful development commands:

```bash
laravel dev                    # Start backend, queue worker, and Vite through the Laravel CLI
laravel serve                  # Run only the backend server through the Laravel CLI
laravel queue:work             # Run only the queue worker through the Laravel CLI
laravel route:list             # List registered routes through the Laravel CLI
laravel version                # Show embedded application and framework versions
laravel list                   # List application commands through the Laravel CLI

go run . serve                 # Run only the backend server without the Laravel CLI
go run . queue:work            # Run only the queue worker without the Laravel CLI
go run . route:list            # List registered routes without the Laravel CLI
go run . version               # Show embedded application and framework versions without the Laravel CLI
go run . list                  # List application commands without the Laravel CLI
```

## Using the app

### Public viewer

The viewer is public and does not require login:

- `/` — viewer index
- `/?screen=<id>` — display a specific screen
- `/viewer` — same viewer interface

The viewer can create and arrange screens, columns, collections, and items through the public `/viewer/...` endpoints.

> **Security note:** the `/viewer/...` mutation routes are currently not behind authentication. Treat the viewer as a trusted local/kiosk interface and do not expose it directly to untrusted networks without adding access control or a trusted reverse proxy.

### Admin dashboard

The authenticated dashboard is available at:

```text
/dashboard
```

Register or log in first. From the dashboard, administrators can manage:

- **Screens** — named display layouts
- **Columns** — sections within a screen, optionally assigned to a collection
- **Collections** — groups of menu items with optional image, puff count, volume, and font size
- **Items** — individual menu entries with active/inactive state and custom ordering

Settings pages are available under `/settings` for profile, password, and appearance management.

## Importing legacy data

The app includes a command for importing users and menu data from the legacy Laravel PHP SQLite application:

```bash
go run . menu:import-legacy <legacy-database-path> <legacy-public-path>
```

Example:

```bash
go run . menu:import-legacy C:/laragon/www/Menu/database/database.sqlite C:/laragon/www/Menu/storage/app/public
```

Options:

```bash
--skip-images   # Import database rows without copying collection images
--images-only   # Copy collection images without importing database rows
```

The target users, screens, collections, columns, and items tables must be empty before importing database rows.

## Verification

Run the Go test suite:

```bash
go test ./...
```

Run a focused feature test:

```bash
go test ./tests/feature -run Menu
```

Run Go vet:

```bash
go vet ./...
```

Format Go code:

```bash
gofmt -w .
```

Run frontend type checking:

```bash
npm run types:check
```

Run frontend lint/format checks:

```bash
npm run check
```

Automatically fix frontend lint/format issues where possible:

```bash
npm run check:fix
```

## Building frontend assets

Build production frontend assets:

```bash
npm run build
```

Build client and SSR assets:

```bash
npm run build:ssr
```

If SSR is enabled, run the SSR server with:

```bash
npm run ssr
```

SSR is controlled by `INERTIA_SSR` in `.env` and is disabled by default.

## Release builds

Use the included build script to install locked dependencies, verify the frontend and backend, run tests, build assets, and compile a release binary:

```bash
./build.sh
```

Useful variations:

```bash
./build.sh --skip-tests
./build.sh --update-deps
GOOS=linux GOARCH=amd64 OUTPUT=dist/gomenu ./build.sh
VERSION=v1.2.0 ./build.sh
```

By default, the binary is written to `app` or `app.exe`, depending on the target operating system, with a SHA-256 checksum file alongside it. The build embeds the output of `git describe --tags --always --dirty` as the application version. Set `VERSION` explicitly when your release process uses a different version identifier.

The script also creates a deployment zip in `dist/`:

```text
dist/gomenu-<version>-<os>-<arch>.zip
dist/gomenu-<version>-<os>-<arch>.zip.sha256
```

The zip contains a top-level `gomenu-<version>-<os>-<arch>` directory with:

- The compiled binary and its checksum
- `public/` with the built frontend assets
- The empty `storage/` directory structure required by a new deployment
- `.env.example`
- `DEPLOYING.txt` with server setup commands

The bundle intentionally excludes the local `.env`, SQLite database, uploaded files, sessions, and logs, so it cannot accidentally overwrite production data or expose local secrets.

For a new deployment, extract the zip on the server, enter the extracted directory, copy `.env.example` to `.env`, configure production values, then run:

```bash
./app key:generate
./app migrate --force
./app serve
```

On Windows, use `app.exe` instead of `./app`. When upgrading an existing deployment, do not overwrite the server's production `.env` or `storage/` directory with the empty bundle structure; replace the binary and `public/` assets, then run `./app migrate --force` (or `app.exe migrate --force`).

## Running as a Windows service

Use a process manager so GoMenu starts with the server and restarts after a crash. [NSSM](https://nssm.cc/) is a convenient option and can be copied to an offline server.

### Installing NSSM

On a server with internet access, install NSSM with winget:

```powershell
winget install --id NSSM.NSSM --exact
```

Alternatively, with Chocolatey:

```powershell
choco install nssm
```

For an offline server:

1. On a machine with internet access, download the featured NSSM build from [nssm.cc/download](https://nssm.cc/download). For Windows 10, Windows 11, Windows Server 2016, and newer, use the featured `2.24-101` or newer build rather than the older 2.24 stable build.
2. Extract the zip.
3. Copy the appropriate executable, normally `win64\nssm.exe`, to the server, for example as `C:\nssm\nssm.exe`.
4. Either add `C:\nssm` to the machine `PATH`, or replace `nssm` in the commands below with `C:\nssm\nssm.exe`.

### Installing the GoMenu service

These examples assume the extracted bundle contents have been copied to `C:\apps\menu`, so `app.exe`, `public/`, `storage/`, and the production `.env` are all in that directory. Run PowerShell as Administrator:

```powershell
nssm install GoMenu C:\apps\menu\app.exe serve
nssm set GoMenu AppDirectory C:\apps\menu
nssm set GoMenu AppExit Default Restart
nssm set GoMenu AppStdout C:\apps\menu\storage\logs\service-out.log
nssm set GoMenu AppStderr C:\apps\menu\storage\logs\service-error.log
nssm set GoMenu Start SERVICE_AUTO_START
nssm start GoMenu
```

Useful service commands:

```powershell
nssm status GoMenu
nssm restart GoMenu
nssm stop GoMenu
nssm remove GoMenu confirm
```

NSSM itself is the Windows service host, so do not move or delete `nssm.exe` after installing the service. If it must move, update the service installation or reinstall the service first.

When upgrading, stop the service before replacing files because Windows locks the running executable: run `nssm stop GoMenu`, replace `app.exe` and `public/`, run `app.exe migrate --force` from `C:\gomenu`, then run `nssm start GoMenu`.

## Checking the deployed version

Before or after copying the binary to the server, verify exactly which build you are deploying:

```bash
./app version
```

On Windows, use:

```cmd
app.exe version
```

The command prints both the embedded GoMenu version and the Laravel for Go framework version:

```text
GoMenu v1.2.0 (Laravel for Go 0.1.0)
```

Once the application is running, you can check the same values through the public API:

```bash
curl http://localhost:8000/api/version
```

The response includes the embedded application version and framework version:

```json
{
  "gomenu": "v1.2.0",
  "laravel": "0.1.0"
}
```

If the binary was built outside `build.sh` and without linker version flags, the application version is `dev`.

## Project structure

```text
actions/             Domain actions for screens, collections, columns, and items
bootstrap/           Application bootstrapping and framework options
commands/            Console commands and scheduler definitions
database/            Migrations, factories, schema dumps, and seeders
events/              Application events
handlers/            HTTP handlers organized by resource
jobs/                Queued jobs
listeners/           Event listeners
models/              Database models
resources/           Frontend pages, components, styles, and views
routes/              Web, API, and broadcast channel routes
services/            Application services
support/             Shared application metadata and support code
storage/             SQLite database, framework files, logs, and uploaded files
tests/               Feature and component tests
```

## Framework documentation

This project uses Laravel for Go. Framework documentation is available at [laravel.com/go/docs](https://laravel.com/go/docs).

## License

GoMenu is open-sourced software licensed under the [MIT license](LICENSE.md).
