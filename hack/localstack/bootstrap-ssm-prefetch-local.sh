#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/../.." && pwd)"
TMP_DIR="$ROOT_DIR/tmp"
FLY_BIN="$TMP_DIR/fly"

CONCOURSE_URL="${CONCOURSE_URL:-http://localhost:8080}"
PIPELINE_NAME="${PIPELINE_NAME:-ssm-prefetch-localstack}"
PIPELINE_FILE="${PIPELINE_FILE:-$ROOT_DIR/hack/pipelines/ssm-prefetch-localstack.yml}"
FLY_TARGET="${FLY_TARGET:-local}"
FLY_USER="${FLY_USER:-test}"
FLY_PASSWORD="${FLY_PASSWORD:-test}"
WAIT_TIMEOUT_SECONDS="${WAIT_TIMEOUT_SECONDS:-180}"

log() {
  printf '[bootstrap] %s\n' "$*"
}

platform_name() {
  case "$(uname -s)" in
    Darwin) echo "darwin" ;;
    Linux) echo "linux" ;;
    *)
      echo "unsupported OS: $(uname -s)" >&2
      return 1
      ;;
  esac
}

arch_name() {
  case "$(uname -m)" in
    x86_64) echo "amd64" ;;
    arm64|aarch64) echo "arm64" ;;
    *)
      echo "unsupported architecture: $(uname -m)" >&2
      return 1
      ;;
  esac
}

download_fly() {
  local platform arch url tmp_file
  platform="$(platform_name)"
  arch="$(arch_name)"
  url="$CONCOURSE_URL/api/v1/cli?arch=$arch&platform=$platform"
  tmp_file="$FLY_BIN.tmp"

  log "downloading fly from $url"
  curl -fsSL "$url" -o "$tmp_file"
  chmod +x "$tmp_file"
  mv "$tmp_file" "$FLY_BIN"
}

wait_for_concourse() {
  local started_at now
  started_at="$(date +%s)"

  log "waiting for Concourse at $CONCOURSE_URL"
  while true; do
    if curl -fsS "$CONCOURSE_URL/api/v1/info" >/dev/null; then
      return 0
    fi

    now="$(date +%s)"
    if [ $((now - started_at)) -ge "$WAIT_TIMEOUT_SECONDS" ]; then
      echo "timed out waiting for Concourse after ${WAIT_TIMEOUT_SECONDS}s" >&2
      return 1
    fi

    sleep 2
  done
}

apply_pipeline() {
  log "logging into fly target '$FLY_TARGET'"
  "$FLY_BIN" -t "$FLY_TARGET" login \
    -c "$CONCOURSE_URL" \
    -u "$FLY_USER" \
    -p "$FLY_PASSWORD" >/dev/null

  log "setting pipeline '$PIPELINE_NAME'"
  "$FLY_BIN" -t "$FLY_TARGET" set-pipeline \
    -n \
    -p "$PIPELINE_NAME" \
    -c "$PIPELINE_FILE"

  log "unpausing pipeline '$PIPELINE_NAME'"
  "$FLY_BIN" -t "$FLY_TARGET" unpause-pipeline -p "$PIPELINE_NAME"
}

main() {
  mkdir -p "$TMP_DIR"

  log "building and recreating docker compose stack"
  (
    cd "$ROOT_DIR"
    docker compose build
    docker compose up -d --force-recreate web worker localstack
  )

  wait_for_concourse

  download_fly

  apply_pipeline

  log "done"
  log "example checks:"
  log "  docker compose logs --since 2m localstack | rg -o \"AWS ssm\\.(GetParameters|GetParameter)\\b\" | sort | uniq -c"
  log "  docker compose logs --since 2m localstack | rg \"AWS ssm\\.(GetParameters|GetParameter)\""
}

main "$@"
