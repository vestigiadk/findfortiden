import type { ExpressionSpecification as Expression, LayerSpecification, StyleSpecification } from "maplibre-gl";

// Vores eget kort, tegnet af OpenStreetMaps data. Det skal hjælpe med at finde vej og ellers holde sig i baggrunden,
// så fortidsminderne står tydeligst. Skov, hede og vand er med, fordi det er dér, de fleste ligger.
type Palette = Record<"land" | "sea" | "forest" | "heath" | "wetland" | "meadow" | "sand" | "town" | "industry" | "building" | "road" | "casing" | "mainRoad" | "mainCasing" | "path" | "rail" | "border" | "text" | "quiet" | "nature" | "water" | "halo", string>;

const light: Palette = {
  land: "#f1f1eb", sea: "#c3d7dc", forest: "#cfdcc5", heath: "#e2dccb", wetland: "#d7e3dc", meadow: "#e6ebdb", sand: "#eee6cf", town: "#e5e3db", industry: "#dfdeda", building: "#d2cfc6",
  road: "#ffffff", casing: "#cfccc1", mainRoad: "#fbf3df", mainCasing: "#c9bd9f", path: "#a08d6d", rail: "#a9aaa6", border: "#9b948c",
  text: "#33413f", quiet: "#5a6764", nature: "#4c6440", water: "#3f6672", halo: "#f6f6f1",
};
const dark: Palette = {
  land: "#222b2a", sea: "#0e1a22", forest: "#283a30", heath: "#33312a", wetland: "#223537", meadow: "#26332d", sand: "#3a362b", town: "#2d3534", industry: "#303636", building: "#3c4543",
  road: "#4a5452", casing: "#171e1d", mainRoad: "#625f51", mainCasing: "#171e1d", path: "#7e745f", rail: "#4c5553", border: "#6d6a64",
  text: "#d3dbd7", quiet: "#9faca8", nature: "#93ac85", water: "#82a9b6", halo: "#151c1b",
};

const kind = (...names: string[]): Expression => ["in", ["get", "kind"], ["literal", names]];
const detail = (...names: string[]): Expression => ["in", ["get", "kind_detail"], ["literal", names]];
/** Bredde eller størrelse efter zoom, som par af zoom og værdi. */
const byZoom = (...stops: number[]) => ["interpolate", ["exponential", 1.5], ["zoom"], ...stops] as unknown as Expression;
// Første navn giver kun tykkelsen eller hældningen, se _fontWeight i MapLibres glyph_manager.ts.
const font = (style: string) => [style, "Hanken Grotesk Variable"];

