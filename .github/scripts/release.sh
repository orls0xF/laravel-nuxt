#!/usr/bin/env bash
# Prepare a lockstep release commit and its two tags. Pushes nothing.
#
#   .github/scripts/release.sh [VERSION]    # e.g. 0.2.0, 0.3.0-beta.1; empty = next from commits
#
# Bumps nuxt/package.json, rust/Cargo.toml and both Cargo.lock files, prepends
# CHANGELOG.md and writes this release's notes to $RELEASE_NOTES (git-cliff), commits "chore(release): vX.Y.Z" and creates the
# annotated tags vX.Y.Z (the release) and go/vX.Y.Z (the Go module).
# Run by .github/workflows/release.yml; safe to run locally to try it.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"
# Without a GitHub token (a local try), git-cliff reads only git: names, no @handles.
cliff() {
  if [ -n "${GITHUB_TOKEN:-}" ]; then
    npx --yes git-cliff@2.14.2 "$@"
  else
    npx --yes git-cliff@2.14.2 --offline "$@"
  fi
}

version="${1:-}"
version="${version#v}"
if [ -z "$version" ]; then
  version="$(cliff --bumped-version)" || { echo "error: git-cliff --bumped-version failed" >&2; exit 1; }
  version="${version#v}"
fi

if ! [[ "$version" =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?$ ]]; then
  echo "error: '$version' is not X.Y.Z or X.Y.Z-pre" >&2
  exit 1
fi
tag="v$version"

if [ -n "$(git status --porcelain)" ]; then
  echo "error: working tree is not clean" >&2
  exit 1
fi
for t in "$tag" "go/$tag"; do
  if git rev-parse -q --verify "refs/tags/$t" >/dev/null; then
    echo "error: tag $t already exists" >&2
    exit 1
  fi
done

# From v2 on, Go needs the module path to end in /vN (go.mod and every import).
major="${version%%.*}"
if [ "$major" -ge 2 ] && ! grep -qx "module github.com/orls0xF/laravel-nuxt/go/v$major" go/go.mod; then
  echo "error: $tag needs 'module github.com/orls0xF/laravel-nuxt/go/v$major' in go/go.mod first" >&2
  exit 1
fi

(cd nuxt && npm version "$version" --no-git-tag-version --allow-same-version >/dev/null)
V="$version" perl -0pi -e 's/^version = "[^"]*"/version = "$ENV{V}"/m' rust/Cargo.toml
for lock in rust/Cargo.lock examples/rust/Cargo.lock; do
  V="$version" perl -0pi -e 's/(\nname = "laravel-nuxt"\nversion = )"[^"]*"/$1"$ENV{V}"/' "$lock"
done

# The release notes: this release's section, without the CHANGELOG header.
notes="${RELEASE_NOTES:-$(mktemp)}"
cliff --unreleased --tag "$tag" --strip all -o "$notes"
cliff --unreleased --tag "$tag" --prepend CHANGELOG.md

git add nuxt/package.json rust/Cargo.toml rust/Cargo.lock examples/rust/Cargo.lock CHANGELOG.md
git commit -q -m "chore(release): $tag"
git tag -a "$tag" -m "$tag"
git tag -a "go/$tag" -m "go/$tag"

echo "Prepared $tag and go/$tag on $(git rev-parse --short HEAD), notes in $notes"
if [ -n "${GITHUB_OUTPUT:-}" ]; then
  prerelease=false
  if [[ "$version" == *-* ]]; then prerelease=true; fi
  printf 'version=%s\ntag=%s\nprerelease=%s\n' "$version" "$tag" "$prerelease" >>"$GITHUB_OUTPUT"
fi
