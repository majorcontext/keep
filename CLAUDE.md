# Keep

API-level policy engine for AI agents.

## Commits

Use [Conventional Commits](https://www.conventionalcommits.org/) format:

```
type(scope): description
```

Types: `feat`, `fix`, `refactor`, `test`, `docs`, `chore`, `ci`, `build`, `perf`

Scope is optional but encouraged. Use the package or component name (e.g., `engine`, `relay`, `gateway`, `cli`, `cel`).

Examples:
- `feat(engine): add CEL expression compilation`
- `fix(relay): handle upstream disconnect during tool call`
- `docs: update PRD with Go API surface`
- `test(engine): add fixtures for redact evaluation`

## Build & Test

```bash
make build          # Build all packages
make test-unit      # Unit tests with race detector
make lint           # golangci-lint
make fix            # Auto-fix lint/format issues
```

Run a single test:
```bash
make test-unit ARGS='-run TestName'
make test-unit ARGS='-run TestName ./internal/engine'
```

## Code Style

- Follow standard Go conventions and `go fmt`
- Error messages should be actionable -- tell users exactly what to do
- Documentation must match actual behavior

See [CONTRIBUTING.md](CONTRIBUTING.md) for architecture, testing, and development details.

## Releases

1. Merge a pull request that adds the `CHANGELOG.md` entry for the version to `main`.
2. Run the **Release** workflow on `main`: `gh workflow run release.yml --ref main -f version=vX.Y.Z`.

The workflow accepts `vMAJOR.MINOR.PATCH` only, creates the tag on the `main` commit it runs from, and publishes the GitHub release and the Homebrew formula. Do not push `v*` tags by hand; a pushed tag does not start a release.

If a release fails after the tag exists, re-run the failed workflow run. A re-run uses the same commit, so it continues with the existing tag. A new run fails once `main` has moved past the tagged commit. A re-run replaces the archives of a published release, so do not re-run a release that succeeded.

## Superpowers Overrides

- Save specs and plans to `docs/plans/` (not `docs/superpowers/`)
