import { type FocusEvent, type PointerEvent, useSyncExternalStore } from "react";
import type { Row } from "./components/ResultList";

export type Spot = { kind: "parking" | "toilet"; lon: number; lat: number };
type Target = Row | Spot;

// Ligger uden for App, så kun markøren på kortet tegnes om, når musen flyttes ned gennem listen.
let current: Target | undefined;
const listeners = new Set<() => void>();

export function setHovered(target: Target | undefined) {
  if (current === target) return;
  current = target;
  listeners.forEach((f) => f());
}

/** Viser et sted på kortet, mens musen eller tastaturets fokus er på linket. */
export const showsOnMap = (target: Target) => ({
  onPointerEnter: (e: PointerEvent) => { if (e.pointerType === "mouse") setHovered(target); },
  onPointerLeave: () => setHovered(undefined),
  onFocus: (e: FocusEvent) => { if (e.target.matches(":focus-visible")) setHovered(target); },
  onBlur: () => setHovered(undefined),
});

/** Fjerner markøren, hvis emnet ikke længere er i listen. */
export function keepHovered(rows: Row[]) {
  const row = current;
  if (row && "id" in row && !rows.some((r) => r.id === row.id)) setHovered(undefined);
}

export const useHovered = () =>
  useSyncExternalStore((f) => { listeners.add(f); return () => { listeners.delete(f); }; }, () => current);