/** Kilden "omkring" er et groft kort over nabolandene og ligger under "danmark", som slutter ved grænsen. */
function layers(c: Palette): LayerSpecification[] {
  const area = (id: string, color: string, sourceLayer: string, filter?: Expression, more: object = {}): LayerSpecification =>
    ({ id, type: "fill", source: "danmark", "source-layer": sourceLayer, ...(filter && { filter }), paint: { "fill-color": color }, ...more }) as LayerSpecification;
  const road = (id: string, color: string, filter: Expression, width: Expression, minzoom: number, paint: object = {}): LayerSpecification =>
    ({ id, type: "line", source: "danmark", "source-layer": "roads", filter, minzoom, layout: { "line-cap": "round", "line-join": "round" }, paint: { "line-color": color, "line-width": width, ...paint } }) as LayerSpecification;
  const name = (id: string, source: string, sourceLayer: string, filter: Expression, color: string, size: unknown, style: string, more: { minzoom?: number; maxzoom?: number; layout?: object } = {}): LayerSpecification => {
    const { layout, ...rest } = more;
    return { id, type: "symbol", source, "source-layer": sourceLayer, filter, ...rest,
      layout: { "text-field": ["get", "name"], "text-font": font(style), "text-size": size, "text-max-width": 8, "text-padding": 4, ...layout },
      paint: { "text-color": color, "text-halo-color": c.halo, "text-halo-width": 1.6, "text-halo-blur": 0.4 } } as LayerSpecification;
  };

  const highway = kind("highway"), major = kind("major_road"), minor: Expression = ["all", kind("minor_road", "other"), ["!", detail("service", "platform")]];
  const service: Expression = ["all", kind("minor_road"), detail("service")];
  const [highwayWidth, majorWidth, minorWidth] = [byZoom(6, 0.7, 10, 2, 14, 6, 18, 26), byZoom(8, 0.5, 11, 1.4, 14, 4.5, 18, 22), byZoom(11, 0.4, 13, 1.6, 15, 4.5, 18, 17)];
  const casing = (width: Expression) => ["interpolate", ["exponential", 1.5], ["zoom"], ...(width as unknown[]).slice(3).map((v, i) => (i % 2 ? (v as number) + Math.min(2, 0.5 + (v as number) / 8) : v))] as unknown as Expression;

  return [
    { id: "background", type: "background", paint: { "background-color": c.sea } },
    { id: "omkring-land", type: "fill", source: "omkring", "source-layer": "earth", paint: { "fill-color": c.land } },
    { id: "omkring-skov", type: "fill", source: "omkring", "source-layer": "landcover", filter: kind("forest"), paint: { "fill-color": c.forest, "fill-opacity": 0.6 } },
    { id: "omkring-vand", type: "fill", source: "omkring", "source-layer": "water", filter: ["==", ["geometry-type"], "Polygon"], paint: { "fill-color": c.sea } },
    { id: "omkring-graense", type: "line", source: "omkring", "source-layer": "boundaries", filter: kind("country"), paint: { "line-color": c.border, "line-width": byZoom(4, 0.6, 10, 1.6), "line-dasharray": [4, 2] } },

    area("land", c.land, "earth", ["==", ["geometry-type"], "Polygon"]),
    area("skov-groft", c.forest, "landcover", kind("forest"), { maxzoom: 8 }),
    area("by", c.town, "landuse", kind("residential", "commercial", "school", "university", "college", "hospital", "kindergarten", "pedestrian")),
    area("erhverv", c.industry, "landuse", kind("industrial", "railway", "aerodrome", "airfield")),
    area("eng", c.meadow, "landuse", kind("meadow", "grassland", "grass", "park", "golf_course", "cemetery", "garden", "recreation_ground", "allotments", "pitch", "village_green"), { minzoom: 9 }),
    area("hede", c.heath, "landuse", kind("heath", "scrub", "bare_rock", "scree")),
    area("sand", c.sand, "landuse", kind("beach", "sand", "dune")),
    area("vaadomraade", c.wetland, "landuse", kind("wetland", "marsh")),
    area("skov", c.forest, "landuse", kind("forest", "wood")),
    area("vand", c.sea, "water", ["==", ["geometry-type"], "Polygon"]),
    { id: "aa", type: "line", source: "danmark", "source-layer": "water", filter: ["all", ["==", ["geometry-type"], "LineString"], kind("river", "stream", "canal", "ditch", "drain")], minzoom: 9,
      paint: { "line-color": c.sea, "line-width": ["interpolate", ["exponential", 1.5], ["zoom"], 9, 0.6, 13, ["match", ["get", "kind"], "river", 2.2, 0.9], 18, ["match", ["get", "kind"], "river", 12, 5]] } },
    { id: "mole", type: "fill", source: "danmark", "source-layer": "landuse", filter: kind("pier"), minzoom: 12, paint: { "fill-color": c.land } },
    area("bygninger", c.building, "buildings", undefined, { minzoom: 14, paint: { "fill-color": c.building, "fill-opacity": ["interpolate", ["linear"], ["zoom"], 14, 0, 15, 1] } }),

    road("faerge", c.water, kind("ferry"), byZoom(8, 0.5, 14, 1.2), 8, { "line-dasharray": [5, 4], "line-opacity": 0.5 }),
    road("sti", c.path, ["all", kind("path"), ["!", detail("sidewalk", "crossing", "corridor", "pier", "track")]], byZoom(12, 0.5, 15, 1.2, 18, 2.6), 12.5, { "line-dasharray": [2.5, 2] }),
    road("markvej", c.path, ["all", kind("path"), detail("track")], byZoom(12, 0.5, 15, 1.4, 18, 3.5), 12.5, { "line-dasharray": [6, 2] }),
    road("jernbane", c.rail, ["all", kind("rail"), ["!", detail("ventilation_shaft", "subway")]], byZoom(8, 0.6, 14, 1.4, 18, 3), 8),
    road("indkoersel", c.road, service, byZoom(13, 0.5, 15, 1.8, 18, 8), 13.5),
    road("vej-kant", c.casing, minor, casing(minorWidth), 12.5),
    road("hovedvej-kant", c.mainCasing, major, casing(majorWidth), 9),
    road("motorvej-kant", c.mainCasing, highway, casing(highwayWidth), 7),
    road("vej", c.road, minor, minorWidth, 11),
    road("hovedvej", c.mainRoad, major, majorWidth, 8),
    road("motorvej", c.mainRoad, highway, highwayWidth, 6),
    { id: "graense", type: "line", source: "danmark", "source-layer": "boundaries", filter: kind("country"), paint: { "line-color": c.border, "line-width": byZoom(4, 0.6, 10, 1.6, 15, 3), "line-dasharray": [4, 2] } },

    name("vejnavn", "danmark", "roads", ["all", kind("highway", "major_road", "minor_road"), ["has", "name"]], c.quiet, byZoom(13, 11, 18, 15), "Medium", { minzoom: 13.5, layout: { "symbol-placement": "line", "symbol-spacing": 320, "text-max-angle": 30 } }),
    name("aanavn", "danmark", "water", ["all", ["==", ["geometry-type"], "LineString"], ["has", "name"]], c.water, 12, "Italic", { minzoom: 12, layout: { "symbol-placement": "line", "symbol-spacing": 400 } }),
    name("naturnavn", "danmark", "pois", kind("forest", "nature_reserve", "national_park", "beach", "park"), c.nature, byZoom(10, 11, 16, 14), "Medium", { minzoom: 11.5 }),
    name("vandnavn", "danmark", "water", ["all", ["==", ["geometry-type"], "Point"], ["has", "name"]], c.water, byZoom(5, 11, 14, 15), "Italic", { minzoom: 6 }),
    name("oenavn", "danmark", "earth", ["all", kind("island"), ["has", "name"]], c.quiet, byZoom(9, 12, 14, 15), "Medium", { minzoom: 9 }),
    name("bydel", "danmark", "places", kind("neighbourhood", "macrohood"), c.quiet, byZoom(11, 11, 16, 15), "Medium", { minzoom: 12 }),
    name("gaard", "danmark", "places", ["all", kind("locality"), detail("locality", "isolated_dwelling", "farm", "hamlet")], c.quiet, byZoom(12, 11.5, 16, 14), "Medium", { minzoom: 12.5, layout: { "symbol-sort-key": ["get", "sort_key"] } }),
    name("landsby", "danmark", "places", ["all", kind("locality"), detail("village")], c.text, byZoom(10, 11.5, 15, 17), "Medium", { minzoom: 10, layout: { "symbol-sort-key": ["get", "sort_key"] } }),
    name("omkring-by", "omkring", "places", ["all", kind("locality"), [">=", ["coalesce", ["get", "population_rank"], 0], 9]], c.quiet, byZoom(4, 11, 9, 15), "Medium", { maxzoom: 11, layout: { "symbol-sort-key": ["+", 1000, ["coalesce", ["get", "sort_key"], 0]] } }),
    name("koebstad", "danmark", "places", ["all", kind("locality"), detail("town")], c.text, byZoom(7, 11.5, 14, 20), "Semibold", { minzoom: 7.5, layout: { "symbol-sort-key": ["get", "sort_key"] } }),
    name("storby", "danmark", "places", ["all", kind("locality"), detail("city")], c.text, byZoom(5, 12, 13, 24), "Semibold", { layout: { "symbol-sort-key": ["get", "sort_key"] } }),
  ];
}

