#!/bin/bash
# Sætter containerne på Scaleway til et image fra registryet: deploy.sh <commit-id>
# Kræver SCW_SECRET_KEY. Kan også bruges til at rulle tilbage til en ældre version.
set -euo pipefail

[[ ${1:-} =~ ^[0-9a-f]{40}$ ]] || { echo "brug: $0 <fuldt commit-id>" >&2; exit 2; }
: "${SCW_SECRET_KEY:?mangler}"
image=rg.fr-par.scw.cloud/vestigia-fortidsminder/app:$1
api=https://api.scaleway.com/containers/v1/regions/fr-par/containers

# Nøglen gives via stdin, så den ikke kan ses i proceslisten.
call() {
  printf 'header = "X-Auth-Token: %s"\n' "$SCW_SECRET_KEY" |
    curl --config - --silent --show-error --fail-with-body --max-time 30 "$@"
}

deploy() {
  local name=$1 id=$2 state status
  # Et vellykket svar indeholder containerens opsætning og skrives derfor ikke i loggen.
  state=$(call --request PATCH --json "{\"image\":\"$image\"}" "$api/$id") || {
    echo "$name kunne ikke opdateres: $(jq -c '{message, details}' <<<"$state")" >&2
    return 1
  }
  for _ in {1..60}; do
    sleep 3
    state=$(call "$api/$id")
    status=$(jq -r .status <<<"$state")
    case $status in
      ready)
        [[ $(jq -r .image <<<"$state") == "$image" ]] || { echo "$name kører et andet image" >&2; return 1; }
        echo "$name kører ${image##*:}"
        return ;;
      error)
        echo "$name fejlede: $(jq -r .error_message <<<"$state")" >&2
        return 1 ;;
    esac
  done
  echo "$name blev ikke klar; status er $status" >&2
  return 1
}

# Id'erne ændrer sig kun, hvis OpenTofu opretter containerne på ny.
deploy import 00814480-e758-462c-bade-38100e1b7d1e
deploy app 7cb8b449-5472-4129-9f22-b018218dfd1f
site=https://findfortiden.dk
fetch() { curl --silent --show-error --fail --retry 5 --retry-all-errors --max-time 30 "$@"; }
fetch --output /dev/null "$site/"
echo "forsiden svarer"
# Forsiden og /healthz svarer også uden databasen. Det gør en søgning ikke.
found=$(fetch "$site/api/v1/monuments?q=jelling" | jq -r .total) || { echo "søgningen svarer ikke" >&2; exit 1; }
[[ $found =~ ^[1-9][0-9]*$ ]] || { echo "søgningen fandt intet; er databasen tom?" >&2; exit 1; }
echo "søgningen fandt $found fortidsminder"
