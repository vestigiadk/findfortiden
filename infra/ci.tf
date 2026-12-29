# GitHub Actions må kun bruge container registryet. Scaleway har ingen
# rettighed til kun at pushe, så nøglen kan også slette images.
resource "scaleway_iam_application" "ci" {
  name        = "fortidsminder-ci"
  description = "GitHub Actions i vestigiadk/fortidsminder"
}

resource "scaleway_iam_policy" "ci" {
  name           = "fortidsminder-ci"
  description    = "Adgang til container registry i projektet Fortidsminder"
  application_id = scaleway_iam_application.ci.id

  rule {
    project_ids          = [scaleway_registry_namespace.main.project_id]
    permission_set_names = ["ContainerRegistryFullAccess"]
  }
}

resource "scaleway_iam_api_key" "ci" {
  application_id = scaleway_iam_application.ci.id
  description    = "Push af images fra GitHub Actions"
  expires_at     = "2027-12-29T00:00:00Z"
}
