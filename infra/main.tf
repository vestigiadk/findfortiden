resource "scaleway_registry_namespace" "main" {
  name        = "vestigia-fortidsminder"
  description = "Images til fortidsminder"
  is_public   = false
}

resource "scaleway_container_namespace" "main" {
  name        = "fortidsminder"
  description = "Fortidsminder"

  # Containernes adresser afhænger af namespacet, se kommentaren ved app.
  lifecycle {
    prevent_destroy = true
  }
}

# CI udruller nye versioner, så OpenTofu ignorerer ændringer af image. latest
# bruges kun, når en container oprettes.
locals {
  image = "${scaleway_registry_namespace.main.endpoint}/app:latest"
}

resource "scaleway_container" "app" {
  name                   = "app"
  namespace_id           = scaleway_container_namespace.main.id
  image                  = local.image
  port                   = 8080
  privacy                = "public"
  https_connections_only = true

  # Skøn ud fra ca. 65 MB målt lokalt. CPU og hukommelse følges ad, se providerens tabel.
  cpu_limit          = 140
  memory_limit_bytes = 256000000

  # max_scale begrænser også, hvor meget et trafikudsving kan koste.
  # Én instans kører altid, så besøgende ikke venter på, at containeren starter.
  min_scale = 1
  max_scale = 1
  timeout   = 30

  args               = ["serve"]
  private_network_id = scaleway_vpc_private_network.main.id

  secret_environment_variables = merge({
    DATABASE_URL         = local.database_url.web
    DATAFORDELER_API_KEY = var.datafordeler_api_key
  }, local.accounts_environment)

  startup_probe {
    http {
      path = "/healthz"
    }
    failure_threshold = 12
    interval          = "5s"
    timeout           = "1s"
  }

  liveness_probe {
    http {
      path = "/healthz"
    }
    failure_threshold = 3
    interval          = "30s"
    timeout           = "5s"
  }

  lifecycle {
    ignore_changes = [image]
    # Genskabes containeren, får den ny adresse, og CNAME i vestigiadk/infra skal rettes.
    prevent_destroy = true
  }
}

# DNS styres i vestigiadk/infra, og recorden skal findes, før et domæne tilføjes.
# Scaleway udsteder selv certifikaterne. Appen viderestiller fra www og fra
# fortidsminder.vestigia.dk, som var guidens første adresse.
resource "scaleway_container_domain" "app" {
  container_id = scaleway_container.app.id
  hostname     = "fortidsminder.vestigia.dk"
}

resource "scaleway_container_domain" "findfortiden" {
  for_each = toset(["findfortiden.dk", "www.findfortiden.dk"])

  container_id = scaleway_container.app.id
  hostname     = each.key
}

# Serverless Jobs kan ikke nå et Private Network. Importen kører derfor som en
# container, der vækkes over HTTP af en cron-trigger.
resource "scaleway_container" "import" {
  name                   = "import"
  namespace_id           = scaleway_container_namespace.main.id
  image                  = local.image
  args                   = ["serve-import"]
  port                   = 8080
  privacy                = "private"
  https_connections_only = true
  private_network_id     = scaleway_vpc_private_network.main.id

  cpu_limit          = 280
  memory_limit_bytes = 512000000
  min_scale          = 0
  max_scale          = 1
  timeout            = 600

  secret_environment_variables = {
    DATABASE_URL = local.database_url.import
  }

  startup_probe {
    http {
      path = "/healthz"
    }
    failure_threshold = 12
    interval          = "5s"
    timeout           = "1s"
  }

  lifecycle {
    ignore_changes = [image]
  }
}

resource "scaleway_container_trigger" "nightly_import" {
  name         = "natlig-import"
  container_id = scaleway_container.import.id

  destination_config {
    http_path   = "/import"
    http_method = "post"
  }

  cron {
    schedule = "15 3 * * *"
    timezone = "Europe/Copenhagen"
  }
}
