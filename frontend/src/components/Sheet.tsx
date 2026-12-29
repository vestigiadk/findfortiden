import { Box, ButtonBase } from "@mui/material";
import { useRef, useState } from "react";

export type Snap = "peek" | "half" | "full";
const order: Snap[] = ["peek", "half", "full"];
export const peekHeight = 148;

const heightOf = (snap: Snap) => (snap === "peek" ? peekHeight : window.innerHeight * (snap === "half" ? 0.55 : 0.92));

/** Panel, der trækkes op nedefra på mobil. Grebet virker også med klik og tastatur. */
export function Sheet({ snap, onSnap, header, children }: { snap: Snap; onSnap: (s: Snap) => void; header: React.ReactNode; children: React.ReactNode }) {
  const [drag, setDrag] = useState<number>();
  const start = useRef<{ y: number; height: number; moved: boolean }>(undefined);
  const end = () => {
    const s = start.current;
    start.current = undefined;
    if (s?.moved && drag !== undefined) onSnap(order.reduce((a, b) => (Math.abs(heightOf(b) - drag) < Math.abs(heightOf(a) - drag) ? b : a)));
    setDrag(undefined);
    return s?.moved ?? false;
  };
  const moved = useRef(false);
  return (
    <Box
      style={{ height: drag ?? (snap === "peek" ? peekHeight : snap === "half" ? "55dvh" : "92dvh"), transition: drag === undefined ? "height .25s ease-out" : "none" }}
      sx={{ position: "absolute", left: 0, right: 0, bottom: 0, zIndex: 30, bgcolor: "background.paper", borderRadius: "14px 14px 0 0", boxShadow: "0 -2px 14px rgba(29,43,42,.28)", display: "flex", flexDirection: "column", overflow: "hidden" }}>
      <ButtonBase aria-label={snap === "full" ? "Gør listen mindre" : "Gør listen større"} aria-expanded={snap !== "peek"}
        onPointerDown={(e) => { e.currentTarget.setPointerCapture(e.pointerId); start.current = { y: e.clientY, height: heightOf(snap), moved: false }; }}
        onPointerMove={(e) => {
          const s = start.current;
          if (!s) return;
          const dy = s.y - e.clientY;
          if (Math.abs(dy) > 5) s.moved = true;
          if (s.moved) setDrag(Math.min(window.innerHeight * 0.92, Math.max(100, s.height + dy)));
        }}
        onPointerUp={() => { moved.current = end(); }} onPointerCancel={() => { end(); }}
        onClick={() => { if (moved.current) { moved.current = false; return; } onSnap(snap === "peek" ? "half" : snap === "half" ? "full" : "peek"); }}
        sx={{ height: 28, flexShrink: 0, touchAction: "none", "&:focus-visible": { outlineOffset: -4 } }}>
        <Box sx={{ width: 44, height: 5, borderRadius: 3, bgcolor: "#8a9791" }} />
      </ButtonBase>
      <Box sx={{ flexShrink: 0 }}>{header}</Box>
      <Box sx={{ flex: 1, minHeight: 0, overflowY: "auto", overscrollBehavior: "contain", pb: "env(safe-area-inset-bottom)" }}>{children}</Box>
    </Box>
  );
}
