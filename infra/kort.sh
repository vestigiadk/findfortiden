#!/usr/bin/env bash
# Henter nye kortfliser for Danmark og nabolandene og lægger dem i bucketen. Brug: ./kort.sh [ÅÅÅÅMMDD]
# Filerne får datoen i navnet og ændres aldrig. Skift datoen i frontend/src/tiles.ts for at tage dem i brug.
set -euo pipefail
cd "$(dirname "$0")"
./opdateret.sh
date="${1:-$(date -u -v-1d +%Y%m%d 2>/dev/null || date -u -d yesterday +%Y%m%d)}"
[[ "$date" =~ ^[0-9]{8}$ ]] || { echo "Datoen skal skrives ÅÅÅÅMMDD" >&2; exit 1; }
source="https://build.protomaps.com/$date.pmtiles"
bucket="https://findfortiden-kort.s3.fr-par.scw.cloud"
folder="${KORT:-$HOME/Library/Caches/findfortiden-kort}"
mkdir -p "$folder"

extract() { # navn, derefter udsnittet
  local file="$folder/$1-$date.pmtiles"
  [ -f "$file" ] || { go run github.com/protomaps/go-pmtiles@v1.31.2 extract "$source" "$file.del" "${@:2}" && mv "$file.del" "$file"; }
}
extract danmark --region=danmark.geojson
extract omkring --bbox=-4,49,30,64 --maxzoom=8

for name in danmark omkring; do
  # Nøglen gives på stdin, så den ikke kan ses i listen over processer.
  printf 'user = "%s:%s"\n' "$(scw -p fortidsminder config get access-key)" "$(scw -p fortidsminder config get secret-key)" |
    curl --config - --fail --silent --show-error --aws-sigv4 aws:amz:fr-par:s3 \
      -H 'x-amz-content-sha256: UNSIGNED-PAYLOAD' -H 'x-amz-acl: public-read' -H 'Content-Type: application/vnd.pmtiles' \
      -H 'Cache-Control: public, max-age=31536000, immutable' --upload-file "$folder/$name-$date.pmtiles" "$bucket/$name-$date.pmtiles"
  echo "$bucket/$name-$date.pmtiles"
done
