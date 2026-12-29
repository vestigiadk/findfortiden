# Fortidsminder

En online guide til Danmarks fortidsminder for historieinteresserede, der vil ud og opleve de fysiske spor af Danmarks fortid. Kortet er guidens omdrejningspunkt.

Projektet er i sin indledende fase, og der er endnu ingen kode.

## Datakilder

Opgjort 29. december 2026.

### Fund og Fortidsminder (Slots- og Kulturstyrelsen)

- **WFS:** `https://kulturarv.slks.dk/api/ows/ff/wfs`. Dokumenteret og uden nøgle. Laget `ff:lokalitet_beskyttet` har 35.230 beskyttede fortidsminder med stednavn, anlægstype, datering og punkt. Et svar rummer højst 10.000 poster, så der skal pagineres.
- **JSON:API:** `https://kulturarv.slks.dk/api/ff`. Bruges af styrelsens eget Kulturarvskort, men er ikke nævnt i deres udviklervejledning og kan derfor ændre sig uden varsel. Her ligger formidlingstekster, seværdighedskategorier og fotos.
- **Nationale seværdigheder:** 415 fortidsminder, heraf 412 med formidlingstekst og 249 med mindst ét offentligt foto.

Styrelsen [skriver](https://slks.dk/omraader/kulturarv/databaserne/rettigheder-til-data/), at al dokumentation, herunder fotos, er udgivet under CC BY-NC-ND 4.0: kreditering, ikke-kommerciel brug og ingen bearbejdelse. Data og fotos fra styrelsen lægges derfor ikke i dette repo.

### Wikimedia

Wikidata-egenskaben [P3596](https://www.wikidata.org/wiki/Property:P3596) kobler emner til Fund og Fortidsminder. 630 af de koblede emner har et billede. Licens og kreditering skal aflæses for hvert enkelt billede på Wikimedia Commons.

### OpenStreetMap

Kortgrundlaget er OpenStreetMap, som altid skal krediteres synligt på kortet. OSMF's egne tile-servere har en [brugspolitik](https://operations.osmfoundation.org/policies/tiles/), der blandt andet forbyder masse- og offlinedownload.
