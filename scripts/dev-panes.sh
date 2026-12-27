#!/usr/bin/env bash
# Herdr에서 현재 터미널 오른쪽을 위아래로 3등분하고 개발 서버를 하나씩 실행한다.
#
#   ┌──────────┬───────────────┐
#   │          │ dev:retrieval │
#   │ 현재 pane ├───────────────┤
#   │          │ dev:harness   │
#   │          ├───────────────┤
#   │          │ dev:web       │
#   └──────────┴───────────────┘
set -euo pipefail

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)
PATH="$PATH:$HOME/.local/bin"

die() {
  echo "dev-panes: $*" >&2
  exit 1
}

[ -n "${HC_TERMINAL_ID:-}" ] || die "Herdr 터미널 안에서 실행하세요."
for cmd in herdr-app hc jq lsof; do
  command -v "$cmd" >/dev/null || die "$cmd 명령을 찾을 수 없습니다."
done

# 다른 브랜치의 서버가 켜져 있으면 요청이 그쪽으로 섞이므로 시작하지 않는다.
harness_addr=${HARNESS_ADDR:-127.0.0.1:8080}
busy=""
for port in "${RETRIEVAL_PORT:-8000}" "${harness_addr##*:}" 5173; do
  if lsof -nP -iTCP:"$port" -sTCP:LISTEN >/dev/null 2>&1; then
    busy="$busy $port"
  fi
done
[ -z "$busy" ] || die "이미 사용 중인 포트:$busy. 그 서버를 켠 worktree에서 mise run dev:down을 실행하세요."

[ -f "$root/.env" ] || echo "dev-panes: .env가 없습니다. .env.example을 복사해 값을 채우세요." >&2

main_pane=$(herdr-app ls | jq -r --arg t "$HC_TERMINAL_ID" \
  'first(.spaces[].tabs[].terminals[] | select(.terminal == $t) | .pane) // empty')
[ -n "$main_pane" ] || die "현재 터미널의 pane을 찾을 수 없습니다."

# split <방향> <기준 pane> → "<새 pane> <새 터미널>"
split() {
  herdr-app do pane.split "$(jq -nc --arg d "$1" --arg p "$2" '{direction: $d, pane: $p}')" |
    jq -er '"\(.pane) \(.terminal)"'
}

rows() { hc get "$1" --json | jq -r .rows; }

resize() {
  herdr-app do pane.resize "$(jq -nc --arg p "$1" --arg d "$2" --argjson n "$3" \
    '{pane: $p, direction: $d, px: $n}')" >/dev/null 2>&1
}

out=$(split right "$main_pane") && read -r pane1 term1 <<<"$out"
out=$(split down "$pane1") && read -r pane2 term2 <<<"$out"
out=$(split down "$pane2") && read -r pane3 term3 <<<"$out"

# 연속으로 나누면 1/2, 1/4, 1/4이 된다. 맨 위와 맨 아래 pane의 경계를 옮겨 높이를 맞춘다.
# 줄 높이(px)는 글꼴에 따라 다르므로 어림값으로 옮기고 줄 수를 다시 재며 좁혀 간다.
equalize() {
  local a b c third da dc
  for _ in 1 2 3 4 5 6; do
    sleep 0.3
    a=$(rows "$term1") b=$(rows "$term2") c=$(rows "$term3")
    third=$(((a + b + c) / 3))
    da=$((a - third)) dc=$((third - c))
    if [ "${da#-}" -le 1 ] && [ "${dc#-}" -le 1 ]; then return 0; fi
    if [ "$da" -gt 0 ]; then resize "$pane1" up $((da * 16)) || return 1; fi
    if [ "$da" -lt 0 ]; then resize "$pane1" down $((-da * 16)) || return 1; fi
    if [ "$dc" -gt 0 ]; then resize "$pane3" up $((dc * 16)) || return 1; fi
    if [ "$dc" -lt 0 ]; then resize "$pane3" down $((-dc * 16)) || return 1; fi
  done
}
equalize || echo "dev-panes: 높이를 맞추지 못했습니다. 서버는 그대로 실행합니다." >&2

# 셸에 명령을 입력하는 방식이라 Ctrl+C로 끈 뒤 ↑로 다시 실행할 수 있다.
start() {
  hc label "$2" "dev-panes=$root" >/dev/null # dev-down.sh가 닫을 pane을 찾는 표시
  herdr-app do pane.rename "$(jq -nc --arg p "$1" --arg n "$3" '{pane: $p, name: $n}')" >/dev/null
  hc send "$2" "cd $(printf '%q' "$root") && mise run $3" >/dev/null
}
start "$pane1" "$term1" dev:retrieval
start "$pane2" "$term2" dev:harness
start "$pane3" "$term3" dev:web

herdr-app do pane.focus "$(jq -nc --arg p "$main_pane" '{pane: $p}')" >/dev/null
