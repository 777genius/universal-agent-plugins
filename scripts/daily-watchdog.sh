#!/usr/bin/env bash
# Daily production smoke: a real install with the published CLI and the age of
# the signed feeds. Usage: daily-watchdog.sh install|freshness
set -euo pipefail

SITE="https://universal-agent-plugins.com/"
# Same pinned client as agentplugins-published-catalog-audit.yml.
OPENCODE_PACKAGE="opencode-ai@1.18.34"

work="$(mktemp -d)"

install_smoke() {
  export HOME="$work/home"
  unset XDG_CONFIG_HOME XDG_DATA_HOME XDG_CACHE_HOME XDG_STATE_HOME
  mkdir -p "$HOME"
  cd "$HOME"
  # OpenCode is detected by its CLI and installs without an account.
  npm install --no-audit --no-fund --prefix "$work/client" "$OPENCODE_PACKAGE"
  export PATH="$work/client/node_modules/.bin:$PATH"

  npx -y universal-agent-plugins@latest add context7 --target opencode --yes --format json

  test -s "$HOME/.config/opencode/skills/context7-mcp/SKILL.md"
  jq -e '.mcp.context7' "$HOME/.config/opencode/opencode.json" >/dev/null
  echo "context7 landed in OpenCode"
}

# check_age <name> <directory with signed snapshots> <max age in days>
check_age() {
  local snapshot generated_at age
  snapshot="$(find "$2" -name '*.json' ! -name '*.envelope.json')"
  generated_at="$(jq -er .generated_at "$snapshot")"
  age="$(jq -nr --arg at "$generated_at" '(now - ($at | fromdateiso8601)) | floor')"
  echo "$1 generated_at=$generated_at age=$((age / 3600))h limit=$3d"
  if ((age > $3 * 86400)); then
    echo "::error::$1 is stale: generated_at $generated_at is older than $3 days"
    return 1
  fi
}

freshness() {
  # The mirror command verifies signatures before anything is read.
  go run ./cmd/agentplugins-registry-mirror \
    --registry-repository 777genius/universal-agent-plugins-registry \
    --pages-origin "$SITE" \
    --output "$work/mirror"
  local status=0
  check_age Directory "$work/mirror/registry/schemas/1/snapshots" 10 || status=1
  check_age Discovery "$work/mirror/discovery/snapshots" 5 || status=1
  return "$status"
}

case "${1:-}" in
  install) install_smoke ;;
  freshness) freshness ;;
  *) echo "usage: $0 install|freshness" >&2; exit 2 ;;
esac
