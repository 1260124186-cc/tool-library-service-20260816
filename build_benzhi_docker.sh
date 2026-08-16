#!/usr/bin/env bash
set -euo pipefail

platform="${1:-linux/arm64}"
platform_tag="${platform//\//-}"
image="tool-library-service:benzhi-${platform_tag}"
container="tool-library-benzhi-${platform_tag//-/_}"

docker build --platform "$platform" -f benzhi.Dockerfile -t "$image" .
docker run --rm --platform "$platform" "$image" go build ./...
docker rm -f "$container" >/dev/null 2>&1 || true
docker run -d --platform "$platform" --name "$container" -p 18080:8080 "$image" >/dev/null
cleanup() {
  docker rm -f "$container" >/dev/null 2>&1 || true
}
trap cleanup EXIT

for _ in $(seq 1 30); do
  if curl --fail --silent http://127.0.0.1:18080/healthz >/dev/null; then
    curl --fail --silent http://127.0.0.1:18080/tools/tool-drill/availability >/dev/null
    exit 0
  fi
  sleep 1
done

echo "service did not become healthy" >&2
exit 1
