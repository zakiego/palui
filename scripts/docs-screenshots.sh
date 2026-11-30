#!/usr/bin/env bash
# Remake the dashboard screenshots the docs pages embed, in light and dark.
#
# It builds the dashboard and the server, boots a throwaway instance in a new
# temp dir (its own data dir, a random free port, a fresh MASTER_KEY), fills
# it with fixture data (`palui dev seed`), runs it with stand-in connectors
# (`palui dev serve`: no tokens, no network), signs in through a one-time owner
# invite in an agent-browser session and captures each page. Output goes to
# apps/site/public/docs/screenshots/<name>-light.png and <name>-dark.png.
#
# It never touches apps/server/data, the caller's config, a connected WhatsApp
# or a live hostname: a guard refuses any data dir outside its temp dir, any
# APP_URL that isn't http://localhost:<port>, and the reserved ports. Everything
# it starts is stopped and the temp dir removed on exit, failure included.
#
# Dates and relative times in the shots move with the clock, so the files change
# on every run. It isn't a CI check.
#
#   bash scripts/docs-screenshots.sh              # build, boot, capture
#   bash scripts/docs-screenshots.sh --self-test  # check the guard only
#
#   SHOTS_DIST=<dir>   reuse a built dashboard instead of running vite build
#   SHOTS_SCALE=<n>    device scale factor (default 2); lower it if the
#                      folder gets too big
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
OUT="$ROOT/apps/site/public/docs/screenshots"
# One session per run, so two runs in different worktrees don't share a browser.
SESSION=palui-docs-shots-$$
RESERVED_PORTS="3000 4802 4890 4892"
TMP_PATTERN='^palui-docs-shots\.[A-Za-z0-9]{6}$'
WIDTH=1280
HEIGHT=800
SCALE=${SHOTS_SCALE:-2}

TMP=""
SERVER_PID=""
BROWSER_OPEN=""

die() {
  echo "docs-screenshots: $*" >&2
  exit 1
}

is_reserved() {
  local p
  for p in $RESERVED_PORTS; do
    [[ "$1" == "$p" ]] && return 0
  done
  return 1
}

