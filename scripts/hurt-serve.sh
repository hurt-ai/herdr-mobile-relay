#!/usr/bin/env bash
# Runs this build of the relay in the foreground on herdr-core (backend hc): the state of an earlier
# install, this copy's web app, and every agent profile found on the machine. Meant for a process
# supervisor that restarts it; it replaces a relay already listening from this copy.
#
# Machine-local settings stay out of the repository, in a file this script sources after relay.env
# (HERDR_RELAY_SERVE_ENV, default ~/.config/herdr-mobile-relay.serve.env), for example:
#   HERDR_RELAY_DOC_ROOTS=$HOME/notes:$HOME/work        # folders the phone may open Markdown from
#   HERDR_RELAY_EXTRA_CODEX_SESSIONS=/a/.codex/sessions:/b/.codex/sessions
set -euo pipefail

REPO=$(cd "$(dirname "$0")/.." && pwd)
CONFIG=${HERDR_RELAY_STATE_DIR:-$HOME/.config/herdr-mobile-relay}
ENV_FILE=$CONFIG/relay.env
SERVE_ENV=${HERDR_RELAY_SERVE_ENV:-$HOME/.config/herdr-mobile-relay.serve.env}
BIN=$REPO/build/herdr-mobile-relay

[ -f "$ENV_FILE" ] || { echo "no $ENV_FILE: the relay state (relay.env, device-auth, push) is missing" >&2; exit 1; }
[ -x "$BIN" ] || bash "$REPO/scripts/build.sh" "$REPO/build"

pkill -f 'herdr-mobile-relay serve' 2>/dev/null && sleep 2 || true

set -a
. "$ENV_FILE"
[ -f "$SERVE_ENV" ] && . "$SERVE_ENV"
set +a
# A pane's own profile would pin the relay to one agent profile; the lists below cover them all.
unset CLAUDE_CONFIG_DIR CODEX_HOME PI_CODING_AGENT_DIR
# Parents of the folders that exist: "<home>/.claude/projects" becomes "<home>/.claude".
dirs() { local d out=""; for d in "$@"; do [ -d "$d" ] && out="$out${out:+:}${d%/*}"; done; printf '%s' "$out"; }
shopt -s nullglob
extra=()
IFS=: read -r -a extra <<< "${HERDR_RELAY_EXTRA_CODEX_SESSIONS:-}"
HERDR_CLAUDE_CONFIG_DIRS=$(dirs "$HOME"/.claude/projects "$HOME"/.claude-*/projects)
HERDR_CODEX_CONFIG_DIRS=$(dirs "$HOME"/.codex/sessions ${extra[@]+"${extra[@]}"})
HERDR_PI_CONFIG_DIRS=$HOME/.pi/agent
export HERDR_CLAUDE_CONFIG_DIRS HERDR_CODEX_CONFIG_DIRS HERDR_PI_CONFIG_DIRS
export HERDR_RELAY_BACKEND=${HERDR_RELAY_BACKEND:-hc}
export HERDR_RELAY_NO_SELF_UPDATE=1   # the app must not swap this build for the upstream release
export HERDR_RELAY_ENV=$ENV_FILE HERDR_PLUGIN_CONFIG_DIR=$CONFIG HERDR_WEB_ROOT=$REPO/web

echo "herdr-mobile-relay $("$BIN" version | cut -d' ' -f2) on :${HERDR_RELAY_PORT:-8375}, web $(ls "$REPO/web/builds" | tail -1)"
exec "$BIN" serve
