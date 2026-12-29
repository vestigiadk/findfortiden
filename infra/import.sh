#!/bin/bash
# Henter data fra styrelsen på denne maskine og sender dem til den private
# import-container. Nødvendigt, fordi Scaleway ikke kan nå kulturarv.slks.dk.
set -euo pipefail
cd "$(dirname "$0")"
source ./env.sh

url=$(tofu output -raw import_url)
data=$(mktemp)
trap 'rm -f "$data"' EXIT

(cd .. && go run ./cmd/fortidsminder fetch) >"$data"
# Nøglen gives via stdin, så den ikke kan ses i proceslisten.
printf 'header = "X-Auth-Token: %s"\n' "$AWS_SECRET_ACCESS_KEY" |
  curl --config - --silent --show-error --fail-with-body --max-time 600 --upload-file "$data" "$url/import"
