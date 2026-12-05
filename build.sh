#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")"

update_deps=0
run_tests=1

usage() {
    cat <<'USAGE'
Usage: ./build.sh [--update-deps] [--skip-tests]

Builds a release binary after installing dependencies, building frontend assets,
and running frontend checks, Go vet, and tests.

Options:
  --update-deps  Update npm and Go dependencies before verifying and building.
                 This modifies package-lock.json, go.mod, and go.sum.
  --skip-tests   Skip the Go test suite.

Environment:
  GOOS      Target operating system, for example windows or linux.
  GOARCH    Target architecture, for example amd64 or arm64.
  OUTPUT      Binary output path. Defaults to app.exe on Windows and app elsewhere.
  VERSION     Application version embedded in the binary. Defaults to git describe output,
              or dev outside a Git worktree.
  BUNDLE_DIR  Directory for the deployment zip. Defaults to dist.

Examples:
  ./build.sh
  GOOS=linux GOARCH=amd64 OUTPUT=dist/gomenu ./build.sh
  ./build.sh --update-deps
USAGE
}

for arg in "$@"; do
    case "$arg" in
        --update-deps)
            update_deps=1
            ;;
        --skip-tests)
            run_tests=0
            ;;
        -h|--help)
            usage
            exit 0
            ;;
        *)
            echo "Unknown option: $arg" >&2
            usage >&2
            exit 2
            ;;
    esac
done

step() {
    printf '\n==> %s\n' "$1"
}

find_tool() {
    local name="$1"
    local candidate

    if command -v "$name" >/dev/null 2>&1; then
        command -v "$name"
        return 0
    fi

    for candidate in \
        "/c/Program Files/Go/bin/${name}.exe" \
        "/c/Program Files (x86)/Go/bin/${name}.exe" \
        "/usr/local/go/bin/${name}"; do
        if [[ -x "$candidate" ]]; then
            printf '%s\n' "$candidate"
            return 0
        fi
    done

    return 1
}

create_zip() {
    local source_dir="$1"
    local zip_path="$2"
    local helper_dir
    local status

    helper_dir="$(mktemp -d)"
    cat > "$helper_dir/main.go" <<'GOZIP'
package main

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: zip source-directory target.zip")
		os.Exit(2)
	}

	output, err := os.Create(os.Args[2])
	if err != nil {
		fail(err)
	}

	writer := zip.NewWriter(output)
	walkErr := filepath.WalkDir(os.Args[1], func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(os.Args[1], path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(rel)

		if entry.IsDir() {
			header.Name += "/"
			_, err = writer.CreateHeader(header)
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}

		header.Method = zip.Deflate
		zipped, err := writer.CreateHeader(header)
		if err != nil {
			return err
		}
		input, err := os.Open(path)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(zipped, input)
		closeErr := input.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})

	closeErr := writer.Close()
	outputErr := output.Close()
	if walkErr != nil {
		fail(walkErr)
	}
	if closeErr != nil {
		fail(closeErr)
	}
	if outputErr != nil {
		fail(outputErr)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
GOZIP

    if "$GO" run "$helper_dir/main.go" "$source_dir" "$zip_path"; then
        rm -rf "$helper_dir"
    else
        status=$?
        rm -rf "$helper_dir"
        return "$status"
    fi
}

if ! GO="$(find_tool go)"; then
    echo "Could not find the Go toolchain. Install Go or add it to PATH." >&2
    exit 1
fi

if ! GOFMT="$(find_tool gofmt)"; then
    GOROOT="$("$GO" env GOROOT)"
    if [[ -x "$GOROOT/bin/gofmt.exe" ]]; then
        GOFMT="$GOROOT/bin/gofmt.exe"
    elif [[ -x "$GOROOT/bin/gofmt" ]]; then
        GOFMT="$GOROOT/bin/gofmt"
    else
        echo "Could not find gofmt." >&2
        exit 1
    fi
fi

host_os="$(env -u GOOS -u GOARCH "$GO" env GOOS)"
host_arch="$(env -u GOOS -u GOARCH "$GO" env GOARCH)"
target_os="${GOOS:-$host_os}"
target_arch="${GOARCH:-$host_arch}"
output="${OUTPUT:-app}"
version="${VERSION:-}"

if [[ -z "$version" ]]; then
    if command -v git >/dev/null 2>&1 && git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
        version="$(git describe --tags --always --dirty 2>/dev/null || true)"
    fi
    version="${version:-dev}"
fi

if [[ "$target_os" == "windows" && "$output" != *.exe ]]; then
    output="${output}.exe"
fi

if [[ "$update_deps" -eq 1 ]]; then
    step "Updating frontend dependencies"
    npm update

    step "Updating Go dependencies"
    "$GO" get -u ./...
    "$GO" mod tidy
else
    step "Installing locked frontend dependencies"
    npm ci

    step "Downloading locked Go dependencies"
    "$GO" mod download
fi

step "Checking frontend types, lint, and formatting"
npm run types:check
npm run check

step "Building frontend assets"
npm run build

step "Formatting Go code"
"$GOFMT" -w main.go actions bootstrap commands database events handlers jobs listeners models routes services support tests

