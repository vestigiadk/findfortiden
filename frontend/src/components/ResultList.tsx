import { Box, Button, ButtonBase, Skeleton, Typography } from "@mui/material";
import { useEffect } from "react";
import { Link, useLocation } from "react-router";
import type { Monument } from "../api/client";
import { formatDistance } from "../geo";
import { keepHovered, setHovered } from "../hovered";
import { KindIcon } from "../kinds";
import { periodOf } from "../periods";
import { Mark } from "./Worth";

export type Row = Omit<Monument, "dating"> & { distance?: number };

export function RowList({ rows }: { rows: Row[] }) {
  const { search } = useLocation();
  // Et emne kan forsvinde fra listen, uden at musen forlader det.
  useEffect(() => keepHovered(rows), [rows]);
  useEffect(() => () => setHovered(undefined), []);
  return (
    <Box component="ul" sx={{ listStyle: "none", m: 0, p: 0 }}>
      {rows.map((m) => {
        const p = periodOf(m.period);
        return (
          <li key={m.id}>
            <ButtonBase component={Link} to={{ pathname: `/fortidsminde/${m.id}`, search }}
              onPointerEnter={(e: React.PointerEvent) => { if (e.pointerType === "mouse") setHovered(m); }} onPointerLeave={() => setHovered(undefined)}
              onFocus={(e: React.FocusEvent) => { if (e.target.matches(":focus-visible")) setHovered(m); }} onBlur={() => setHovered(undefined)}
              sx={{ width: "100%", textAlign: "left", justifyContent: "flex-start", gap: 1.5, px: 2.5, py: 1.25, minHeight: 60,
                "&:hover": { bgcolor: "#e6ebe4" }, "&:focus-visible": { outlineOffset: -3 } }}>
              <Box sx={{ width: 38, height: 38, flexShrink: 0, borderRadius: "50%", bgcolor: p.color, color: "#fff", display: "grid", placeItems: "center" }}>
                <KindIcon type={m.type} size={22} />
              </Box>
              <Box sx={{ minWidth: 0, flex: 1 }}>
                <Typography sx={{ fontWeight: 600, lineHeight: 1.3 }}>{m.name}</Typography>
                <Typography variant="body2" color="text.secondary">{m.type}, {p.label.toLowerCase()}</Typography>
                <Mark attraction={m.attraction} sign={m.sign} />
              </Box>
              {m.distance !== undefined && <Typography variant="body2" sx={{ whiteSpace: "nowrap" }}>{formatDistance(m.distance)}</Typography>}
            </ButtonBase>
          </li>
        );
      })}
    </Box>
  );
}

export function LoadingRows() {
  return (
    <Box aria-label="Henter fortidsminder" role="status" sx={{ px: 2.5 }}>
      {[70, 55, 80, 60].map((w) => (
        <Box key={w} sx={{ display: "flex", gap: 1.5, py: 1.25 }}>
          <Skeleton variant="circular" width={38} height={38} />
          <Box sx={{ flex: 1 }}><Skeleton width={`${w}%`} /><Skeleton width="45%" /></Box>
        </Box>
      ))}
    </Box>
  );
}

export function Notice({ children, action, onAction }: { children: React.ReactNode; action?: string; onAction?: () => void }) {
  return (
    <Box sx={{ px: 2.5, py: 2 }}>
      <Typography>{children}</Typography>
      {action && <Button variant="outlined" onClick={onAction} sx={{ mt: 1.5 }}>{action}</Button>}
    </Box>
  );
}
