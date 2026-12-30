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

# Nøglen til webserveren kan kun sende mails. Den kan hverken læse dem eller ændre domænet.
resource "scaleway_iam_application" "mail" {
  name        = "fortidsminder-mail"
  description = "Mails med engangskoder fra findfortiden.dk"
}

resource "scaleway_iam_policy" "mail" {
  name           = "fortidsminder-mail"
  description    = "Afsendelse af mails i projektet Fortidsminder"
  application_id = scaleway_iam_application.mail.id

  rule {
    project_ids          = [scaleway_container_namespace.main.project_id]
    permission_set_names = ["TransactionalEmailEmailApiCreate"]
  }
}