# guard refuses to go on unless every setting points at the throwaway instance.
# Before the server starts the port must be free; after, only our server may
# listen on it.
guard() {
  [[ -n "$TMP" && -d "$TMP" ]] || die "guard: no temp dir"
  [[ "$(basename "$TMP")" =~ $TMP_PATTERN ]] || die "guard: temp dir $TMP isn't one this script made"
  case "$DATA_DIR" in
    "$TMP"/*) ;;
    *) die "guard: DATA_DIR $DATA_DIR is outside $TMP" ;;
  esac
  [[ "$APP_URL" =~ ^http://localhost:[0-9]+$ ]] || die "guard: APP_URL $APP_URL isn't http://localhost:<port>"
  [[ "${APP_URL##*:}" == "$PORT" ]] || die "guard: APP_URL $APP_URL doesn't use port $PORT"
  is_reserved "$PORT" && die "guard: port $PORT is reserved"
  local listeners
  listeners=$(lsof -t -iTCP:"$PORT" -sTCP:LISTEN 2>/dev/null || true)
  if [[ -z "$SERVER_PID" ]]; then
    [[ -z "$listeners" ]] || die "guard: port $PORT is already in use"
  else
    [[ -z "$listeners" || "$listeners" == "$SERVER_PID" ]] || die "guard: something else listens on port $PORT"
  fi
}

self_test() {
  local base port failed=0
  base=$(mktemp -d "${TMPDIR:-/tmp}/palui-docs-shots.XXXXXX")
  port=$(free_port)
  expect_refused() {
    local label=$1
    shift
    if (
      TMP=$base DATA_DIR=$base/data APP_URL=http://localhost:$port PORT=$port SERVER_PID=""
      eval "$*"
      guard
    ) 2>/dev/null; then
      echo "guard: accepted $label" >&2
      failed=1
    fi
  }
  expect_refused "DATA_DIR=apps/server/data" 'DATA_DIR=$ROOT/apps/server/data'
  expect_refused "DATA_DIR outside the temp dir" 'DATA_DIR=${TMPDIR:-/tmp}/palui-other/data'
  expect_refused "APP_URL=https://palui.example.com" 'APP_URL=https://palui.example.com'
  expect_refused "APP_URL=http://127.0.0.1:4802" 'APP_URL=http://127.0.0.1:4802; PORT=4802'
  local p
  for p in $RESERVED_PORTS; do
    expect_refused "port $p" "APP_URL=http://localhost:$p; PORT=$p"
  done
  expect_refused "a temp dir this script didn't make" 'TMP=$(dirname "$base")'
  if ! (TMP=$base DATA_DIR=$base/data APP_URL=http://localhost:$port PORT=$port SERVER_PID="" guard); then
    echo "guard: refused good settings" >&2
    failed=1
  fi
  rm -rf "$base"
  [[ $failed == 0 ]] || exit 1
  echo "guard: ok"
}

free_port() {
  local p
  while :; do
    p=$(python3 -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1]); s.close()')
    is_reserved "$p" || break
  done
  echo "$p"
}

cleanup() {
  local code=$?
  set +e
  if [[ -n "$BROWSER_OPEN" ]]; then
    ab close >/dev/null 2>&1
    # The per-run session name would otherwise leave a lock and target file behind.
    rm -f "$HOME/.agent-browser/$SESSION.lock" "$HOME/.agent-browser/$SESSION.target"
  fi
  if [[ -n "$SERVER_PID" ]]; then
    pkill -TERM -P "$SERVER_PID" 2>/dev/null
    kill -TERM "$SERVER_PID" 2>/dev/null
    for _ in 1 2 3 4 5 6 7 8 9 10; do
      kill -0 "$SERVER_PID" 2>/dev/null || break
      sleep 0.5
    done
    kill -KILL "$SERVER_PID" 2>/dev/null
    if [[ -n "$(lsof -t -iTCP:"$PORT" -sTCP:LISTEN 2>/dev/null)" ]]; then
      echo "docs-screenshots: port $PORT still has a listener" >&2
      code=1
    fi
  fi
  if [[ -n "$TMP" && "$(basename "$TMP")" =~ $TMP_PATTERN ]]; then
    if [[ $code != 0 && -f "$TMP/serve.log" ]]; then
      echo "--- last lines of the server log ---" >&2
      tail -20 "$TMP/serve.log" >&2
    fi
    rm -rf "$TMP"
  fi
  exit "$code"
}

if [[ "${1:-}" == "--self-test" ]]; then
  self_test
  exit 0
fi
[[ $# == 0 ]] || die "usage: bash scripts/docs-screenshots.sh [--self-test]"

for tool in go pnpm agent-browser curl python3 openssl lsof; do
  command -v "$tool" >/dev/null 2>&1 || die "$tool is required but isn't on PATH"
done

unset DATA_DIR APP_URL MASTER_KEY NODE_ENV HOST PORT PALUI_WEB_DIR PALUI_NO_RUNTIME PALUI_PROD_TOKEN_HASHES
# The browser CLI reads AGENT_BROWSER_* (a profile, auto-connect, saved state)
# from the caller too, so none of those may reach it.
for name in $(compgen -e | grep '^AGENT_BROWSER_' || true); do
  unset "$name"
done

# A signal exits non-zero, and the EXIT trap then cleans up once.
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM
trap cleanup EXIT

TMP=$(mktemp -d "${TMPDIR:-/tmp}/palui-docs-shots.XXXXXX")
PORT=$(free_port)
export DATA_DIR="$TMP/data"
export APP_URL="http://localhost:$PORT"
MASTER_KEY=$(openssl rand -base64 32)
export MASTER_KEY
# An empty config file in place of ~/.agent-browser/config.json, so the
# caller's browser profile is never used.
echo '{}' >"$TMP/agent-browser.json"
guard

palui() {
  guard
  "$TMP/palui" "$@"
}

ab() {
  agent-browser --session "$SESSION" --config "$TMP/agent-browser.json" --no-auto-connect "$@"
}

# --- build -------------------------------------------------------------------

if [[ -n "${SHOTS_DIST:-}" ]]; then
  [[ -f "$SHOTS_DIST/index.html" ]] || die "SHOTS_DIST $SHOTS_DIST has no index.html"
  DIST=$SHOTS_DIST
else
  echo "building the dashboard"
  (cd "$ROOT" && pnpm --filter @palui/app exec vite build --outDir "$TMP/dist" --emptyOutDir >"$TMP/vite.log" 2>&1) ||
    { tail -20 "$TMP/vite.log" >&2; die "vite build failed"; }
  DIST="$TMP/dist"
fi

echo "building the server"
(cd "$ROOT/apps/server" && go build -o "$TMP/palui" ./cmd/palui)

# --- boot ----------------------------------------------------------------------

palui dev seed demo >/dev/null
guard
"$TMP/palui" dev serve --host 127.0.0.1 --port "$PORT" --data-dir "$DATA_DIR" --app-url "$APP_URL" --web-dir "$DIST" >"$TMP/serve.log" 2>&1 &
SERVER_PID=$!

for _ in $(seq 60); do
  if [[ "$(curl -s -o /dev/null -w '%{http_code}' "http://127.0.0.1:$PORT/health" || true)" == 200 ]]; then
    break
  fi
  kill -0 "$SERVER_PID" 2>/dev/null || die "the server exited during start"
  sleep 0.5
done
[[ "$(curl -s -o /dev/null -w '%{http_code}' "http://127.0.0.1:$PORT/health" || true)" == 200 ]] || die "/health didn't answer 200 in 30 s"
echo "server up on $APP_URL"

# --- sign in -----------------------------------------------------------------

INVITE=$(HOST=127.0.0.1 PORT=$PORT palui owner invite | grep -Eo 'http://localhost:[0-9]+/app/invite/[A-Za-z0-9_-]+' | head -1)
[[ -n "$INVITE" ]] || die "owner invite printed no link"

BROWSER_OPEN=1
ab set viewport "$WIDTH" "$HEIGHT" "$SCALE" >/dev/null
ab open "$INVITE" >/dev/null
ab wait --text "Claim Palui" >/dev/null
ab find role button click --name "Continue" >/dev/null
ab wait --text "Skip for now" >/dev/null
ab find text "Skip for now" click >/dev/null
ab wait --text "Get Palui running" >/dev/null

# set_fixture swaps the dataset from the page, so the same-origin check passes.
set_fixture() {
  local status
  status=$(ab eval "fetch('/api/rpc/setFixture', { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ name: '$1' }) }).then((r) => r.status)")
  [[ "$status" =~ ^2[0-9][0-9]$ ]] || die "setFixture $1 answered $status"
}

# load is a full page load. Keep these to one per fixture: each opens an SSE
# stream, and after about six the next navigation stalls.
load() {
  ab open "$APP_URL$1" >/dev/null
  ab wait --text "$2" >/dev/null
}

# go moves inside the app without a page load.
go() {
  ab pushstate "$1" >/dev/null
  ab wait --text "$2" >/dev/null
  ab eval "window.scrollTo(0, 0)" >/dev/null
}

click_text() {
  ab find text "$1" click >/dev/null
  ab wait --text "$2" >/dev/null
}

# scroll_to puts the leaf element in <main> with exactly this text near the top.
scroll_to() {
  local found
  found=$(ab eval "(() => { const e = [...document.querySelectorAll('main *')].find((x) => x.childElementCount === 0 && x.textContent.trim() === '$1'); if (!e) return false; e.scrollIntoView({ block: 'start' }); window.scrollBy(0, -80); return true })()")
  [[ "$found" == true ]] || die "no element with the text \"$1\""
}

click_button() {
  local found
  found=$(ab eval "(() => { const b = [...document.querySelectorAll('main button')].find((x) => x.textContent.trim() === '$1'); if (!b) return false; b.scrollIntoView({ block: 'center' }); b.click(); return true })()")
  [[ "$found" == true ]] || die "no button \"$1\""
  ab wait --text "$2" >/dev/null
}

set_theme() {
  ab eval "(() => { localStorage.setItem('palui.theme', '$1'); window.dispatchEvent(new StorageEvent('storage', { key: 'palui.theme', newValue: '$1', storageArea: localStorage })); return true })()" >/dev/null
  ab wait --fn "document.documentElement.classList.contains('$1')" >/dev/null
  ab wait 400 >/dev/null
  [[ "$(ab eval "document.documentElement.classList.contains('$1')")" == true ]] || die "the theme didn't switch to $1"
}

# privacy fails the run on anything that looks like a real name, path or
# address, in the page text and in input values. WhatsApp ids (<number>@s.whatsapp.net, @g.us) aren't emails.
privacy() {
  local text bad
  text=$(ab get text body)
  # Text of the page leaves out what sits inside form fields, like a base URL.
  text+=$'\n'$(ab eval "[...document.querySelectorAll('input,textarea')].map((e) => e.value).join('\n')")
  if grep -Eiq 'zakiego|vorneo|/Users/|/home/' <<<"$text"; then
    die "$1: the page shows a private-looking value: $(grep -Eio '.{0,30}(zakiego|vorneo|/Users/|/home/).{0,30}' <<<"$text" | head -1)"
  fi
  bad=$(grep -Eo '[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}' <<<"$text" | grep -Eiv '@(example\.com|palui\.invalid|s\.whatsapp\.net|g\.us)$' || true)
  [[ -z "$bad" ]] || die "$1: the page shows an email: $(head -1 <<<"$bad")"
  local toasts
  toasts=$(ab eval "document.querySelectorAll('[data-sonner-toast]').length")
  [[ "$toasts" == 0 ]] || die "$1: a toast is showing"
}

SHOTS=()
shot() {
  local name=$1
  privacy "$name"
  # Park the pointer on a blank strip of the sidebar so no hover state shows.
  ab mouse move 200 95 >/dev/null
  set_theme light
  ab screenshot "$OUT/$name-light.png" >/dev/null
  set_theme dark
  ab screenshot "$OUT/$name-dark.png" >/dev/null
  set_theme light
  SHOTS+=("$name")
  echo "captured $name"
}

mkdir -p "$OUT"

# --- demo --------------------------------------------------------------------

set_fixture demo
ab storage local set palui.theme light >/dev/null
load /app/chats "Palui (web)"
set_theme light

# The demo approval expires 10 minutes after the fixture is applied: first.
click_text "Palui (web)" "wants to run"
shot app-chats-desktop

go /app/ "Tokens today"
# The checklist has its own shot from the empty fixture; hide it here.
if [[ "$(ab eval "document.body.innerText.includes('Get Palui running')")" == true ]]; then
  click_button "Hide the list" "Tokens today"
  ab wait --fn "!document.body.innerText.includes('Get Palui running')" >/dev/null
fi
ab eval "window.scrollTo(0, 0)" >/dev/null
shot app-home-desktop

go /app/connectors "Add connector"
shot app-connectors-desktop

go /app/connectors/new "Agent bot (Telegram)"
scroll_to "Models"
shot app-connector-add-desktop

go /app/connectors/cliproxy "Recent events"
shot app-connector-model-desktop

go "/app/settings?tab=models" "Global models"
shot app-settings-models-desktop

go "/app/agents/palui?tab=tools" "Ask before writes after reading outside content"
shot app-agent-tools-desktop

go /app/connectors/mcp-northwind "Pick which tools Palui may use"
click_button "Load tools" "Enable all read tools"
scroll_to "Pick which tools Palui may use"
shot app-mcp-tools-desktop

go /app/reminders "Upcoming"
shot app-reminders-desktop

go /app/jobs "Daily briefing"
shot app-jobs-desktop

go /app/flows "Briefing pagi"
click_text "Briefing pagi" "Triggers"
ab eval "window.scrollTo(0, 0)" >/dev/null
shot app-flow-desktop

# --- empty -------------------------------------------------------------------

set_fixture empty
load /app/ "Get Palui running"
shot app-home-checklist-desktop

# --- one -----------------------------------------------------------------------

set_fixture one
load "/app/settings?tab=security" "MCP access"
shot app-settings-security-desktop

go "/app/settings?tab=hooks" "Uptime"
shot app-settings-hooks-desktop

# --- report ------------------------------------------------------------------

echo
for name in "${SHOTS[@]}"; do
  (cd "$OUT" && du -h "$name-light.png" "$name-dark.png")
done
echo "total: $(du -sh "$OUT" | cut -f1) in apps/site/public/docs/screenshots"
