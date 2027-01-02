# Indlæses med: source env.sh
# Henter nøgler fra scw's konfiguration og nøglefrasen fra macOS' nøglering.
./opdateret.sh || return 1
export SCW_PROFILE=fortidsminder
export AWS_ACCESS_KEY_ID="$(scw config get access-key)"
export AWS_SECRET_ACCESS_KEY="$(scw config get secret-key)"
export TF_VAR_owner_user_id="$(scw iam api-key get "$AWS_ACCESS_KEY_ID" -o json | jq -r .APIKey.user_id)"
export TF_VAR_state_passphrase="$(security find-generic-password -s fortidsminder-tofu-state -w)"
export TF_VAR_datafordeler_api_key="$(security find-generic-password -s datafordeler-api-key -w)"
# Mangler nøglen, er konti slået fra.
export TF_VAR_lettermint_token="$(security find-generic-password -s lettermint-api-key -w 2>/dev/null || true)"
# Fast kode til app-butikkernes testkonto, se README.md. Uden den er testkontoen slået fra.
export TF_VAR_review_code="$(security find-generic-password -s findfortiden-review-code -w 2>/dev/null || true)"
