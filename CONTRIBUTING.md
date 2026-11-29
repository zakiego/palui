# Contributing

Thanks for looking. Palui is a personal project with one maintainer, so small, focused pull requests get reviewed fastest. For anything bigger than a bug fix, open an issue first so we can agree on the approach.

## Setup

You need Go (the version in `apps/server/go.mod`), Node 24 and pnpm (the version in `package.json` `packageManager`).

```bash
pnpm install
pnpm dev:server   # Go server on :3000, data in apps/server/data
pnpm dev          # dashboard on :4890, proxies /api and /health to :3000
pnpm cli owner invite   # sign-in link for your local owner
```

To work on the dashboard without real connectors, fill a scratch database with fixture data:

```bash
cd apps/server
DATA_DIR=/tmp/palui-demo go run ./cmd/palui dev seed demo
DATA_DIR=/tmp/palui-demo go run ./cmd/palui dev serve --host 127.0.0.1 --port 3000
```

## Before you open a PR

```bash
pnpm test && pnpm typecheck && pnpm build
```

CI runs the same checks. The command runs the TypeScript workspace and then the Go gate (`gofmt`, `go vet`, `go test`, `go build`).

## Conventions

- Commits, branches, pull requests and changelog entries follow [docs/style/git.md](docs/style/git.md). In short: [Conventional Commits](https://www.conventionalcommits.org), one logical change per commit, and a change someone running Palui would notice adds one line under `## Unreleased` in `apps/site/content/docs/changelog.mdx`.
- Text follows [docs/style/writing.md](docs/style/writing.md), code follows [docs/style/code.md](docs/style/code.md), and anything visible follows [docs/style/ui.md](docs/style/ui.md). `bash scripts/check-style.sh` checks the writing rules.
- A schema change is a new numbered SQL file in `apps/server/internal/db/migrations`. Never edit one that already shipped.
- Golden files in `apps/server/testdata` are frozen. A deliberate behavior change updates the golden in the same commit.
- Use English for code, comments and docs. Copy the bot sends to the owner is casual Indonesian.
- Don't put real names, phone numbers, emails or tokens in tests, fixtures or docs. Use placeholders that are plainly made up.

`AGENTS.md` has the full set of conventions.

## Security

Found a vulnerability? Don't open an issue or a pull request. Follow [SECURITY.md](SECURITY.md).

## Code of conduct

Taking part means following the [code of conduct](CODE_OF_CONDUCT.md).

## License

By contributing, you agree your work is released under the [MIT License](LICENSE).
