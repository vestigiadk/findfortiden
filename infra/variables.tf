variable "state_passphrase" {
  description = "Nøglefrase til kryptering af state og planfiler. Går den tabt, kan state ikke læses."
  type        = string
  sensitive   = true
}

variable "image" {
  description = "Fuld image-reference med tag eller digest. Containeren oprettes først, når den er sat."
  type        = string
  default     = null
}

variable "container_privacy" {
  description = "Skal være private, indtil licensen til styrelsens data er afklaret."
  type        = string
  default     = "private"

  validation {
    condition     = contains(["private", "public"], var.container_privacy)
    error_message = "Brug private eller public."
  }
}
