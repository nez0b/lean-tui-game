#!/usr/bin/env bash
# Lake may pass @response_file arguments; BSD ar does not expand them.
set -euo pipefail

: "${IOS_SDK:?}"

args=()
for arg in "$@"; do
  if [[ "$arg" == @* ]]; then
    rsp="${arg#@}"
    while IFS= read -r line || [[ -n "$line" ]]; do
      # rsp lines may be quoted paths
      line="${line%\"}"
      line="${line#\"}"
      [[ -n "$line" ]] && args+=("$line")
    done < "$rsp"
  else
    args+=("$arg")
  fi
done

exec xcrun --sdk "$IOS_SDK" ar "${args[@]}"
