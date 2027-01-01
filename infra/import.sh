#!/bin/bash
# Henter data fra styrelsen på denne maskine og sender dem til den private
# import-container. Nødvendigt, fordi Scaleway ikke kan nå kulturarv.slks.dk.
set -euo pipefail
cd "$(dirname "$0")/.."
infra/opdateret.sh

url=${IMPORT_URL:-https://fortidsminder129e64cc-import.functions.fnc.fr-par.scw.cloud}
key=$(security find-generic-password -s fortidsminder-upload -w)
data=$(mktemp)
trap 'rm -f "$data"' EXIT

go run ./cmd/findfortiden fetch >"$data"
# Nøglen gives via stdin, så den ikke kan ses i proceslisten.
printf 'header = "X-Auth-Token: %s"\n' "$key" |
  curl --config - --silent --show-error --fail-with-body --max-time 600 --upload-file "$data" "$url/import"
