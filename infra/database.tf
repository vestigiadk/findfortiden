resource "scaleway_vpc" "main" {
  name = "fortidsminder"
}

resource "scaleway_vpc_private_network" "main" {
  name   = "fortidsminder"
  vpc_id = scaleway_vpc.main.id
}

resource "random_password" "database" {
  for_each = toset(["import", "web"])

  length           = 40
  min_lower        = 1
  min_upper        = 1
  min_numeric      = 1
  min_special      = 1
  override_special = "!@#%^*()_+-="
}

# Databasen har intet offentligt endpoint.
resource "scaleway_rdb_instance" "main" {
  name              = "fortidsminder"
  engine            = "PostgreSQL-17"
  node_type         = "DB-DEV-S"
  is_ha_cluster     = false
  public_exposition = false

  # Importen opretter udvidelser og skema og bruger derfor instansens første bruger.
  user_name = "import"
  password  = random_password.database["import"].result

  disable_backup            = false
  backup_schedule_frequency = 24
  backup_schedule_retention = 7 # højst så længe, som Cockpit gemmer loggen. Se »Gendannelse« i README.md.

  private_network {
    pn_id       = scaleway_vpc_private_network.main.id
    enable_ipam = true
  }

  lifecycle {
    prevent_destroy = true
  }
}

resource "scaleway_rdb_database" "main" {
  instance_id = scaleway_rdb_instance.main.id
  name        = "fortidsminder"
}

resource "scaleway_rdb_user" "web" {
  instance_id = scaleway_rdb_instance.main.id
  name        = "web"
  password    = random_password.database["web"].result
  is_admin    = false
}

resource "scaleway_rdb_privilege" "import" {
  instance_id   = scaleway_rdb_instance.main.id
  database_name = scaleway_rdb_database.main.name
  user_name     = scaleway_rdb_instance.main.user_name
  permission    = "all"
}

resource "scaleway_rdb_privilege" "web" {
  instance_id   = scaleway_rdb_instance.main.id
  database_name = scaleway_rdb_database.main.name
  user_name     = scaleway_rdb_user.web.name
  permission    = "readonly"
}

locals {
  database_url = {
    for user in ["import", "web"] : user => format(
      "postgres://%s:%s@%s:%s/%s?sslmode=require",
      user,
      urlencode(random_password.database[user].result),
      scaleway_rdb_instance.main.private_network[0].ip,
      scaleway_rdb_instance.main.private_network[0].port,
      scaleway_rdb_database.main.name,
    )
  }
}
