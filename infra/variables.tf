variable "state_passphrase" {
  description = "Nøglefrase til kryptering af state og planfiler. Går den tabt, kan state ikke læses."
  type        = string
  sensitive   = true
}