export const baseLayers = { light: layers(light), dark: layers(dark) };
export const ground = { light: light.land, dark: dark.land };

/** Fortidsminderne ligger under navnene, så byerne kan læses, også hvor der er mange. */
export const firstName = "vejnavn";

const credit = '© <a href="https://www.openstreetmap.org/copyright">OpenStreetMaps bidragydere</a>';
// Filerne laves og lægges op med infra/kort.sh. De ændres aldrig, så en ny udgave får en ny dato.
const files = import.meta.env.DEV ? `${window.location.origin}/kort` : "https://findfortiden-kort.s3.fr-par.scw.cloud";
/** Alt om kilden står her og ikke i filen, så krediteringen også vises, når kortet ikke kan hentes. */
const tiles = (name: string, maxzoom: number, bounds: [number, number, number, number]) =>
  ({ type: "vector" as const, tiles: [`pmtiles://${files}/${name}-20270101.pmtiles/{z}/{x}/{y}`], minzoom: 0, maxzoom, bounds, attribution: credit });

export const mapStyle = (mode: "light" | "dark"): StyleSpecification => ({
  version: 8,
  sources: {
    omkring: tiles("omkring", 8, [-4, 49, 30, 64]),
    danmark: tiles("danmark", 15, [8, 54.5, 15.25, 57.8]),
  },
  layers: baseLayers[mode],
});
