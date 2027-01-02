import { useSyncExternalStore } from "react";
import { type Marked, readMine, subscribeMine } from "./mine";
import { keepMap, type Place } from "./tiles";

// Samme navne som i sw.js.
const savedCache = "gemte-1";
const dataCache = "data-1";
const week = 7 * 24 * 3600 * 1000;
/** Kortet fylder 2-5 MB pr. sted, så ikke alle får det med. */
const maxPlacesOnMap = 50;

type Native = { Capacitor?: { isNativePlatform?: () => boolean } };
/** Appen er en skal om guiden og skal kunne åbnes uden net, også før man har gemt noget. */
export const isApp = () => !!(window as Native).Capacitor?.isNativePlatform?.();

const pathOf = (id: string) => `/api/v1/monuments/${id}`;

const latestFirst = (marked: Marked) => Object.entries(marked).sort(([, a], [, b]) => Date.parse(b) - Date.parse(a)).map(([id]) => id);
/** Brugerens steder. De gemte først, for dem er man på vej til, og så de besøgte. */
const ownPlaces = () => { const { gemt, besoegt } = readMine(); return [...new Set([...latestFirst(gemt), ...latestFirst(besoegt)])]; };

/** Gør de gemte og besøgte steder tilgængelige uden net og fjerner dem, der ikke er det længere. */
async function update() {
  const wanted = new Set(ownPlaces().map(pathOf));
  if (!wanted.size && !isApp()) {
    const registration = await navigator.serviceWorker.getRegistration();
    // Er den ved at blive lagt ind, ville den ellers fylde lageret igen bagefter.
    const worker = registration?.installing;
    if (worker) await new Promise<void>((done) => {
      const check = () => { if (worker.state !== "installing") done(); };
      worker.addEventListener("statechange", check);
      check();
    });
    await registration?.unregister();
    await navigator.locks.request("lager", async () => { for (const name of await caches.keys()) await caches.delete(name); });
    return;
  }
  const registration = await navigator.serviceWorker.register("/sw.js");
  const { active } = registration;
  if (active && !(await caches.has(dataCache))) await new Promise((done) => {
    const { port1, port2 } = new MessageChannel();
    port1.onmessage = done;
    setTimeout(done, 20_000); // Svarer den ikke, prøver vi igen næste gang.
    active.postMessage("fyld", [port2]);
  });
  const cache = await caches.open(savedCache);
  for (const request of await cache.keys()) if (!wanted.has(new URL(request.url).pathname)) await cache.delete(request);
  const missing: string[] = [];
  for (const path of wanted) {
    const kept = await cache.match(path);
    if (!kept || Date.now() - Date.parse(kept.headers.get("Date") ?? "") > week) missing.push(path);
  }
  const next = async () => {
    for (let path = missing.shift(); path; path = missing.shift()) {
      const r = await fetch(path);
      if (r.ok) await cache.put(path, r);
      else if (r.status === 404) await cache.delete(path);
    }
  };
  await Promise.all([next(), next(), next(), next()]);

  const onMap = ownPlaces().slice(0, maxPlacesOnMap);
  const places = await Promise.all(onMap.map(async (id): Promise<Place | undefined> => (await cache.match(pathOf(id)))?.json()));
  // Ændrer stederne sig imens, begynder vi forfra med det samme.
  await keepMap(places.filter((p) => p !== undefined), () => again);
}

let running = false, again = false;
async function run() {
  again = true;
  if (running) return;
  running = true;
  // Uden net eller plads prøver vi igen næste gang.
  while (again) { again = false; await update().catch(() => undefined); }
  running = false;
}

export function startOffline() {
  if (!import.meta.env.PROD || !("serviceWorker" in navigator) || !("caches" in window) || !("locks" in navigator)) return;
  let before = ownPlaces().join();
  subscribeMine(() => { const now = ownPlaces().join(); if (now !== before) { before = now; void run(); } });
  window.addEventListener("online", () => void run());
  void run();
}

const subscribe = (f: () => void) => {
  window.addEventListener("online", f);
  window.addEventListener("offline", f);
  return () => { window.removeEventListener("online", f); window.removeEventListener("offline", f); };
};
/** Falsk betyder, at der helt sikkert ikke er net. Sand kan også være en forbindelse, der ikke virker. */
export const useOnline = () => useSyncExternalStore(subscribe, () => navigator.onLine);
