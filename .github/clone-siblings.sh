#!/usr/bin/env bash
# Clone every sibling module a go.mod names with a `replace ... => ../<name>`
# directive, starting from the module directory given as $1, then recurse into
# every repository cloned. The sibling list is go.mod; nothing here names one.
# Each public sibling is cloned from the owner's GitHub at its main branch.
# jq ends its lines with CRLF on Windows, so the carriage return is stripped.
set -euo pipefail

module_dir="${1:-.}"
: "${GITHUB_REPOSITORY_OWNER:?GITHUB_REPOSITORY_OWNER must be set}"

module_abs="$(cd "$module_dir" && pwd)"

clone_siblings() {
  local dir="$1"
  local mod_json rel name target

  mod_json="$(cd "$dir" && go mod edit -json)"

  while IFS= read -r rel; do
    [ -n "$rel" ] || continue
    name="${rel#../}"
    target="$(dirname "$dir")/$name"
    if [ ! -d "$target" ]; then
      echo "Cloning sibling $name from https://github.com/$GITHUB_REPOSITORY_OWNER/$name"
      if ! git clone --depth 1 --branch main "https://github.com/$GITHUB_REPOSITORY_OWNER/$name" "$target"; then
        echo "error: failed to clone sibling repository $name" >&2
        exit 1
      fi
      clone_siblings "$target"
    fi
  done < <(printf '%s' "$mod_json" | jq -r '.Replace[]? | select(.New.Path | startswith("../")) | .New.Path' | tr -d '\r')
}

clone_siblings "$module_abs"
