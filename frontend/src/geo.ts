import type { MapRef } from "@vis.gl/react-maplibre";

export type Position = { lon: number; lat: number };

export const denmark: [[number, number], [number, number]] = [[7.9, 54.5], [15.3, 57.8]];

/** Læser et kortudsnit fra adressen, skrevet som #zoom/bredde/længde. */
export function readView(hash: string) {
  const [zoom, latitude, longitude] = hash.slice(1).split("/").map(Number);
  const valid = [zoom, latitude, longitude].every(Number.isFinite) && Math.abs(latitude!) <= 85 && Math.abs(longitude!) <= 180;
  return valid ? { zoom: zoom!, latitude: latitude!, longitude: longitude! } : undefined;
}

/** Afstand i meter (haversine). */
export function distance(a: Position, b: Position): number {
  const rad = Math.PI / 180;
  const h = Math.sin(((b.lat - a.lat) * rad) / 2) ** 2 +
    Math.cos(a.lat * rad) * Math.cos(b.lat * rad) * Math.sin(((b.lon - a.lon) * rad) / 2) ** 2;
  return 2 * 6371008.8 * Math.asin(Math.sqrt(h));
}

const number = new Intl.NumberFormat("da-DK", { maximumFractionDigits: 1 });
export const formatCount = (n: number) => new Intl.NumberFormat("da-DK").format(n);
export const formatDistance = (m: number) =>
  m < 950 ? `${Math.max(10, Math.round(m / 10) * 10)} m` : `${number.format(m < 9950 ? m / 1000 : Math.round(m / 1000))} km`;

/** Skriver kortudsnittet i adressen uden at lave et nyt trin i historikken. */
/** Udsnittet i den adresse, man kom med. Et klik på et link fjerner det, og kortet kan stadig være ved at blive hentet. */
export const firstHash = window.location.hash;

export function writeView(map: MapRef | null) {
  if (!map) return;
  const { lat, lng } = map.getCenter();
  const { pathname, search } = window.location;
  window.history.replaceState(window.history.state, "", `${pathname}${search}#${map.getZoom().toFixed(1)}/${lat.toFixed(4)}/${lng.toFixed(4)}`);
}

export const at = (f: { geometry: { coordinates: number[] } }): Position => ({ lon: f.geometry.coordinates[0]!, lat: f.geometry.coordinates[1]! });
