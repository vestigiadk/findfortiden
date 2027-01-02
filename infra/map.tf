# Kortfliserne fra kort.sh. Browseren henter dem direkte herfra, et lille stykke af filen ad gangen.
# Filerne er offentlige hver for sig, men indholdet af bucketen kan ikke listes.
resource "scaleway_object_bucket" "map" {
  name = "findfortiden-kort"

  cors_rule {
    allowed_origins = ["https://findfortiden.dk"]
    allowed_methods = ["GET", "HEAD"]
    allowed_headers = ["Range", "If-Match"]
    expose_headers  = ["ETag", "Content-Range", "Content-Length"]
    max_age_seconds = 86400
  }
}

# Scaleway kan ikke begrænse en nøgle til én bucket. Uden denne policy kunne nøglen til kortet også skrive i bucketen
# med state. En ny bucket i projektet skal have sin egen policy. Ejeren kan altid rette en policy i konsollen.
resource "scaleway_object_bucket_policy" "state" {
  bucket = "vestigia-fortidsminder-tofu-state"
  policy = jsonencode({
    Version = "2023-04-17"
    Id      = "kun-ejeren"
    Statement = [{
      Sid       = "Kun ejeren"
      Effect    = "Allow"
      Principal = { SCW = "user_id:${var.owner_user_id}" }
      Action    = ["*"]
      Resource  = ["vestigia-fortidsminder-tofu-state", "vestigia-fortidsminder-tofu-state/*"]
    }]
  })
}

# Nøglen til kort.sh i GitHub Actions må lægge filer op, men hverken læse, liste eller slette.
resource "scaleway_iam_application" "map" {
  name        = "findfortiden-kort"
  description = "kort.yml i vestigiadk/findfortiden"
}

resource "scaleway_iam_policy" "map" {
  name           = "findfortiden-kort"
  description    = "Skrivning af kortfiler"
  application_id = scaleway_iam_application.map.id
  depends_on     = [scaleway_object_bucket_policy.state]

  rule {
    project_ids          = [scaleway_container_namespace.main.project_id]
    permission_set_names = ["ObjectStorageObjectsWrite"]
  }
}

resource "scaleway_iam_api_key" "map" {
  application_id     = scaleway_iam_application.map.id
  default_project_id = scaleway_container_namespace.main.project_id
  description        = "Månedlig opdatering af kortet fra GitHub Actions"
  expires_at         = "2027-12-29T00:00:00Z"
}
