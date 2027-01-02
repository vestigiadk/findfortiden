# Brugerne har deres egen database på samme instans. Hos Scaleway gælder en rettighed
# en hel database, så webserveren kan skrive her og stadig kun læse fortidsminderne.
resource "scaleway_rdb_database" "accounts" {
  instance_id = scaleway_rdb_instance.main.id
  name        = "konti"

  lifecycle {
    prevent_destroy = true
  }
}

resource "scaleway_rdb_privilege" "accounts_web" {
  instance_id   = scaleway_rdb_instance.main.id
  database_name = scaleway_rdb_database.accounts.name
  user_name     = scaleway_rdb_user.web.name
  permission    = "all"
}

variable "deleted_accounts" {
  description = "Konti, der skal slettes igen efter en gendannelse, adskilt af mellemrum. Se README.md."
  type        = string
  default     = ""
}

# Konti er slået til, når der er en nøgle til at sende mails med.
locals {
  accounts_environment = var.lettermint_token == "" ? {} : merge({
    ACCOUNTS_DATABASE_URL = replace(local.database_url.web, "/${scaleway_rdb_database.main.name}?", "/${scaleway_rdb_database.accounts.name}?")
    MAIL_TOKEN            = var.lettermint_token
    MAIL_FROM             = "log-ind@findfortiden.dk"
    }, var.review_code == "" ? {} : { REVIEW_CODE = var.review_code },
  var.deleted_accounts == "" ? {} : { DELETED_ACCOUNTS = var.deleted_accounts })
}
