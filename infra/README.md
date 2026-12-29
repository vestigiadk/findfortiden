# Infrastruktur

OpenTofu-opsætning til Scaleway, region `fr-par`: privat container registry, PostgreSQL på et Private Network og to serverless containere, der skalerer til nul: webserveren og den natlige import.

## Første gang

Kræver `tofu`, `scw` og en scw-profil ved navn `fortidsminder` med projektet Fortidsminder som standard.

1. Opret bucketen til state:

   ```sh
   scw -p fortidsminder object bucket create vestigia-fortidsminder-tofu-state enable-versioning=true region=fr-par
   ```

2. Lav en lang, tilfældig nøglefrase, og gem den i en password manager. Går den tabt, kan state ikke læses. Læg den derefter i nøgleringen; kommandoen spørger efter den:

   ```sh
   security add-generic-password -a "$USER" -s fortidsminder-tofu-state -w
   ```

## Brug

```sh
source env.sh
tofu init
tofu plan -out=prod.tfplan
tofu apply prod.tfplan
```

Containeren oprettes først, når variablen `image` er sat. Den er privat, indtil licensen til Slots- og Kulturstyrelsens data er afklaret.

Første deploy sker i denne rækkefølge:

1. `apply` uden `image` opretter registry, netværk og database.
2. Push et image, og kør `apply` med `-var image=...`.
3. Kør importen én gang, så tabellerne bliver oprettet.
4. Kør `plan` og `apply` igen. Webserverens læseadgang gælder først de nye tabeller, når rettigheden er synkroniseret.

## Pris

Databasen koster penge hele døgnet, også uden trafik. `DB-DEV-S` i `fr-par` stod 29. december 2026 til 0,0136 EUR pr. time for noden og 0,0020 EUR pr. time for administration i Scaleways offentlige priskatalog, i alt ca. 11,40 EUR pr. måned (730 timer) før eventuel lagring, backup og moms.
