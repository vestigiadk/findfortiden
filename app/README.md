# Appen

En tynd skal om [findfortiden.dk](https://findfortiden.dk/), lavet med [Capacitor](https://capacitorjs.com/). Ændringer på siden slår igennem i appen uden en ny udgave. Brug uden net ligger i sidens egen service worker (`frontend/src/sw.js`).

GitHub bygger Android-appen, når noget her ændres (`.github/workflows/app.yml`), og prøver den i en emulator. Prøveudgaven ligger som `find-fortiden-android` under kørslen. Den er signeret med en tilfældig nøgle, så fjern den gamle fra telefonen, før du installerer en ny.

Med Java 21 og Android SDK kan den også bygges selv:

```sh
npm ci && npm run sync
cd android && ./gradlew assembleDebug
```
