# Nøglen til import.sh må kun kalde private containere. Den kan altså sende data
# til importen, men ikke ændre containere, database eller konto.
resource "scaleway_iam_application" "upload" {
  name        = "fortidsminder-upload"
  description = "import.sh i vestigiadk/findfortiden"
}

resource "scaleway_iam_policy" "upload" {
  name           = "fortidsminder-upload"
  description    = "Kald af private containere i projektet Fortidsminder"
  application_id = scaleway_iam_application.upload.id

  rule {
    project_ids          = [scaleway_container_namespace.main.project_id]
    permission_set_names = ["ContainersPrivateAccess"]
  }
}

resource "scaleway_iam_api_key" "upload" {
  application_id = scaleway_iam_application.upload.id
  description    = "Upload af data fra import.sh"
  expires_at     = "2027-12-29T00:00:00Z"
}

# Sin egen nøgle, så den kan lukkes alene, hvis maskinen med den ugentlige import bliver kompromitteret.
resource "scaleway_iam_api_key" "weekly" {
  application_id = scaleway_iam_application.upload.id
  description    = "Ugentlig import med cron"
  expires_at     = "2027-12-29T00:00:00Z"
}
