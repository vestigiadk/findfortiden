# Infrastruktur

OpenTofu-opsætning til Scaleway, region `fr-par`: privat container registry, PostgreSQL på et Private Network og to serverless containere: webserveren, der altid har én instans kørende, og den natlige import, der skalerer til nul.

## Første gang

Projektet hed først Fortidsminder. Navnet bruges stadig hos Scaleway, fordi containernes adresser og navnet på imagene følger med det.

Kræver `tofu`, `scw` og en scw-profil ved navn `fortidsminder` med projektet Fortidsminder som standard.

1. Opret bucketen til state:

   ```sh
   scw -p fortidsminder object bucket create vestigia-fortidsminder-tofu-state enable-versioning=true region=fr-par
   ```

2. Lav en lang, tilfældig nøglefrase, og gem den i en password manager. Går den tabt, kan state ikke læses. Læg den derefter i nøgleringen; kommandoen spørger efter den:

   ```sh
   security add-generic-password -a "$USER" -s fortidsminder-tofu-state -w
   ```

3. Opret en API-nøgle på [Datafordeler Administration](https://portal.datafordeler.dk/hjem), og læg den i nøgleringen. Den gælder i to år:

   ```sh
   security add-generic-password -U -a findfortiden -s datafordeler-api-key -w
   ```

4. Opret en Project API token hos [Lettermint](https://app.lettermint.co/), og læg den i nøgleringen. Uden den er konti slået fra:

   ```sh
   security add-generic-password -U -a findfortiden -s lettermint-api-key -w
   ```

## Brug

```sh
source env.sh
tofu init
tofu plan -out=prod.tfplan
tofu apply prod.tfplan
```

`env.sh`, `import.sh` og `kort.sh` stopper, hvis mappen mangler commits fra `main` på GitHub. Kør `source env.sh` igen, hvis der er gået tid, før du kører `plan`.

OpenTofu styrer alt undtagen, hvilken version containerne kører. Det gør CI, se nedenfor. Webserveren er offentlig, og import-containeren er privat.

Når alt oprettes fra bunden, skal der ligge et image i registryet, før containerne kan oprettes:

1. Kør `tofu apply -target=scaleway_registry_namespace.main`, og push et image som `app:latest`.
2. Kør `plan` og `apply`, og ret adresser og id'er i `import.sh` og `scripts/deploy.sh`.
3. Kør `./import.sh`, så tabellerne bliver oprettet.
4. Kør `plan` og `apply` igen. Webserverens læseadgang gælder først de nye tabeller, når rettigheden er synkroniseret.

## Testkonto til Apple og Google

App-butikkernes testere kan ikke få engangskoden på mail, og Google kræver et login, der altid virker. Testkontoen `app-test@findfortiden.dk` har derfor en fast kode på seks tilfældige cifre. Den virker ikke til andre konti. Koden ligger i nøgleringen og skal også stå i Play Console og App Store Connect:

```sh
printf 'add-generic-password -U -a findfortiden -s findfortiden-review-code -w %06d\n' "$(jot -r 1 0 999999)" | security -i
```

Kør så `source env.sh`, `plan` og `apply`. Fjern koden fra nøgleringen, og kør de samme kommandoer igen for at slå adgangen fra.

## Opdatering af data

```sh
./import.sh
```

Scriptet kræver Go og en særskilt nøgle, der kun kan kalde private containere. Den udløber 29. december 2027. Læg den i nøgleringen første gang og efter en udskiftning:

```sh
key="$(tofu output -raw upload_secret_key)" &&
  printf 'add-generic-password -U -a "%s" -s fortidsminder-upload -w "%s"\n' "$USER" "$key" | security -i
unset key
```

Det henter data fra Slots- og Kulturstyrelsen på din egen maskine og sender dem til import-containeren, for Scaleway kan ikke nå `kulturarv.slks.dk`. En fejlet import ændrer ikke de nuværende data.

GitHub Actions kører scriptet hver mandag med `.github/workflows/import.yml`. Styrelsen kan nås fra GitHubs maskiner hos Azure, men ikke fra dem hos Amazon, så workflowet prøver op til fire gange på hver sin maskine. Start det i hånden med `gh workflow run import.yml`. Workflowet har sin egen nøgle, som ligger i miljøet `import`, som kun `main` kan bruge. Nøglen udløber 29. december 2027. Efter en udskiftning lægges den i GitHub sådan:

```sh
key="$(tofu output -raw github_import_secret_key)" &&
  printf '%s' "$key" | gh secret set SCW_IMPORT_SECRET_KEY --env import --repo vestigiadk/findfortiden
unset key
```

`.github/workflows/data.yml` fejler, når data på siden er over 10 dage gamle. GitHub slår begge workflows fra, hvis der ikke sker noget i repoet i 60 dage. Slå dem til igen med `gh workflow enable`.

## Opdatering af kortet

```sh
./kort.sh
```

GitHub Actions kører scriptet den 3. i hver måned med `.github/workflows/kort.yml`. Start det i hånden med `gh workflow run kort.yml`. På din egen maskine kræver det Go, `jq` og `scw`.

Det henter gårsdagens kortdata for Danmark (ca. 730 MB) og nabolandene (ca. 70 MB) fra Protomaps og lægger dem i bucketen `findfortiden-kort`. Først når filerne er hele, har de lag, stilen bruger, og ikke er blevet meget mindre, skifter scriptet datoen i `aktuel.json`. Guiden læser datoen, når den åbnes, så der skal ikke udrulles noget.

Workflowet har sin egen nøgle i miljøet `kort`, som kun `main` kan bruge. Nøglen kan kun skrive filer, og en policy holder den ude af bucketen med state. En ny bucket i projektet skal have sin egen policy. Nøglen udløber 29. december 2027. Efter en udskiftning lægges den i GitHub sådan:

```sh
id="$(tofu output -raw map_access_key)" && key="$(tofu output -raw map_secret_key)" &&
  printf '%s' "$id" | gh secret set SCW_MAP_ACCESS_KEY --env kort --repo vestigiadk/findfortiden &&
  printf '%s' "$key" | gh secret set SCW_MAP_SECRET_KEY --env kort --repo vestigiadk/findfortiden
unset id key
```

Gå tilbage til et ældre kort ved at lægge en `aktuel.json` med den gamle dato i bucketen. Gamle filer slettes ikke af sig selv. Lad den nyeste forrige udgave ligge, for åbne faner bruger den stadig, og slet aldrig den dato, der står som `fallback` i `frontend/src/tiles.ts`.

## Overvågning

[Phare](https://app.phare.io) kalder siden udefra og giver besked, når den er nede. Tjekket er sat op i hånden:

- `GET https://findfortiden.dk/api/v1/meta` hvert 5. minut med 30 sekunders timeout. Adressen henter fra databasen; det gør `/healthz` ikke.
- Svaret skal have status 200 og indeholde `"total":`.
- Der tjekkes fra Frankfurt, Paris, Stockholm og Seattle. Mindst to af dem skal melde fejl, og fejlen skal bekræftes to gange.
- Der gives besked på mail og Ntfy, når siden går ned, og når den er oppe igen, og på mail 25 dage før certifikatet udløber.

Phare venter også et livstegn fra den ugentlige import, `Ugentlig dataimport`, og fra det månedlige kortjob, `Månedlig kortopdatering`. Der gives besked, når importen er mere end et døgn forsinket, eller kortet mere end to. Det fanger også, hvis GitHub har slået workflowene fra. Adresserne virker som adgangskoder og ligger i GitHubs miljøer som `PHARE_IMPORT_HEARTBEAT` i `import` og `PHARE_MAP_HEARTBEAT` i `kort`. På gratisplanen sættes et heartbeat på pause efter 72 timer uden livstegn; slå det til igen hos Phare.

[Statussiden](https://findfortiden.status.phare.io) er offentlig, men kun på engelsk, så guiden linker ikke til den. Slet hændelsen hos Phare efter en test, ellers står den der som et nedbrud.

Afprøv alarmerne ved midlertidigt at ændre den tekst, svaret skal indeholde. Den 2. januar 2027 kom beskeden efter ca. 5 minutter. Ntfy-emnets navn virker som en adgangskode og må ikke stå her.

Metrikker og logs fra containerne og databasen ligger i Scaleways Cockpit. Åbn Grafana fra [Cockpit i konsollen](https://console.scaleway.com/cockpit/overview), og log ind med Scaleway-kontoen. Dashboardene ligger i mappen Scaleway. Metrikker gemmes i 31 dage og logs i 7.

## Pris

Databasen koster penge hele døgnet, også uden trafik. `DB-DEV-S` i `fr-par` stod 29. december 2026 til 0,0136 EUR pr. time for noden og 0,0020 EUR pr. time for administration i Scaleways offentlige priskatalog, i alt ca. 11,40 EUR pr. måned (730 timer) før eventuel lagring, backup og moms.

Kortfilerne fylder ca. 0,8 GB pr. udgave og koster omkring 1 cent om måneden at opbevare. Trafik ud af bucketen er gratis op til 75 GB om måneden og koster derefter 0,01 EUR pr. GB. Et besøg henter omkring 4 MB kort.

Metrikker og logs er gratis, så længe de kun gemmes i standardperioden.

## Udrulning fra GitHub Actions

Når noget flettes til `main`, og testene er grønne, pusher CI et image til `rg.fr-par.scw.cloud/vestigia-fortidsminder/app` med commit-id'et som tag. Derefter udruller CI det til begge containere med `scripts/deploy.sh`. Til sidst skal forsiden svare og en søgning finde noget, ellers fejler udrulningen. Den rulles ikke tilbage af sig selv.

Rul tilbage ved at køre scriptet med en ældre version. Næste fletning til `main` udruller den nyeste igen:

```sh
SCW_SECRET_KEY="$(scw -p fortidsminder config get secret-key)" ../scripts/deploy.sh <commit-id>
```

CI har to nøgler, som udløber 29. december 2027. Den ene har kun adgang til container registry. Den anden kan ændre containere og ligger i miljøet `production`, som kun `main` kan bruge. Efter en udskiftning lægges de i GitHub sådan:

```sh
key="$(tofu output -raw ci_registry_secret_key)" &&
  printf '%s' "$key" | gh secret set SCW_REGISTRY_SECRET_KEY --repo vestigiadk/findfortiden
key="$(tofu output -raw deploy_secret_key)" &&
  printf '%s' "$key" | gh secret set SCW_DEPLOY_SECRET_KEY --env production --repo vestigiadk/findfortiden
unset key
```
