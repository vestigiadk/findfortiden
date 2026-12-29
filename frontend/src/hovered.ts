import { useSyncExternalStore } from "react";
import type { Row } from "./components/ResultList";

// Ligger uden for App, så kun markøren på kortet tegnes om, når musen flyttes ned gennem listen.
let current: Row | undefined;
const listeners = new Set<() => void>();

export function setHovered(row: Row | undefined) {
  if (current === row) return;
  current = row;
  listeners.forEach((f) => f());
}

export const useHovered = () =>
  useSyncExternalStore((f) => { listeners.add(f); return () => { listeners.delete(f); }; }, () => current);
