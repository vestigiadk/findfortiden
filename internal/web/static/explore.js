// @ts-check
import { Popup, LngLatBounds } from "/static/vendor/maplibre-gl/maplibre-gl.mjs";
import { createMap } from "/static/map.js";

const form = /** @type {HTMLFormElement} */ (document.getElementById("search"));
const results = /** @type {HTMLElement} */ (document.getElementById("results"));
const inView = /** @type {HTMLInputElement} */ (document.getElementById("inview"));
/** @type {HTMLElement} */ (document.getElementById("inview-label")).hidden = false;

const DENMARK = [[7.9, 54.5], [15.3, 57.8]];
const hadPosition = location.hash.length > 1;
const map = createMap({ bounds: DENMARK, hash: true });
const mapLoaded = new Promise((resolve) => map.once("load", resolve));

function filters() {
  const params = new URLSearchParams();
  for (const [key, value] of new FormData(form)) if (value) params.set(key, String(value));
  return params;
}

/** @type {AbortController | undefined} */
let listRequest;
async function updateList(page = "1") {
  listRequest?.abort();
  const request = (listRequest = new AbortController());
  const params = filters();
  if (inView.checked) {
    const b = map.getBounds();
    params.set("bbox", [b.getWest(), b.getSouth(), b.getEast(), b.getNorth()].map((n) => n.toFixed(5)).join(","));
  }
  params.set("side", page);
  try {
    const res = await fetch("/resultater?" + params, { signal: request.signal });
    if (!res.ok) throw new Error(String(res.status));
    results.innerHTML = await res.text(); // Serveren escaper alle værdier.
  } catch (err) {
    if (!request.signal.aborted) results.textContent = "Listen kunne ikke hentes. Prøv igen.";
  }
}

/** @type {AbortController | undefined} */
let pointRequest;
async function updatePoints(fit = true) {
  pointRequest?.abort();
  const request = (pointRequest = new AbortController());
  const params = filters();
  try {
    const res = await fetch("/punkter.geojson?" + params, { signal: request.signal });
    if (!res.ok) throw new Error(String(res.status));
    const data = await res.json();
    await mapLoaded;
    if (request.signal.aborted) return;
    /** @type {any} */ (map.getSource("monuments")).setData(data);
    if (fit && params.size && data.features.length) {
      const bounds = new LngLatBounds();
      for (const f of data.features) bounds.extend(f.geometry.coordinates);
      map.fitBounds(bounds, { padding: 50, maxZoom: 14 });
    }
  } catch (err) {
    if (!request.signal.aborted) console.error("Punkterne kunne ikke hentes", err);
  }
}

function filtersChanged() {
  const query = filters().toString();
  history.replaceState(null, "", (query ? "?" + query : "/") + location.hash);
  updatePoints();
  updateList();
}

let timer = 0;
form.addEventListener("input", (e) => {
  if (e.target === inView) return void updateList();
  clearTimeout(timer);
  timer = window.setTimeout(filtersChanged, 300);
});
form.addEventListener("submit", (e) => {
  e.preventDefault();
  clearTimeout(timer);
  filtersChanged();
});
results.addEventListener("click", (e) => {
  const link = /** @type {HTMLElement} */ (e.target).closest(".pages a");
  if (!link) return;
  e.preventDefault();
  updateList(new URL(/** @type {HTMLAnchorElement} */ (link).href).searchParams.get("side") ?? "1");
  results.scrollIntoView({ block: "nearest" });
});

/** @param {any} feature */
function popupContent(feature) {
  const p = feature.properties;
  const box = document.createElement("div");
  const link = document.createElement("a");
  link.href = "/fortidsminde/" + p.id;
  link.textContent = p.name ?? p.navn; // De gamle feltnavne findes, indtil næste import.
  const text = document.createElement("p");
  text.textContent = `${p.type} · ${p.period ?? p.periode}`;
  box.append(link, text);
  return box;
}

map.on("load", () => {
  map.addSource("monuments", {
    type: "geojson",
    data: { type: "FeatureCollection", features: [] },
    cluster: true,
    clusterRadius: 45,
    clusterMaxZoom: 12,
  });
  map.addLayer({
    id: "clusters", type: "circle", source: "monuments", filter: ["has", "point_count"],
    paint: {
      "circle-color": "#9c3d1e", "circle-opacity": 0.85, "circle-stroke-color": "#fff", "circle-stroke-width": 1.5,
      "circle-radius": ["step", ["get", "point_count"], 13, 50, 17, 500, 22, 2000, 28],
    },
  });
  map.addLayer({
    id: "cluster-count", type: "symbol", source: "monuments", filter: ["has", "point_count"],
    layout: { "text-field": ["to-string", ["get", "point_count"]], "text-font": ["sans-serif"], "text-size": 12, "text-allow-overlap": true },
    paint: { "text-color": "#fff" },
  });
  map.addLayer({
    id: "points", type: "circle", source: "monuments", filter: ["!", ["has", "point_count"]],
    paint: { "circle-color": "#9c3d1e", "circle-radius": 6, "circle-stroke-color": "#fff", "circle-stroke-width": 1.5 },
  });
  map.on("click", "clusters", async (e) => {
    const f = /** @type {any} */ (e.features?.[0]);
    const zoom = await /** @type {any} */ (map.getSource("monuments")).getClusterExpansionZoom(f.properties.cluster_id);
    map.easeTo({ center: f.geometry.coordinates, zoom });
  });
  map.on("click", "points", (e) => {
    const f = /** @type {any} */ (e.features?.[0]);
    new Popup({ offset: 8 }).setLngLat(f.geometry.coordinates).setDOMContent(popupContent(f)).addTo(map);
  });
  for (const layer of ["clusters", "points"]) {
    map.on("mouseenter", layer, () => { map.getCanvas().style.cursor = "pointer"; });
    map.on("mouseleave", layer, () => { map.getCanvas().style.cursor = ""; });
  }
  map.on("moveend", () => { if (inView.checked) updateList(); });
  updateList();
});
updatePoints(!hadPosition); // Hentes, mens kortet indlæses.
