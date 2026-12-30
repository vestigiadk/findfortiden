import { useSyncExternalStore } from "react";

/** Brugerens egne mærker. Navnene bruges også i adressen. */
export type MineKind = "gemt" | "besoegt";
/** Fortidsmindets id og tidspunktet, det blev mærket. */
export type Marked = Readonly<Record<number, string>>;
export type Mine = Readonly<Record<MineKind, Marked>>;

type State = Mine & {
  /** Kontoen, listen hører til. */
  readonly konto?: string;
  /** Man er blevet logget ud et andet sted fra, eller login er udløbet. */
  readonly loggetUd?: true;
  /** Ændringer, kontoen ikke har fået endnu: tidspunktet for et nyt mærke eller null for et fjernet. */
  readonly udestaar: Readonly<Record<`${MineKind}/${number}`, string | null>>;
};

export const mineKinds: MineKind[] = ["gemt", "besoegt"];
export const mineLabels: Record<MineKind, string> = { gemt: "Gemt", besoegt: "Besøgt" };

const key = "mine-fortidsminder";
const empty: State = { gemt: {}, besoegt: {}, udestaar: {} };

function parse(text: string | null): State {
  try {
    const all = JSON.parse(text ?? "{}") as Record<string, unknown> | null;
    const read = (kind: MineKind): Marked =>
      Object.fromEntries(Object.entries(all?.[kind] ?? {}).filter(([id, time]) => Number(id) > 0 && typeof time === "string"));
    const udestaar = Object.fromEntries(Object.entries(all?.udestaar ?? {}).filter(([k, time]) => /^(gemt|besoegt)\/\d+$/.test(k) && (time === null || typeof time === "string")));
    return { gemt: read("gemt"), besoegt: read("besoegt"), udestaar, ...(typeof all?.konto === "string" && { konto: all.konto }), ...(all?.loggetUd === true && { loggetUd: true }) };
  } catch {
    return empty;
  }
}

function load(): State {
  try { return parse(localStorage.getItem(key)); } catch { return empty; } // Browseren kan have spærret for lageret.
}

let current = load();
const listeners = new Set<() => void>();
const publish = (next: State) => { current = next; listeners.forEach((f) => f()); };

// En anden fane har ændret mærkerne. Uden nøgle er hele lageret ryddet.
window.addEventListener("storage", (e) => { if (e.key === key || e.key === null) publish(load()); });

export function subscribeMine(f: () => void) {
  listeners.add(f);
  return () => { listeners.delete(f); };
}
export const readMine = () => current;

/** Svarer false, hvis browseren ikke kan huske det til næste gang. */
export function writeMine(next: State): boolean {
  let stored = true;
  try { localStorage.setItem(key, JSON.stringify(next)); } catch { stored = false; }
  publish(next);
  return stored;
}
export const clearMine = () => writeMine(empty);

/**
 * Fjerner kontoens liste, når man ikke længere er logget ind. Den ligger stadig på kontoen,
 * medmindre brugeren har bedt os glemme sig, og så skal den også væk her. Ændringer, der
 * ikke er sendt, ville gå tabt, så er der nogen, bliver listen stående til næste login.
 */
export function forgetSignedOut() {
  if (current.konto && !Object.keys(current.udestaar).length) writeMine({ ...empty, loggetUd: true });
}

/** Sætter eller fjerner et mærke. Svarer false, hvis det hverken kan huskes her eller på en konto. */
export function toggleMine(kind: MineKind, id: number): boolean {
  const { [id]: had, ...rest } = current[kind];
  const time = had ? null : new Date().toISOString();
  return writeMine({
    ...current, [kind]: time ? { ...rest, [id]: time } : rest,
    udestaar: current.konto ? { ...current.udestaar, [`${kind}/${id}`]: time } : {},
  }) || !!current.konto;
}

export const countOf = (mine: Mine, kind: MineKind) => Object.keys(mine[kind]).length;

export const useMine = (): State => useSyncExternalStore(subscribeMine, readMine);
