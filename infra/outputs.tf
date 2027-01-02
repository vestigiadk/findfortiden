output "registry_endpoint" {
  value = scaleway_registry_namespace.main.endpoint
}

output "app_url" {
  value = scaleway_container.app.public_endpoint
}

output "import_url" {
  value = scaleway_container.import.public_endpoint
}

output "ci_registry_secret_key" {
  description = "Lægges i GitHub som SCW_REGISTRY_SECRET_KEY, se README.md."
  value       = scaleway_iam_api_key.ci.secret_key
  sensitive   = true
}

output "upload_secret_key" {
  description = "Lægges i nøgleringen som fortidsminder-upload, se README.md."
  value       = scaleway_iam_api_key.upload.secret_key
  sensitive   = true
}

output "deploy_secret_key" {
  description = "Lægges i GitHubs miljø production som SCW_DEPLOY_SECRET_KEY, se README.md."
  value       = scaleway_iam_api_key.deploy.secret_key
  sensitive   = true
}

output "github_import_secret_key" {
  description = "Lægges i GitHubs miljø import som SCW_IMPORT_SECRET_KEY, se README.md."
  value       = scaleway_iam_api_key.github_import.secret_key
  sensitive   = true
}

output "map_access_key" {
  description = "Lægges i GitHubs miljø kort som SCW_MAP_ACCESS_KEY, se README.md."
  value       = scaleway_iam_api_key.map.access_key
}

output "map_secret_key" {
  description = "Lægges i GitHubs miljø kort som SCW_MAP_SECRET_KEY, se README.md."
  value       = scaleway_iam_api_key.map.secret_key
  sensitive   = true
}
