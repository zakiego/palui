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

`dev serve` swaps in stand-in connectors, so nothing reaches the network. Then, in another terminal:

1. Run `pnpm dev` from the repo root for the dashboard on port 4890.
2. Run `DATA_DIR=/tmp/palui-demo go run ./cmd/palui owner invite` from `apps/server`. It prints a single-use link that expires after 15 minutes.
3. Open the link on port 4890 (`http://localhost:4890/app/invite/...`), press Continue, then "Skip for now" on the passkey step.
4. Pick a dataset from the toggle at the bottom of the page: Demo data, Worst case, Empty, One or 1,000 rows. Pick it again after you sign in, because the invite removes the fixture's passkeys.
5. Check a UI change against Worst case at 390 px and 768 px wide before you call it done.

The toggle only shows on a database a fixture filled, and never in a production build.

`PALUI_PROD_TOKEN_HASHES` is a guard for running a dev server next to production: set it to the SHA-256 hashes of your production Telegram bot tokens, and a dev server refuses a bot whose token matches.

## Docs

The docs site is `apps/site`, and its pages live in `apps/site/content/docs`.

- `pnpm --filter @palui/site dev` serves the site on port 4892.
- A new page goes in its folder's `meta.json`, or it won't show in the sidebar.
- `bash scripts/check-style.sh` checks the writing rules.
- `bash scripts/docs-screenshots.sh` remakes the dashboard screenshots in `apps/site/public/docs/screenshots` from a throwaway instance on seed data. Pages show them with `<Screenshot name="..." alt="..." />`.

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
- A PR that changes something visible shows a before and after pair in its body.

`AGENTS.md` has the full set of conventions.

## Security

Found a vulnerability? Don't open an issue or a pull request. Follow [SECURITY.md](SECURITY.md).

## Code of conduct

Taking part means following the [code of conduct](CODE_OF_CONDUCT.md).

## License

By contributing, you agree your work is released under the [MIT License](LICENSE).
