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
