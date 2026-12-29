terraform {
  required_version = ">= 1.10"

  required_providers {
    scaleway = {
      source  = "scaleway/scaleway"
      version = "~> 2.96"
    }
    random = {
      source  = "hashicorp/random"
      version = "~> 3.6"
    }
  }

  # Bucketen oprettes én gang uden for OpenTofu, se README.md.
  # Adgangsnøgler læses fra AWS_ACCESS_KEY_ID og AWS_SECRET_ACCESS_KEY.
  backend "s3" {
    bucket                      = "vestigia-fortidsminder-tofu-state"
    key                         = "prod.tfstate"
    region                      = "fr-par"
    endpoints                   = { s3 = "https://s3.fr-par.scw.cloud" }
    use_path_style              = true
    use_lockfile                = true
    skip_credentials_validation = true
    skip_region_validation      = true
    skip_requesting_account_id  = true
    skip_metadata_api_check     = true
  }

  encryption {
    key_provider "pbkdf2" "main" {
      passphrase = var.state_passphrase
    }

    method "aes_gcm" "main" {
      keys = key_provider.pbkdf2.main
    }

    state {
      method   = method.aes_gcm.main
      enforced = true
    }

    plan {
      method   = method.aes_gcm.main
      enforced = true
    }
  }
}

# Nøgler og projekt læses fra scw's konfigurationsfil eller SCW_*-variabler.
provider "scaleway" {
  region = "fr-par"
  zone   = "fr-par-1"
}
