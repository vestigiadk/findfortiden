import type { Position } from "./geo";

export type LocateProblem = "unsupported" | "denied" | "deniedInApp" | "notFound";
export const locateProblems: Record<LocateProblem, string> = {
  unsupported: "Din browser kan ikke finde din placering.",
  denied: "Du har ikke givet adgang til din placering. Slå den til i browserens indstillinger for siden.",
  deniedInApp: "Find Fortiden har ikke adgang til din placering. Slå den til i telefonens indstillinger.",
  notFound: "Din placering kunne ikke findes. Prøv igen, eller søg efter et sted.",
};

type Found = { coords: { longitude: number; latitude: number } };
type Native = { Capacitor?: { Plugins?: { Geolocation?: { getCurrentPosition: (options: PositionOptions) => Promise<Found> } } } };

const options = { enableHighAccuracy: true, timeout: 15000, maximumAge: 60000 };
// Ingen adgang, placering slået fra på telefonen og placering spærret, f.eks. af skærmtid.
const closed = ["OS-PLUG-GLOC-0003", "OS-PLUG-GLOC-0007", "OS-PLUG-GLOC-0008"];

/** Finder brugerens placering. Afvises med en LocateProblem. */
export function locate(): Promise<Position> {
  const position = ({ coords }: Found) => ({ lon: coords.longitude, lat: coords.latitude });
  // iPhone-appen spørger selv. Gennem browseren ville man blive spurgt to gange: først om appen og så om siden.
  const app = (window as Native).Capacitor?.Plugins?.Geolocation;
  if (app) return app.getCurrentPosition(options).then(position, (e: { code?: string }) => Promise.reject(closed.includes(e.code ?? "") ? "deniedInApp" : "notFound"));
  return new Promise((found, failed: (why: LocateProblem) => void) => {
    if (!navigator.geolocation) { failed("unsupported"); return; }
    navigator.geolocation.getCurrentPosition((p) => found(position(p)), (e) => failed(e.code === e.PERMISSION_DENIED ? "denied" : "notFound"), options);
  });
}
