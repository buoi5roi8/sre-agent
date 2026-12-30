#!/usr/bin/env bash
# Checks that an image is small, runs as non-root on a read-only file system,
# and starts, answers health checks and stops cleanly.
set -euo pipefail
image=${1:?usage: check-image.sh IMAGE}
max_mb=100

size=$(docker image inspect --format '{{.Size}}' "$image")
echo "size: $((size / 1000000)) MB"
((size < max_mb * 1000000)) || { echo "image is larger than ${max_mb} MB"; exit 1; }

user=$(docker image inspect --format '{{.Config.User}}' "$image")
[[ $user == 65532:65532 ]] || { echo "image runs as '$user'"; exit 1; }

locked=(--read-only --cap-drop=ALL --security-opt=no-new-privileges)
for command in controller analyst; do
  docker run --rm "${locked[@]}" "$image" "$command" --help | grep -q "sre-agent $command \[flags\]"

  id=$(docker run -d "${locked[@]}" -e SRE_AGENT_CLUSTER_NAME=ci -p 127.0.0.1::8080 "$image" "$command")
  trap 'docker rm -f "$id" >/dev/null' EXIT
  addr=$(docker port "$id" 8080/tcp)
  curl --noproxy '*' -fsS --retry 10 --retry-delay 1 --retry-all-errors "http://$addr/healthz" >/dev/null
  docker stop -t 10 "$id" >/dev/null
  code=$(docker inspect --format '{{.State.ExitCode}}' "$id")
  [[ $code == 0 ]] || { echo "$command exited with $code"; docker logs "$id"; exit 1; }
  docker rm "$id" >/dev/null
  trap - EXIT
  echo "$command: ok"
done
