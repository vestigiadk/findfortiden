# Appen

En tynd skal om [findfortiden.dk](https://findfortiden.dk/), lavet med [Capacitor](https://capacitorjs.com/). Ændringer på siden slår igennem i appen uden en ny udgave. Brug uden net ligger i sidens egen service worker (`frontend/src/sw.js`).

GitHub bygger Android- og iPhone-appen, når noget her ændres (`.github/workflows/app.yml`), og prøver dem i en emulator og en simulator. Prøveudgaven til Android ligger som `find-fortiden-android` under kørslen. Den er signeret med en tilfældig nøgle, så fjern den gamle fra telefonen, før du installerer en ny.

Med Java 21 og Android SDK kan den også bygges selv:

```sh
npm ci && npm run sync
cd android && ./gradlew assembleDebug
```

Til iPhone kræver det Xcode: `npm ci && npm run sync:ios`, og åbn så `ios/App/App.xcodeproj`.

## TestFlight

`gh workflow run testflight.yml` bygger iPhone-appen fra `main`, signerer den og sender den til TestFlight. Nøglen til App Store Connect ligger som `ASC_KEY`, `ASC_KEY_ID` og `ASC_ISSUER_ID` i miljøet `appstore` på GitHub, som kun `main` har adgang til.
