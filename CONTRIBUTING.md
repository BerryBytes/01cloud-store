# Contributing to 01cloud-store

Thanks for helping improve `01cloud-store`. This guide keeps contributions easy to review, easy to test, and safe to ship.

## Before you start

- Check existing issues and pull requests before starting similar work.
- Open an issue first for non-trivial changes so we can align on direction.
- Read the [Code of Conduct](CODE_OF_CONDUCT.md) before participating.
- Do not use public issues for vulnerabilities. Follow [SECURITY.md](SECURITY.md).

## Ways to contribute

- Report bugs
- Propose features or API improvements
- Improve documentation
- Add tests
- Fix implementation issues in Firestore, MongoDB, or fake backends

## Reporting bugs

When opening a bug report, include:

- Clear reproduction steps
- Expected behavior and actual behavior
- Go version
- Backend in use: `firestore` or `mongo`
- Relevant environment details such as `STORE_TYPE`
- Logs, stack traces, or sample payloads when possible

## Suggesting features

Feature requests are most helpful when they include:

- The problem you are trying to solve
- The proposed API or behavior change
- Alternatives considered
- Backward-compatibility concerns

## Local development setup

1. Fork and clone the repository.
2. Install Go `1.13` or later.
3. Copy `.env.example` to `.env` and set values for your backend.
4. Install pre-commit hooks:

```bash
pip install pre-commit
pre-commit install
```

5. Run local checks:

```bash
go test ./...
pre-commit run --all-files
```

## Branch naming

Use a short, descriptive branch name with one of these prefixes:

- `feat/<short-description>`
- `fix/<short-description>`
- `docs/<short-description>`
- `chore/<short-description>`
- `refactor/<short-description>`
- `test/<short-description>`
- `hotfix/<short-description>`

## Pull request checklist

Before requesting review, make sure your pull request:

- Stays focused on one change or one closely related set of changes
- Uses clear commit messages, ideally following Conventional Commits
- Includes tests for behavior changes when practical
- Updates documentation when public behavior changes
- Passes `go test ./...`
- Passes configured pre-commit hooks
- Links the related issue, for example `Closes #123`

## Coding guidelines

- Keep exported APIs backward compatible unless the change is discussed first.
- Prefer the existing interfaces in the root `store` package.
- Follow idiomatic Go style and keep functions small and readable.
- Avoid mixing unrelated refactors into bug fixes or feature work.
- Keep secrets, credentials, and production data out of commits.

## Testing guidance

- Add or update tests when changing behavior.
- Prefer lightweight tests that can run without external services when possible.
- Use the `fake` package when it helps isolate behavior.

## Questions

If something is unclear, open a discussion or issue describing what you want to build and where you need guidance.
