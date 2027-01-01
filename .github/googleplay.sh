#!/usr/bin/env bash
# Lægger en .aab i den interne test i Google Play: googleplay.sh <fil>. TOKEN er et kortlivet token til Googles API.
set -euo pipefail
app=https://androidpublisher.googleapis.com/androidpublisher/v3/applications/dk.vestigia.findfortiden
upload=https://androidpublisher.googleapis.com/upload/androidpublisher/v3/applications/dk.vestigia.findfortiden
call() { curl --silent --show-error --fail-with-body --max-time 300 --oauth2-bearer "$TOKEN" "$@"; }

edit=$(call --json '{}' "$app/edits" | jq -er .id)
code=$(call -H 'Content-Type: application/octet-stream' --data-binary "@$1" "$upload/edits/$edit/bundles?uploadType=media" | jq -er .versionCode)

# Googles navn for den interne test er »qa«.
release() {
  call -X PUT --json "{\"track\":\"qa\",\"releases\":[{\"versionCodes\":[\"$code\"],\"status\":\"$1\"}]}" "$app/edits/$edit/tracks/qa" &&
    call -X POST -H 'Content-Length: 0' "$app/edits/$edit:commit"
}
if answer=$(release completed); then
  echo "Version $code er sendt til den interne test."
# Før appen er udgivet første gang, kan Google nøjes med at tage imod en kladde.
elif grep -qi 'status draft' <<< "$answer" && answer=$(release draft); then
  echo "::warning::Version $code ligger som kladde. Udgiv den til den interne test i Play Console."
else
  echo "$answer" >&2
  exit 1
fi
