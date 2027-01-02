import type { AddProtocolAction } from "maplibre-gl";
import { PMTiles, type Source } from "pmtiles";

// Kortet ligger som to filer i vores egen bucket hos Scaleway, se infra/kort.sh. Ved udvikling går det gennem Vite.
const bucket = import.meta.env.DEV ? `${window.location.origin}/kort` : "https://findfortiden-kort.s3.fr-par.scw.cloud";
/** Bruges kun, hvis aktuel.json ikke kan hentes, og der ikke er gemt noget kort. Filerne med denne dato må ikke slettes. */
const fallback = "20270101";
type FileName = "omkring" | "danmark";
type Files = Record<FileName, PMTiles>;

/** Chrome henter kun én del af en fil ad gangen, når svarene skal i browserens eget lager. Uden det går det dobbelt så hurtigt. */
const past = (address: string): Source => ({
  getKey: () => address,
  getBytes: async (offset, length, signal) => {
    const r = await fetch(address, { cache: "no-store", signal, headers: { Range: `bytes=${offset}-${offset + length - 1}` } });
    if (r.status !== 206) throw new Error(`Kortet svarede ${r.status}`);
    return { data: await r.arrayBuffer() };
  },
});

const mapCaches = async () => ("caches" in window ? (await caches.keys()).filter((name) => name.startsWith("kort-")).sort() : []);

/** Datoen på det nyeste kort. Det månedlige job skifter den, når de nye filer er på plads. */
async function findVersion() {
  try {
    const r = await fetch(`${bucket}/aktuel.json`, { cache: "no-store", signal: AbortSignal.timeout(5000) });
    const { version } = (await r.json()) as { version?: unknown };
    if (r.ok && typeof version === "string" && /^\d{8}$/.test(version)) return version;
  } catch { /* Uden net bruger vi det kort, der allerede er gemt. */ }
  return (await mapCaches().catch(() => [])).at(-1)?.replace("kort-", "") ?? fallback;
}

/** Samme udgave, så længe siden er åben, så fliserne passer sammen. */
let opened: Promise<{ files: Files; filesToKeep: Files; mapCache: string }> | undefined;
const open = () => (opened ??= findVersion().then((version) => {
  const address = (name: FileName) => `${bucket}/${name}-${version}.pmtiles`;
  return {
    files: { omkring: new PMTiles(address("omkring")), danmark: new PMTiles(address("danmark")) },
    filesToKeep: { omkring: new PMTiles(past(address("omkring"))), danmark: new PMTiles(past(address("danmark"))) },
    // Lageret med kortet omkring gemte og besøgte steder. Fyldes af offline.ts, og sw.js lader navne med »kort-« være.
    mapCache: `kort-${version}`,
  };
}));

/** F.eks. »danmark/15/17400/10200«. Bruges både i kortets stil og som nøgle i lageret. */
type Tile = `${FileName}/${number}/${number}/${number}`;
const keyOf = (tile: string) => `/kort/${tile}`;

async function fetchTile(from: Files, tile: string, signal?: AbortSignal) {
  const [name, z, x, y] = tile.split("/");
  const r = await from[name as FileName].getZxy(Number(z), Number(x), Number(y), signal);
  return r?.data ?? new ArrayBuffer(0); // Der er ingen flise, hvor der ikke er noget at tegne.
}

/** Henter en flise til kortet, helst fra lageret, så den også findes uden net. */
export const loadTile: AddProtocolAction = async ({ url }, { signal }) => {
  const tile = url.replace("kort://", "");
  // Et ældre gemt kort bruges, til det nye er på plads. Så virker det også uden net imens.
  const kept = "caches" in window ? await caches.match(keyOf(tile)).catch(() => undefined) : undefined;
  return { data: kept ? await kept.arrayBuffer() : await fetchTile((await open()).files, tile, signal) };
};

function at(lon: number, lat: number, z: number): [number, number] {
  const n = 2 ** z;
  return [Math.floor(((lon + 180) / 360) * n), Math.floor(((1 - Math.asinh(Math.tan((lat * Math.PI) / 180)) / Math.PI) / 2) * n)];
}
const numbers = (from: number, to: number) => Array.from({ length: to - from + 1 }, (_, i) => from + i);
const names = (z: number): FileName[] => (z <= 8 ? ["omkring", "danmark"] : ["danmark"]);
const grid = (z: number, [x0, y0]: [number, number], [x1, y1]: [number, number]) =>
  numbers(x0, x1).flatMap((x) => numbers(y0, y1).flatMap((y) => names(z).map((name): Tile => `${name}/${z}/${x}/${y}`)));

/** Hele landet i grove træk. */
const overview = numbers(0, 7).flatMap((z) => grid(z, at(6.5, 58.2, z), at(15.5, 54, z)));

/** Kortet omkring et sted: helt tæt på godt en kilometer til hver side, og længere ud, jo mere man zoomer ud. */
const around = ({ lon, lat }: Place) => numbers(8, 15).flatMap((z) => {
  const [x, y] = at(lon, lat, z), k = z === 15 ? 2 : 1;
  return grid(z, [x - k, y - k], [x + k, y + k]);
});

export type Place = { lon: number; lat: number };

/** Lægger kortet omkring stederne i lageret og fjerner resten. Stopper, når `stop` siger til. */
export async function keepMap(places: Place[], stop: () => boolean) {
  const wanted = new Set<string>([...overview, ...places.flatMap(around)].map(keyOf));
  const { filesToKeep, mapCache } = await open();
  const cache = await caches.open(mapCache);
  for (const request of await cache.keys()) if (!wanted.delete(new URL(request.url).pathname)) await cache.delete(request);
  const missing = [...wanted];
  const next = async () => {
    for (let key = missing.shift(); key && !stop(); key = missing.shift()) await cache.put(key, new Response(await fetchTile(filesToKeep, key.replace("/kort/", ""))));
  };
  await Promise.all([next(), next(), next(), next(), next(), next()]);
  if (stop()) return;
  // Et ældre kort må først forsvinde, når det nye er på plads.
  for (const name of await mapCaches()) if (name !== mapCache) await caches.delete(name);
}
