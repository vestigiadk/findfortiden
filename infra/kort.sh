#!/usr/bin/env bash
# Henter nye kortfliser for Danmark og nabolandene, lægger dem i bucketen og tager dem i brug. Brug: ./kort.sh [ÅÅÅÅMMDD]
# Filerne får datoen i navnet og ændres aldrig. aktuel.json fortæller guiden, hvilken dato den skal bruge, og skiftes
# først, når de nye filer er kontrolleret. De gamle filer bliver liggende.
# GitHub Actions kører scriptet hver måned og giver nøglen i KORT_ACCESS_KEY og KORT_SECRET_KEY.
set -euo pipefail
cd "$(dirname "$0")"
./opdateret.sh
date="${1:-$(date -u -v-1d +%Y%m%d 2>/dev/null || date -u -d yesterday +%Y%m%d)}"
[[ "$date" =~ ^[0-9]{8}$ ]] || { echo "Datoen skal skrives ÅÅÅÅMMDD" >&2; exit 1; }
source="https://build.protomaps.com/$date.pmtiles"
bucket="https://findfortiden-kort.s3.fr-par.scw.cloud"
folder="${KORT:-$HOME/Library/Caches/findfortiden-kort}"
mkdir -p "$folder"
fail() { echo "$*" >&2; exit 1; }
pmtiles() { go run github.com/protomaps/go-pmtiles@v1.31.2 "$@"; }

current="$(curl --fail --silent --show-error --retry 3 "$bucket/aktuel.json" | jq -er .version)"
[[ "$date" != "$current" ]] || { echo "Kortet fra $date er allerede i brug."; exit; }

extract() { # navn, derefter udsnittet
  local file="$folder/$1-$date.pmtiles"
  [ -f "$file" ] || { pmtiles extract "$source" "$file.del" "${@:2}" && mv "$file.del" "$file"; }
}
extract danmark --region=danmark.geojson
extract omkring --bbox=-4,49,30,64 --maxzoom=8

size() { curl --fail --silent --show-error --retry 3 --head "$1" | tr -d '\r' | awk 'tolower($1) == "content-length:" { print $2 }'; }
check() { # Et kort, som stilen i frontend/src/mapStyle.ts ikke passer til, eller hvor noget mangler, må ikke tages i brug.
  local file="$folder/$1-$date.pmtiles" meta layer bytes before
  pmtiles verify "$file"
  meta="$(pmtiles show --metadata "$file")"
  [[ "$(jq -r .version <<<"$meta")" == 4.* ]] || fail "$1: kortets format er $(jq -r .version <<<"$meta"), men stilen er lavet til 4."
  for layer in boundaries earth landcover landuse places pois roads water; do
    jq -e --arg layer "$layer" 'any(.vector_layers[]; .id == $layer)' <<<"$meta" >/dev/null || fail "$1: laget $layer mangler."
  done
  bytes="$(wc -c <"$file")" before="$(size "$bucket/$1-$current.pmtiles")"
  (( before > 0 && bytes * 10 >= before * 9 )) || fail "$1 fylder $((bytes)) byte mod ${before:-ukendt} i den nuværende udgave."
}
check danmark
check omkring

access="${KORT_ACCESS_KEY:-$(scw -p fortidsminder config get access-key)}"
secret="${KORT_SECRET_KEY:-$(scw -p fortidsminder config get secret-key)}"
upload() { # fil, navn, type, hvor længe browseren må gemme den
  # Nøglen gives på stdin, så den ikke kan ses i listen over processer.
  printf 'user = "%s:%s"\n' "$access" "$secret" |
    curl --config - --fail --silent --show-error --aws-sigv4 aws:amz:fr-par:s3 \
      -H 'x-amz-content-sha256: UNSIGNED-PAYLOAD' -H 'x-amz-acl: public-read' -H "Content-Type: $3" \
      -H "Cache-Control: $4" --upload-file "$1" "$bucket/$2"
}
for name in danmark omkring; do
  file="$folder/$name-$date.pmtiles"
  upload "$file" "$name-$date.pmtiles" application/vnd.pmtiles 'public, max-age=31536000, immutable'
  [[ "$(size "$bucket/$name-$date.pmtiles")" == "$(($(wc -c <"$file")))" ]] || fail "$name-$date.pmtiles kom ikke helt frem."
  echo "$bucket/$name-$date.pmtiles"
done
printf '{"version":"%s"}\n' "$date" >"$folder/aktuel.json"
upload "$folder/aktuel.json" aktuel.json application/json no-cache
echo "Guiden bruger nu kortet fra $date. Før var det $current."
