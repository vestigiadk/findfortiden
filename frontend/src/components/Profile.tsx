import { Box, ButtonBase, Typography } from "@mui/material";
import { formatCount } from "../geo";
import { historic, historicOther, type Period, prehistoric, prehistoricOther, undated } from "../periods";

type Props = { counts: Map<string, number>; active: string; compact?: boolean; onSelect: (period: string) => void };

// Overgangen mellem to jordlag. Den hører til laget ovenover.
const horizons = [
  "M0 0H100V6C84 12 70 3 52 7S18 12 0 5Z",
  "M0 0H100V8C80 3 66 11 46 8S16 2 0 8Z",
  "M0 0H100V5C88 11 60 10 44 5S14 6 0 10Z",
];

/** Perioderne som jordlag: det ældste ligger nederst, og tykkelsen følger antallet. */
export function Profile({ counts, active, compact = false, onSelect }: Props) {
  const layer = (p: Period, i: number, side = false) => {
    const count = counts.get(p.name) ?? 0;
    const chosen = active === p.name;
    return (
      <ButtonBase key={p.name} aria-pressed={chosen}
        onClick={() => onSelect(chosen ? "" : p.name)}
        sx={{
          flex: `${Math.sqrt(count + 60)} 1 ${side ? 0 : 58}px`, minHeight: side ? 0 : 58, width: "100%", bgcolor: p.color, color: "#fff",
          position: "relative", zIndex: 10 - i, textAlign: "left", justifyContent: "flex-start", alignItems: side ? "center" : "flex-start",
          px: side ? 0 : compact ? 1.25 : 1.5, pt: side ? 0 : 1.75, filter: active && !chosen ? "saturate(.3)" : "none", boxShadow: chosen ? `inset ${side && compact ? 3 : 6}px 0 0 #ffd04a` : "none", transition: "filter .2s",
          "&:hover": { filter: "brightness(.88)" }, "&:focus-visible": { outlineOffset: -4, zIndex: 20 },
        }}>
        {side ? (
          <Box sx={{ writingMode: "vertical-rl", rotate: "180deg", mx: "auto", fontSize: compact ? 12 : 14, fontWeight: 600, whiteSpace: "nowrap" }}>
            {p.label}, bredt dateret <Box component="span" sx={{ fontWeight: 400 }}>{formatCount(count)}</Box>
          </Box>
        ) : (
          <Box sx={{ position: "relative", zIndex: 1 }}>
            <Typography sx={{ fontFamily: "Grenze, Georgia, serif", fontWeight: 600, fontSize: compact ? 17 : 20, lineHeight: 1 }}>{p.label}</Typography>
            <Box sx={{ fontSize: compact ? 12 : 13, lineHeight: 1.35, mt: 0.25, whiteSpace: "nowrap" }}>{p.years}{!compact && <><br />{formatCount(count)}</>}</Box>
          </Box>
        )}
        <Box component="svg" viewBox="0 0 100 12" preserveAspectRatio="none" aria-hidden
          sx={{ position: "absolute", left: 0, top: "calc(100% - 1px)", width: "100%", height: 9, fill: p.color, pointerEvents: "none" }}>
          <path d={horizons[i % horizons.length]} />
        </Box>
      </ButtonBase>
    );
  };
  const weight = (ps: Period[]) => ps.reduce((sum, p) => sum + Math.sqrt((counts.get(p.name) ?? 0) + 60), 0);
  const group = (ps: Period[], other: Period, offset: number) => (
    <Box sx={{ display: "flex", flex: `${weight(ps)} 1 ${ps.length * 58}px`, position: "relative", zIndex: 5 - offset }}>
      <Box sx={{ flex: 1, minWidth: 0, display: "flex", flexDirection: "column" }}>{ps.map((p, i) => layer(p, i + offset))}</Box>
      <Box sx={{ width: compact ? 24 : 36, flexShrink: 0, display: "flex", flexDirection: "column" }}>{layer(other, offset + 1, true)}</Box>
    </Box>
  );
  return (
    <Box component="section" aria-label="Vælg periode" sx={{ height: "100%", display: "flex", flexDirection: "column", bgcolor: undated.color, overflowY: "auto" }}>
      {group(historic, historicOther, 0)}
      {group(prehistoric, prehistoricOther, 2)}
      <ButtonBase aria-pressed={active === undated.name} onClick={() => onSelect(active === undated.name ? "" : undated.name)}
        sx={{ minHeight: 44, pt: 0.75, color: "#fff", fontSize: compact ? 13 : 14, gap: 0.75, "&:hover": { textDecoration: "underline" }, "&:focus-visible": { outlineOffset: -4 },
          boxShadow: active === undated.name ? "inset 6px 0 0 #ffd04a" : "none" }}>
        <b>{undated.label}</b> {formatCount(counts.get(undated.name) ?? 0)}
      </ButtonBase>
    </Box>
  );
}
