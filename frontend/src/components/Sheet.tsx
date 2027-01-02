import { Box, ButtonBase } from "@mui/material";
import { type ReactNode, type RefObject, useEffect, useLayoutEffect, useRef, useState } from "react";

export type Snap = "peek" | "half" | "full";
const order: Snap[] = ["peek", "half", "full"];
const share = { half: 0.55, full: 0.92 };

/** Et hurtigt strøg flytter panelet et trin, også når fingeren ikke når langt. I pixel pr. millisekund. */
const flick = 0.4;

type Props = {
  snap: Snap;
  onSnap: (s: Snap) => void;
  /** Det, der stadig kan ses, når panelet er foldet sammen. */
  header: ReactNode;
  /** Højden af det sammenfoldede panel uden telefonens egen kant i bunden. */
  peek: number;
  onPeek: (height: number) => void;
  scroller: RefObject<HTMLDivElement | null>;
  children: ReactNode;
};

/** Panel, der trækkes op nedefra på mobil. Grebet virker også med klik og tastatur. */
export function Sheet({ snap, onSnap, header, peek, onPeek, scroller, children }: Props) {
  const root = useRef<HTMLDivElement>(null);
  const top = useRef<HTMLDivElement>(null);
  const [drag, setDrag] = useState<number>();
  const start = useRef<{ x: number; y: number; height: number; moved: boolean; last: number; time: number; speed: number }>(undefined);
  const moved = useRef(false);

  useLayoutEffect(() => {
    const el = top.current!;
    const measure = () => onPeek(el.offsetHeight);
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(el);
    return () => observer.disconnect();
  }, [onPeek]);

  const begin = (x: number, y: number, time: number) => {
    moved.current = false;
    start.current = { x, y, height: root.current!.offsetHeight, moved: false, last: y, time, speed: 0 };
  };
  const move = (y: number, time: number) => {
    const s = start.current!;
    s.moved = moved.current = true;
    if (time > s.time) s.speed = (s.last - y) / (time - s.time);
    s.last = y;
    s.time = time;
    setDrag(Math.min(window.innerHeight * share.full, Math.max(peek, s.height + s.y - y)));
  };
  const end = (time: number) => {
    const s = start.current;
    start.current = undefined;
    setDrag(undefined);
    if (!s?.moved) return;
    const height = s.height + s.y - s.last;
    const heightOf = (at: Snap) => (at === "peek" ? peek : window.innerHeight * share[at]);
    const speed = time - s.time > 80 ? 0 : s.speed; // Fingeren lå stille, før den slap.
    const onward = speed > flick ? order.find((at) => heightOf(at) > height) ?? "full"
      : speed < -flick ? order.findLast((at) => heightOf(at) < height) ?? "peek"
        : undefined;
    onSnap(onward ?? order.reduce((a, b) => (Math.abs(heightOf(b) - height) < Math.abs(heightOf(a) - height) ? b : a)));
  };
  const step = () => onSnap(snap === "peek" ? "half" : snap === "half" ? "full" : "peek");

  // Er indholdet rullet helt op, trækker et strøg nedad panelet med ned. Browseren må ikke
  // nå at begynde at rulle, så her skal der lyttes uden om React, som ikke kan standse den.
  const touch = useRef({ begin, move, end });
  touch.current = { begin, move, end };
  useEffect(() => {
    const el = scroller.current!;
    let pulling: boolean | undefined;
    const onStart = (e: TouchEvent) => {
      const t = e.touches[0]!;
      pulling = e.touches.length === 1 && el.scrollTop <= 0 && el.contains(e.target as Node) ? undefined : false;
      if (pulling === undefined) touch.current.begin(t.clientX, t.clientY, e.timeStamp);
    };
    const onMove = (e: TouchEvent) => {
      const t = e.touches[0]!;
      const s = start.current;
      if (pulling === false || !s) return;
      const [dx, dy] = [t.clientX - s.x, t.clientY - s.y];
      if (pulling === undefined) {
        if (Math.abs(dx) + Math.abs(dy) < 3) return;
        pulling = dy > Math.abs(dx) && e.cancelable;
        if (!pulling) { start.current = undefined; return; }
      }
      e.preventDefault();
      touch.current.move(t.clientY, e.timeStamp);
    };
    const onEnd = (e: TouchEvent) => { if (pulling) touch.current.end(e.timeStamp); else if (pulling === undefined) start.current = undefined; pulling = false; };
    el.addEventListener("touchstart", onStart, { passive: true });
    el.addEventListener("touchmove", onMove, { passive: false });
    el.addEventListener("touchend", onEnd);
    el.addEventListener("touchcancel", onEnd);
    return () => {
      el.removeEventListener("touchstart", onStart);
      el.removeEventListener("touchmove", onMove);
      el.removeEventListener("touchend", onEnd);
      el.removeEventListener("touchcancel", onEnd);
    };
  }, [scroller]);

  const folded = snap === "peek" && drag === undefined;
  return (
    <Box ref={root}
      style={{ height: drag ?? (snap === "peek" ? `calc(${peek}px + env(safe-area-inset-bottom))` : `${share[snap] * 100}dvh`), transition: drag === undefined ? undefined : "none" }}
      sx={{ position: "absolute", left: 0, right: 0, bottom: 0, zIndex: 30, bgcolor: "background.paper", borderRadius: "14px 14px 0 0", boxShadow: "0 -2px 14px rgba(29,43,42,.28)", display: "flex", flexDirection: "column", overflow: "hidden", transition: "height .25s ease-out", "@media (prefers-reduced-motion: reduce)": { transition: "none" } }}>
      {/* Hele toppen kan trækkes, så man ikke behøver at ramme grebet. Knapperne i den virker stadig med et tryk. */}
      <Box ref={top} sx={{ flexShrink: 0, touchAction: "none" }}
        // En åben menu hører til i React, men ligger et andet sted på siden.
        onPointerDown={(e) => { if (e.isPrimary && e.currentTarget.contains(e.target as Node)) begin(e.clientX, e.clientY, e.timeStamp); }}
        onPointerMove={(e) => {
          const s = start.current;
          if (!s || (!s.moved && Math.abs(s.y - e.clientY) <= 5)) return;
          if (!s.moved) e.currentTarget.setPointerCapture(e.pointerId);
          move(e.clientY, e.timeStamp);
        }}
        onPointerUp={(e) => end(e.timeStamp)} onPointerCancel={(e) => end(e.timeStamp)}
        onPointerLeave={() => { if (!start.current?.moved) start.current = undefined; }}
        onClickCapture={(e) => { if (moved.current) { moved.current = false; e.stopPropagation(); e.preventDefault(); } }}
        onClick={(e) => { if (e.currentTarget.contains(e.target as Node) && !(e.target as Element).closest("button, a, input")) step(); }}>
        <ButtonBase aria-label={snap === "full" ? "Gør listen mindre" : "Gør listen større"} aria-expanded={snap !== "peek"} onClick={step}
          sx={{ width: "100%", height: 28, "&:focus-visible": { outlineOffset: -4 } }}>
          <Box sx={{ width: 44, height: 5, borderRadius: 3, bgcolor: "#8a9791" }} />
        </ButtonBase>
        {header}
      </Box>
      <Box component="main" ref={scroller} inert={folded} sx={{ flex: 1, minHeight: 0, overflowY: "auto", overscrollBehavior: "contain", pb: "env(safe-area-inset-bottom)" }}>{children}</Box>
    </Box>
  );
}