step "Vetting Go code"
env -u GOOS -u GOARCH "$GO" vet ./...

if [[ "$run_tests" -eq 1 ]]; then
    step "Running Go tests"
    env -u GOOS -u GOARCH "$GO" test ./...
else
    step "Skipping Go tests"
fi

step "Building release binary for ${target_os}/${target_arch}"
mkdir -p "$(dirname "$output")"
GOOS="$target_os" GOARCH="$target_arch" "$GO" build -trimpath -ldflags "-s -w -X app/support.Version=${version}" -o "$output" .

if command -v sha256sum >/dev/null 2>&1; then
    (cd "$(dirname "$output")" && sha256sum "$(basename "$output")" > "$(basename "$output").sha256")
fi

printf 'Target: %s/%s\n' "$target_os" "$target_arch"
printf 'Version: %s\n' "$version"
printf 'Binary: %s\n' "$output"
if [[ -f "${output}.sha256" ]]; then
    printf 'Checksum: %s\n' "${output}.sha256"
fi
step "Creating deployment zip bundle"
safe_version="$(printf '%s' "$version" | tr -c 'A-Za-z0-9._-' '-')"
bundle_name="gomenu-${safe_version}-${target_os}-${target_arch}"
bundle_dir="${BUNDLE_DIR:-dist}"
bundle_zip="${bundle_dir}/${bundle_name}.zip"
binary_name="$(basename "$output")"
stage_parent="$(mktemp -d)"
stage_dir="$stage_parent/$bundle_name"

mkdir -p \
    "$stage_dir/public" \
    "$stage_dir/storage/app/private" \
    "$stage_dir/storage/app/public/collection-images" \
    "$stage_dir/storage/database" \
    "$stage_dir/storage/framework/sessions" \
    "$stage_dir/storage/logs" \
    "$bundle_dir"

cp "$output" "$stage_dir/$binary_name"
if [[ -f "${output}.sha256" ]]; then
    cp "${output}.sha256" "$stage_dir/$(basename "${output}.sha256")"
fi
cp -R public/. "$stage_dir/public/"
rm -f "$stage_dir/public/hot"
cp .env.example "$stage_dir/.env.example"

cat > "$stage_dir/DEPLOYING.txt" <<EOF
GoMenu ${version} (${target_os}/${target_arch})

This bundle contains the compiled application, built public assets, an environment
template, and the empty storage directory structure needed by a new deployment.

1. Copy .env.example to .env and configure it for production. At minimum,
   set APP_ENV=production, APP_DEBUG=false, APP_URL, and DATABASE_URL.
2. Generate an application key with: ./${binary_name} key:generate
3. Run migrations with: ./${binary_name} migrate --force
4. Start the application with: ./${binary_name} serve

The bundle intentionally does not contain your local .env, SQLite database,
uploaded files, sessions, or logs. Copy production data separately when migrating
an existing installation, and never overwrite a production database with a
development database.
EOF


if [[ "$target_os" == "windows" ]]; then
    service_binary='C:\gomenu\'"$binary_name"
    cat >> "$stage_dir/DEPLOYING.txt" <<WINDOWS_SERVICE

Windows service installation with NSSM
--------------------------------------
Install NSSM on a server with internet access using either:

  winget install --id NSSM.NSSM --exact
  choco install nssm

For an offline server, download the featured 2.24-101 or newer build from
https://nssm.cc/download on another machine, extract it, copy win64\nssm.exe to
C:\nssm\nssm.exe, and either add C:\nssm to PATH or replace nssm below with
C:\nssm\nssm.exe.

Assuming this bundle is copied to C:\gomenu, install and start the service from
an elevated PowerShell prompt with:

  nssm install GoMenu ${service_binary} serve
  nssm set GoMenu AppDirectory C:\gomenu
  nssm set GoMenu AppExit Default Restart
  nssm set GoMenu AppStdout C:\gomenu\storage\logs\service-out.log
  nssm set GoMenu AppStderr C:\gomenu\storage\logs\service-error.log
  nssm set GoMenu Start SERVICE_AUTO_START
  nssm start GoMenu

Useful service commands:

  nssm status GoMenu
  nssm restart GoMenu
  nssm stop GoMenu
  nssm remove GoMenu confirm

NSSM itself is the service host. Do not move or delete nssm.exe after
installing the service.
WINDOWS_SERVICE
fi

if create_zip "$stage_parent" "$bundle_zip"; then
    rm -rf "$stage_parent"
else
    status=$?
    rm -rf "$stage_parent"
    exit "$status"
fi

if command -v sha256sum >/dev/null 2>&1; then
    (cd "$bundle_dir" && sha256sum "$(basename "$bundle_zip")" > "$(basename "$bundle_zip").sha256")
fi

printf '\nRelease build complete.\n'
printf 'Bundle: %s\n' "$bundle_zip"
if [[ -f "${bundle_zip}.sha256" ]]; then
    printf 'Bundle checksum: %s\n' "${bundle_zip}.sha256"
fi
printf '\nExtract the zip on the server, configure .env, then follow DEPLOYING.txt.\n'
