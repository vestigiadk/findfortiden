#!/bin/bash
# Henter data fra styrelsen på denne maskine og sender dem til den private
# import-container. Nødvendigt, fordi Scaleway ikke kan nå kulturarv.slks.dk.
set -euo pipefail
cd "$(dirname "$0")/.."
infra/opdateret.sh

url=${IMPORT_URL:-https://fortidsminder129e64cc-import.functions.fnc.fr-par.scw.cloud}
if [[ -n "${IMPORT_KEY_FILE:-}" ]]; then
  key=$(<"$IMPORT_KEY_FILE")
else
  key=$(security find-generic-password -s fortidsminder-upload -w)
fi
data=$(mktemp)
trap 'rm -f "$data"' EXIT

go run ./cmd/findfortiden fetch >"$data"
# Nøglen gives via stdin, så den ikke kan ses i proceslisten. Ældre udgaver af curl har ikke --fail-with-body.
reply=$(printf 'header = "X-Auth-Token: %s"\n' "$key" |
  curl --config - --silent --show-error --max-time 600 --upload-file "$data" --write-out '\n%{http_code}' "$url/import")
echo "$(date -u +%FT%TZ) ${reply%$'\n'*}"
[[ "${reply##*$'\n'}" == 200 ]] || { echo "Importen svarede ${reply##*$'\n'}" >&2; exit 1; }
