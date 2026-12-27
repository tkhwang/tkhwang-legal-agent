#!/usr/bin/env bash
# 이 worktree에서 실행 중인 개발 서버를 끄고, dev-panes.sh가 만든 Herdr pane을 닫는다.
# 직접 실행한 서버도 끄지만 그 pane은 닫지 않는다. 다른 worktree의 서버는 건드리지 않는다.
set -euo pipefail

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)
PATH="$PATH:$HOME/.local/bin"

harness_addr=${HARNESS_ADDR:-127.0.0.1:8080}
ports=("${RETRIEVAL_PORT:-8000}" "${harness_addr##*:}" 5173)

# 개발 포트를 연 프로세스 가운데 작업 폴더가 이 worktree 안인 것의 PID
servers() {
  local port pid cwd
  for port in "${ports[@]}"; do
    for pid in $(lsof -nP -t -iTCP:"$port" -sTCP:LISTEN 2>/dev/null || true); do
      cwd=$(lsof -a -p "$pid" -d cwd -Fn 2>/dev/null | sed -n 's/^n//p' || true)
      case "$cwd/" in "$root"/*) echo "$pid" ;; esac
    done
  done | sort -u
}

pids=$(servers)
stopped=$pids
if [ -n "$pids" ]; then
  # shellcheck disable=SC2086
  kill $pids 2>/dev/null || true
  for _ in $(seq 20); do
    pids=$(servers)
    [ -n "$pids" ] || break
    sleep 0.5
  done
  if [ -n "$pids" ]; then
    echo "dev-down: 10초 안에 꺼지지 않은 프로세스:" $pids >&2
    exit 1
  fi
fi

closed=0
if command -v herdr-app >/dev/null && command -v hc >/dev/null && command -v jq >/dev/null; then
  layout=$(herdr-app ls 2>/dev/null || echo '{"spaces":[]}')
  for term in $(hc ls --json --label "dev-panes=$root" | jq -r '.terminals[].address'); do
    [ "$term" != "${HC_TERMINAL_ID:-}" ] || continue # 지금 이 명령을 실행한 pane은 남긴다
    pane=$(jq -r --arg t "$term" \
      'first(.spaces[].tabs[].terminals[] | select(.terminal == $t) | .pane) // empty' <<<"$layout")
    [ -n "$pane" ] || continue
    herdr-app do pane.close "$(jq -nc --arg p "$pane" '{pane: $p}')" >/dev/null
    closed=$((closed + 1))
  done
fi

if [ -z "$stopped" ] && [ "$closed" -eq 0 ]; then
  echo "dev-down: 이 worktree에서 실행 중인 개발 서버가 없습니다."
else
  echo "dev-down: 서버를 껐습니다. 닫은 pane: $closed"
fi
