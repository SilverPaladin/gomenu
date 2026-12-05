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
  OUTPUT    Binary output path. Defaults to app.exe on Windows and app elsewhere.
  VERSION   Application version embedded in the binary. Defaults to git describe output,
            or dev outside a Git worktree.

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
    sha256sum "$output" > "${output}.sha256"
fi

printf '\nRelease build complete.\n'
printf 'Target: %s/%s\n' "$target_os" "$target_arch"
printf 'Version: %s\n' "$version"
printf 'Binary: %s\n' "$output"
if [[ -f "${output}.sha256" ]]; then
    printf 'Checksum: %s\n' "${output}.sha256"
fi
printf '\nDeploy the binary with public/, storage/, and a production .env. On the server, run: %s migrate --force\n' "$output"
