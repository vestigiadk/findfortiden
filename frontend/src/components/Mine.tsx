import { Box, Button, Typography } from "@mui/material";
import { BookmarkSimpleIcon, CheckIcon, type Icon } from "@phosphor-icons/react";
import { useAccount } from "../account";
import { formatCount } from "../geo";
import { isApp } from "../offline";
import { countOf, type MineKind, mineKinds, mineLabels, toggleMine, useMine } from "../mine";

const icons: Record<MineKind, Icon> = { gemt: BookmarkSimpleIcon, besoegt: CheckIcon };

function MineIcon({ kind, size, on }: { kind: MineKind; size: number; on: boolean }) {
  const Icon = icons[kind];
  // Fluebenet er en streg og skal være fed for at ses. Bogmærket fyldes ud.
  return <Icon size={size} weight={!on ? "regular" : kind === "gemt" ? "fill" : "bold"} aria-hidden />;
}

/** Gemmer fortidsmindet eller mærker det som besøgt. */
export function MineButtons({ id, onMessage }: { id: number; onMessage: (text: string) => void }) {
  const mine = useMine();
  const { enabled, data } = useAccount();
  const toggle = (kind: MineKind) => {
    const first = mineKinds.every((k) => !countOf(mine, k));
    if (!toggleMine(kind, id)) onMessage("Din browser kan ikke huske det, når du lukker siden.");
    else if (first && !mine.konto) onMessage(`Husket ${isApp() ? "på denne enhed" : "i denne browser"}${kind === "gemt" ? ", også uden net" : ""}. ${enabled && data === null ? "Log ind for at få listen med på dine andre enheder." : "Du finder dine steder ved filtrene."}`);
  };
  return mineKinds.map((kind) => {
    const on = !!mine[kind][id];
    return (
      <Button key={kind} variant="outlined" aria-pressed={on} onClick={() => toggle(kind)} startIcon={<MineIcon kind={kind} size={20} on={on} />}
        sx={on ? { bgcolor: "background.marked", borderColor: "primary.main", "&:hover": { bgcolor: "background.markedHover" } } : undefined}>
        {kind === "gemt" && !on ? "Gem" : mineLabels[kind]}
      </Button>
    );
  });
}

/** Viser kun de gemte eller besøgte. Knapperne kommer først frem, når der er noget at vise. */
export function MineFilter({ chosen, onMap = false, onChange }: { chosen: MineKind[]; onMap?: boolean; onChange: (chosen: MineKind[]) => void }) {
  const mine = useMine();
  const shown = mineKinds.filter((k) => countOf(mine, k) || chosen.includes(k));
  return shown.map((kind) => {
    const on = chosen.includes(kind);
    return (
      <Button key={kind} variant={on ? "contained" : "outlined"} aria-pressed={on} onClick={() => onChange(on ? chosen.filter((k) => k !== kind) : [...chosen, kind])}
        startIcon={<MineIcon kind={kind} size={20} on={on} />}
        sx={{ flex: onMap ? undefined : 1, whiteSpace: "nowrap", bgcolor: on ? undefined : "background.raised", ...(onMap && { height: 44, px: 1.5, border: "2px solid", borderColor: "text.primary", "&:hover": { bgcolor: on ? undefined : "background.hover" } }) }}>
        {mineLabels[kind]}
        <Typography component="span" variant="body2" sx={{ ml: onMap ? 0 : "auto", pl: 1 }}>{formatCount(countOf(mine, kind))}</Typography>
      </Button>
    );
  });
}

/** Mærkerne på en linje i listen. */
export function MineMarks({ id }: { id: number }) {
  const mine = useMine();
  const on = mineKinds.filter((k) => mine[k][id]);
  if (!on.length) return null;
  return (
    <Box component="span" sx={{ display: "flex", gap: 0.5, flexShrink: 0, color: "primary.main" }}>
      {on.map((kind) => <span key={kind} role="img" aria-label={mineLabels[kind]} title={mineLabels[kind]} style={{ display: "flex" }}><MineIcon kind={kind} size={18} on /></span>)}
    </Box>
  );
}
