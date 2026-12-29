# GitHub Actions udruller nye images med denne nøgle. Den kan ændre containerne
# og dermed i praksis nå databasen gennem dem. Den ligger derfor i GitHubs miljø
# "production", som kun main kan bruge.
resource "scaleway_iam_application" "deploy" {
  name        = "fortidsminder-deploy"
  description = "Udrulning fra GitHub Actions i vestigiadk/fortidsminder"
}

resource "scaleway_iam_policy" "deploy" {
  name           = "fortidsminder-deploy"
  description    = "Ændring af containere og læsning af images i projektet Fortidsminder"
  application_id = scaleway_iam_application.deploy.id

  rule {
    project_ids = [scaleway_container_namespace.main.project_id]
    # Scaleway kontrollerer, at nøglen kan læse det image, der udrulles.
    permission_set_names = ["ContainersFullAccess", "ContainerRegistryReadOnly"]
  }
}

resource "scaleway_iam_api_key" "deploy" {
  application_id = scaleway_iam_application.deploy.id
  description    = "Udrulning fra GitHub Actions"
  expires_at     = "2027-12-29T00:00:00Z"
}
