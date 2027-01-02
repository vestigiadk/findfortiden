import type { Position } from "./geo";

export type LocateProblem = "unsupported" | "denied" | "deniedInApp" | "notFound";
export const locateProblems: Record<LocateProblem, string> = {
  unsupported: "Din browser kan ikke finde din placering.",
  denied: "Du har ikke givet adgang til din placering. Slå den til i browserens indstillinger for siden.",
  deniedInApp: "Find Fortiden har ikke adgang til din placering. Slå den til i telefonens indstillinger.",
  notFound: "Din placering kunne ikke findes. Prøv igen, eller søg efter et sted.",
};

type Found = { coords: { longitude: number; latitude: number; accuracy?: number } };
type Plugin = {
  checkPermissions?: () => Promise<{ location: string }>;
  getCurrentPosition: (options: PositionOptions) => Promise<Found>;
  watchPosition?: (options: PositionOptions, moved: (p: Found | null) => void) => string | Promise<string>;
  clearWatch?: (watch: { id: string }) => Promise<void>;
};
type Native = { Capacitor?: { Plugins?: { Geolocation?: Plugin } } };
const plugin = () => (window as Native).Capacitor?.Plugins?.Geolocation;
const position = ({ coords }: Found): Position => ({ lon: coords.longitude, lat: coords.latitude });

const options = { enableHighAccuracy: true, timeout: 15000, maximumAge: 60000 };
// Ingen adgang, placering slået fra på telefonen og placering spærret, f.eks. af skærmtid.
const closed = ["OS-PLUG-GLOC-0003", "OS-PLUG-GLOC-0007", "OS-PLUG-GLOC-0008"];

/** Finder brugerens placering. Afvises med en LocateProblem. */
export function locate(): Promise<Position> {
  // iPhone-appen spørger selv. Gennem browseren ville man blive spurgt to gange: først om appen og så om siden.
  const app = plugin();
  if (app) return app.getCurrentPosition(options).then(position, (e: { code?: string }) => Promise.reject(closed.includes(e.code ?? "") ? "deniedInApp" : "notFound"));
  return new Promise((found, failed: (why: LocateProblem) => void) => {
    if (!navigator.geolocation) { failed("unsupported"); return; }
    navigator.geolocation.getCurrentPosition((p) => found(position(p)), (e) => failed(e.code === e.PERMISSION_DENIED ? "denied" : "notFound"), options);
  });
}

/** Om vi allerede må se placeringen. Spørger aldrig brugeren. Kan browseren ikke svare, er det et nej. */
export async function hasAccess(): Promise<boolean> {
  try {
    const app = plugin();
    if (app) return (await app.checkPermissions?.())?.location === "granted";
    return (await navigator.permissions.query({ name: "geolocation" })).state === "granted";
  } catch {
    return false;
  }
}

/**
 * Følger brugeren, efter at locate har fået lov, eller hasAccess har sagt ja. Returnerer en funktion, der holder op igen.
 * Går det galt undervejs, bliver man bare stående, hvor man sidst blev fundet.
 * accuracy er usikkerheden i meter.
 */
export function follow(moved: (p: Position, accuracy: number) => void): () => void {
  let stop = () => {};
  const start = () => {
    const app = plugin();
    if (app) {
      if (!app.watchPosition) return;
      let stopped = false;
      const watch = Promise.resolve(app.watchPosition(options, (p) => { if (p && !stopped) moved(position(p), p.coords.accuracy ?? 0); }));
      watch.catch(() => {});
      stop = () => { stopped = true; watch.then((id) => app.clearWatch?.({ id })).catch(() => {}); };
    } else if (navigator.geolocation) {
      const id = navigator.geolocation.watchPosition((p) => moved(position(p), p.coords.accuracy), () => {}, options);
      stop = () => navigator.geolocation.clearWatch(id);
    }
  };
  // Ingen grund til at bruge strøm på det, når ingen ser på siden.
  const toggle = () => { stop(); stop = () => {}; if (!document.hidden) start(); };
  document.addEventListener("visibilitychange", toggle);
  toggle();
  return () => { document.removeEventListener("visibilitychange", toggle); stop(); };
}
