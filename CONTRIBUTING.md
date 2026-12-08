# Contributing

Thanks for helping. This repository holds three packages that are released together with one version:

| Folder | Package | Registry |
| --- | --- | --- |
| `nuxt/` | `@orls0xf/laravel-nuxt` | npm |
| `go/` | `github.com/orls0xF/laravel-nuxt/go` | Go module proxy |
| `rust/` | `laravel-nuxt` | crates.io |

`SPEC.md` is the contract between the Go and Rust packages and the Nuxt module. A behavior change usually touches both backends, and sometimes the module (the hot file it writes, the CORS it allows in `nuxt dev`).

## Development

```shell
pnpm install                      # Nuxt module
pnpm --filter @orls0xf/laravel-nuxt lint
pnpm --filter @orls0xf/laravel-nuxt test

(cd go && test -z "$(gofmt -l .)" && go vet ./... && go test -race ./...)
(cd rust && cargo fmt --check && cargo clippy --all-targets -- -D warnings && cargo test)
```

CI (`.github/workflows/ci.yml`) runs the same checks on every pull request.

## Commit messages and pull requests

The changelog and the release notes are generated from commit messages, so use [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/). The scope names the package or area:

```
feat(nuxt): read extra dev origins from an env var
fix(go): answer HEAD requests for static files
docs: explain the production build
feat(go)!: rename Config.Path to Config.Project
```

- Scopes are examples: `nuxt`, `go`, `rust`, `spec`. Leave the scope out when a change spans packages.
- `feat`, `fix`, `perf`, `refactor`, `docs` and `revert` appear in the changelog. `ci`, `test`, `style`, `build` and `chore` do not, unless marked breaking.
- Mark a breaking change with `!` after the type, or a `BREAKING CHANGE:` footer.
- Pull requests are squash-merged, so the PR title becomes the commit message: write the title in this format.

Each changelog entry credits its author (`by @user in #PR`), and each release lists its contributors.

## Releasing (maintainers)

1. Make sure `main` is green.
2. Run the **release** workflow: Actions > release > Run workflow, or

   ```shell
   gh workflow run release.yml -f version=0.2.0   # or leave version out: next version from commits
   ```

3. The workflow runs CI, bumps the version in `nuxt/package.json`, `rust/Cargo.toml` and the Cargo lock files, prepends `CHANGELOG.md`, commits `chore(release): vX.Y.Z`, tags `vX.Y.Z` and `go/vX.Y.Z`, publishes to crates.io, stages the npm version, and then creates the GitHub Release. A maintainer approves the npm version under **Staged Packages** on npmjs.com. The Go module proxy reads the `go/vX.Y.Z` tag on its own.

A version with a pre-release suffix (`0.3.0-beta.1`) goes to npm under the `next` dist-tag and is marked as a pre-release on GitHub.

To preview the next notes locally: `npx git-cliff@2.14.2 --unreleased --offline`.

Tags are never moved or deleted: the Go checksum database keeps the first commit a tag pointed to. To fix a bad release, release a new patch version.

Before `2.0.0`, the Go module path must become `github.com/orls0xF/laravel-nuxt/go/v2` (in `go/go.mod` and every import). The release script refuses `2.x` until it has.
