output "registry_endpoint" {
  value = scaleway_registry_namespace.main.endpoint
}

output "app_url" {
  value = one(scaleway_container.app[*].public_endpoint)
}
