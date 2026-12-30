import { useSyncExternalStore } from "react";

/** Brugerens egne mærker. Navnene bruges også i adressen. */
export type MineKind = "gemt" | "besoegt";
/** Fortidsmindets id og tidspunktet, det blev mærket. */
type Marked = Readonly<Record<number, string>>;
export type Mine = Readonly<Record<MineKind, Marked>>;

export const mineKinds: MineKind[] = ["gemt", "besoegt"];
export const mineLabels: Record<MineKind, string> = { gemt: "Gemt", besoegt: "Besøgt" };

const key = "mine-fortidsminder";
const empty: Mine = { gemt: {}, besoegt: {} };

function parse(text: string | null): Mine {
  try {
    const all = JSON.parse(text ?? "{}") as Partial<Record<MineKind, unknown>> | null;
    const read = (kind: MineKind): Marked =>
      Object.fromEntries(Object.entries(all?.[kind] ?? {}).filter(([id, time]) => Number(id) > 0 && typeof time === "string"));
    return { gemt: read("gemt"), besoegt: read("besoegt") };
  } catch {
    return empty;
  }
}

function load(): Mine {
  try { return parse(localStorage.getItem(key)); } catch { return empty; } // Browseren kan have spærret for lageret.
}

let current = load();
const listeners = new Set<() => void>();
const publish = (next: Mine) => { current = next; listeners.forEach((f) => f()); };

// En anden fane har ændret mærkerne. Uden nøgle er hele lageret ryddet.
window.addEventListener("storage", (e) => { if (e.key === key || e.key === null) publish(load()); });

/** Sætter eller fjerner et mærke. Svarer false, hvis browseren ikke kan huske det til næste gang. */
export function toggleMine(kind: MineKind, id: number): boolean {
  const { [id]: had, ...rest } = current[kind];
  const next = { ...current, [kind]: had ? rest : { ...rest, [id]: new Date().toISOString() } };
  publish(next);
  try {
    localStorage.setItem(key, JSON.stringify(next));
    return true;
  } catch {
    return false;
  }
}

export const countOf = (mine: Mine, kind: MineKind) => Object.keys(mine[kind]).length;

export const useMine = () =>
  useSyncExternalStore((f) => { listeners.add(f); return () => { listeners.delete(f); }; }, () => current);
