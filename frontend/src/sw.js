// Får guiden til at virke uden net. Bygges ind i /sw.js af vite.config.ts, som udfylder
// BUILD og SHELL. Slås først til, når man har gemt eller besøgt et sted, se offline.ts.
const shell = `skal-${BUILD}`;
const data = "data-1"; // Kortets punkter og typerne. Skift tallet, hvis svarene ændrer form.
const saved = "gemte-1"; // Detaljerne om gemte og besøgte steder. Fyldes af offline.ts ligesom kortet, der ligger i »kort-…«.
const dataPaths = ["/api/v1/meta", "/api/v1/monuments.geojson"];
const patience = 4000; // Ude i landskabet er dårlig forbindelse værre end ingen.

async function fill(name, paths) {
  const cache = await caches.open(name);
  if (!(await cache.match(paths[0]))) await cache.addAll(paths);
}
const fillAll = () => Promise.all([fill(shell, ["/", ...SHELL]), fill(data, dataPaths)]);

self.addEventListener("install", (e) => e.waitUntil(fillAll()));
// Browseren kan genbruge en service worker, der var ved at blive fjernet. Så er lageret tømt.
self.addEventListener("message", (e) => e.waitUntil(fillAll().catch(() => undefined).then(() => e.ports[0].postMessage("fyldt"))));

self.addEventListener("activate", (e) => e.waitUntil((async () => {
  for (const name of await caches.keys()) if (![shell, data, saved].includes(name) && !name.startsWith("kort-")) await caches.delete(name);
  await self.clients.claim();
})()));

// caches.open ville oprette lageret igen, efter offline.ts har fjernet det.
const look = (cacheName, key) => caches.match(key, { cacheName });

/** Låsen deles med offline.ts, så der ikke skrives, mens lageret bliver fjernet. */
const put = (name, key, r) => navigator.locks.request("lager", async () => {
  if (await caches.has(name)) await (await caches.open(name)).put(key, r);
});

/** Svarer fra nettet, men med det gemte, hvis nettet fejler eller er for langsomt. */
async function fresh(event, name, key, store) {
  const network = fetch(event.request).then(async (r) => {
    if (store && r.ok) event.waitUntil(put(name, key, r.clone()));
    return r;
  });
  event.waitUntil(network.catch(() => undefined));
  const kept = await look(name, key);
  if (!kept) return network;
  const late = new Promise((done) => setTimeout(done, patience, kept));
  return Promise.race([network.then((r) => (r.status >= 500 ? kept : r), () => kept), late]);
}

self.addEventListener("fetch", (e) => {
  const { method, mode, url } = e.request;
  const { origin, pathname, search } = new URL(url);
  if (method !== "GET" || origin !== self.location.origin) return;
  if (pathname.startsWith("/api/")) {
    if (dataPaths.includes(pathname) && !search) e.respondWith(fresh(e, data, pathname, true));
    else if (/^\/api\/v1\/monuments\/\d+$/.test(pathname)) e.respondWith(fresh(e, saved, pathname, false));
  } else if (mode === "navigate") {
    e.respondWith(fresh(e, shell, "/", false));
  } else if (SHELL.includes(pathname)) {
    e.respondWith(look(shell, pathname).then((r) => r ?? fetch(e.request)));
  }
});
