# Palui Agent

A self-hosted personal AI assistant you talk to from WhatsApp, Telegram or a web chat. Channels, models, memory and tools are connectors you add, pause and remove from one dashboard, with no restart.

Palui is built for one owner on one server. It answers you in Indonesian or English, reminds you on time, runs scheduled jobs, remembers things through a memory service, and reaches your other tools over MCP. Anyone else who messages the bot gets no reply unless you give that chat its own agent.

## Users

One technical owner, often on a phone between other things. For now only the owner can use it. Anyone else who messages the bot gets nothing.

The owner comes to:

- Chat with it on Telegram and WhatsApp, in DMs, in Indonesian or English.
- Get reminders that fire, survive restarts and deploys, and never get lost on a failed send.
- Run scheduled agent jobs ("every day at 07:00, brief me").
- See that Palui is alive, and flip a connector in seconds.

## Surfaces

- Dashboard (`apps/app`): React SPA (Vite, TanStack Router) under `/app`, built to `dist/` and embedded in the Go binary. See `docs/ui-contract.md`.
- Public site (`apps/site`): the landing page at `/` and the docs under `/docs`. See `docs/site-contract.md`.
- Server (`apps/server`): one binary, `palui serve` (HTTP, auth, `/health`, migrations, channels, turns, schedulers, outbox, connector supervisor) plus the admin CLI.
- Host bridge (`apps/host-bridge`): host-side MCP server (launchd, not Docker), an allowlist of CLI commands as tools.
- Edge (`apps/edge`): Cloudflare Worker on palui.zakiego.com, app paths to the tunnel, the rest to Pages.

## Product truth

- Every capability is a connector, and every connector can be switched on, paused or removed from one screen or one chat command, with no restart.
- One process, one SQLite file (`$DATA_DIR/palui.db`).
- Delivery is at least once. Never delete a reminder or outbox row before the channel acks.
- Inbound hooks are untrusted: mode `forward` sends the text as is (no model), mode `summarize` runs a turn with zero tools.
- Models come through CLIProxyAPI, so existing Claude and Gemini subscriptions pay for it.
- Multi-user, sign-up and billing are non-goals for v1.

## Visual authority

Linear's look: ui-sdk components (`apps/app/src/components/ui`) on the token file `apps/app/src/styles/app.css`. Linear's neutrals (`#08090a` chrome and `#0f1011` panels at night, near white by day), Inter at weights 510 and 590 with `cv01` and `ss03`, Geist Mono for machine values, `--radius: 0.5rem` (4, 6, 8, 12 px steps). One indigo, `--brand` (`#5e6ad2`). The public site follows `docs/style/ui.md`. See `docs/ui-contract.md` and `docs/site-contract.md` for the build contracts.
