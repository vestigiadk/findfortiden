variable "lettermint_token" {
  description = "Nøgle til at sende mails med Lettermint. Uden den er konti slået fra."
  type        = string
  sensitive   = true
  default     = ""
}

variable "review_code" {
  description = "Fast kode til testkontoen, mens Apple eller Google gennemgår appen. Tom slår adgangen fra."
  type        = string
  sensitive   = true
  default     = ""
}

variable "datafordeler_api_key" {
  description = "Nøgle til kortene fra Datafordeleren. Uden den viser guiden kun OpenStreetMap."
  type        = string
  sensitive   = true
}

variable "state_passphrase" {
  description = "Nøglefrase til kryptering af state og planfiler. Går den tabt, kan state ikke læses."
  type        = string
  sensitive   = true
}
