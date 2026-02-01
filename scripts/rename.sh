#!/usr/bin/env bash
set -euo pipefail

old_module="gobend"
new_module="${1:-}"
app_name="${2:-}"

if [[ -z "$new_module" ]]; then
  printf "Usage: %s <new-module> [app-name]\n" "$0" >&2
  printf "Example: %s github.com/you/myservice myservice\n" "$0" >&2
  exit 1
fi

if [[ -z "$app_name" ]]; then
  app_name="${new_module##*/}"
fi

files=(
  "go.mod"
  "Makefile"
)

while IFS= read -r file; do
  files+=("$file")
done < <(rg --files -g '*.go')

# Replace module/import paths.
perl -pi -e "s/\\Q${old_module}\\E/${new_module}/g" "${files[@]}"

# Ensure the built binary name stays a simple app name.
perl -pi -e "s/^APP_NAME\\s*:=\\s*.*/APP_NAME := ${app_name}/" "Makefile"

printf "Updated module to '%s' and APP_NAME to '%s'.\n" "$new_module" "$app_name"
