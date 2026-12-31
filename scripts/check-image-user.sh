#!/usr/bin/env bash
# Each image named runs as a user other than root: its configured user is set,
# and neither `root` nor uid 0.
set -euo pipefail

status=0
for image in "$@"; do
  user=$(docker image inspect --format '{{.Config.User}}' "$image")
  case "${user%%:*}" in
    "" | root | 0)
      echo "$image runs as root (user '$user'); set a non-root USER in its Dockerfile"
      status=1
      ;;
    *) echo "$image runs as $user" ;;
  esac
done
exit "$status"
