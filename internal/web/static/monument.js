// @ts-check
import { Marker } from "/static/vendor/maplibre-gl/maplibre-gl.mjs";
import { createMap } from "/static/map.js";

const el = /** @type {HTMLElement} */ (document.getElementById("map"));
/** @type {[number, number]} */
const center = [Number(el.dataset.lon), Number(el.dataset.lat)];
const map = createMap({ center, zoom: 14 });
new Marker({ color: "#9c3d1e" }).setLngLat(center).addTo(map);
