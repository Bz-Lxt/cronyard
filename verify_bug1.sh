#!/usr/bin/env bash
set -uo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT/docker-compose.yml}"
# 并发脚本互不抢同一 compose 项目；跟宿主 arch 走，不写死单一 CPU 架构。
PROJECT="gogo-verify-1-$$"

cleanup() {
  docker compose -p "$PROJECT" -f "$COMPOSE_FILE" down -v >/dev/null 2>&1 || true
}
trap cleanup EXIT

# 段1 用仓库自带 compose 起服务。构建/启动失败必须 exit 2，不能当成症状复现。
# 镜像走官方多架构基础镜像，不得在命令里钉死目标平台。
if ! docker compose -p "$PROJECT" -f "$COMPOSE_FILE" up -d --wait; then
  echo "[EXPECT] docker compose up succeeded"
  echo "[ACTUAL] compose up failed"
  exit 2
fi

BASE="${BASE:-http://127.0.0.1:18106}"

# 健康探针必须 200；不 200 当作环境失败。
if ! code=$(curl -fsS -o /dev/null -w '%{http_code}' "$BASE/health" 2>/dev/null) || [ "$code" != "200" ]; then
  echo "[EXPECT] health 200"
  echo "[ACTUAL] health code=${code:-none}"
  exit 2
fi

# 段2 走容器对外 HTTP 入口复现：并发打 /v1/tick。每次 tick 都让调度器把
# “已被轮询”的计数 +1。全程只用外部 HTTP，不碰语言工具链、不读内部判据。
N=40
okfile="$(mktemp)"
for _ in $(seq 1 "$N"); do
  ( curl -fsS -o /dev/null -XPOST "$BASE/v1/tick" 2>/dev/null && echo 1 >>"$okfile" ) &
done
wait
ok="$(wc -l <"$okfile" | tr -d ' ')"
rm -f "$okfile"

# 段3 对外部可观测量断言：读 /v1/stats 里的 ticks。
stats="$(curl -fsS "$BASE/v1/stats" 2>/dev/null)"
ticks="$(printf '%s' "$stats" | grep -o '"ticks":[0-9]*' | head -1 | cut -d: -f2)"

echo "[EXPECT] ticks == $ok (every tick that landed counted once)"
echo "[ACTUAL] ticks=${ticks:-absent} ok=$ok"

# ticks 字段不存在 -> 该计数功能不在本仓 -> 不算症状。
if [ -z "$ticks" ]; then
  exit 0
fi

# 复现到症状 -> exit 1
# 未复现（已修复或 main 干净） -> exit 0
# 环境失败 -> exit 2
if [ "$ticks" -lt "$ok" ]; then
  exit 1
fi
exit 0
