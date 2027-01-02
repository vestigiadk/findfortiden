import { Box, Button, Snackbar, Typography } from "@mui/material";
import { BookmarkSimpleIcon, CheckIcon, EyeSlashIcon, type Icon } from "@phosphor-icons/react";
import { useRef } from "react";
import { useAccount } from "../account";
import type { Filters } from "../api/client";
import { formatCount } from "../geo";
import { isApp } from "../offline";
import { countOf, type MineKind, mineKinds, mineLabels, toggleMine, unvisitedLabel, useMine } from "../mine";

const icons: Record<MineKind, Icon> = { gemt: BookmarkSimpleIcon, besoegt: CheckIcon };

function MineIcon({ kind, size, on }: { kind: MineKind; size: number; on: boolean }) {
  const Icon = icons[kind];
  // Fluebenet er en streg og skal være fed for at ses. Bogmærket fyldes ud.
  return <Icon size={size} weight={!on ? "regular" : kind === "gemt" ? "fill" : "bold"} aria-hidden />;
}

export type Message = { text: string; undo?: () => void };

/** Det, der er sket med ens mærker. Kan det fortrydes, står beskeden lidt længere. */
export function MessageBar({ message, onClose }: { message: Message | undefined; onClose: () => void }) {
  // Teksten bliver stående, mens beskeden toner ud.
  const last = useRef(message);
  if (message) last.current = message;
  const { text, undo } = last.current ?? {};
  return <Snackbar key={text} open={!!message} message={text} autoHideDuration={undo ? 8000 : 5000} onClose={(_, why) => { if (why !== "clickaway") onClose(); }}
    action={undo && <Button color="inherit" onClick={() => { undo(); onClose(); }} sx={{ textDecoration: "underline" }}>Fortryd</Button>} />;
}

/** Sætter eller fjerner et mærke og svarer med det, brugeren skal have at vide om det. */
export function useToggle() {
  const mine = useMine();
  const { enabled, data } = useAccount();
  return (kind: MineKind, id: number): Message | undefined => {
    const first = mineKinds.every((k) => !countOf(mine, k));
    const { stored, undo } = toggleMine(kind, id);
    if (!stored) return { text: "Din browser kan ikke huske det, når du lukker siden." };
    if (undo) return { text: "Markeret som besøgt og fjernet fra dine gemte steder.", undo };
    if (first && !mine.konto) return { text: `Husket ${isApp() ? "på denne enhed" : "i denne browser"}, også uden net. ${enabled && data === null ? "Log ind for at få listen med på dine andre enheder." : "Du finder dine steder ved filtrene."}` };
    return undefined;
  };
}

/** Gemmer fortidsmindet eller markerer det som besøgt. */
export function MineButtons({ id, onMessage }: { id: number; onMessage: (message: Message | undefined) => void }) {
  const mine = useMine();
  const toggle = useToggle();
  return mineKinds.map((kind) => {
    const on = !!mine[kind][id];
    return (
      <Button key={kind} variant="outlined" aria-pressed={on} onClick={() => onMessage(toggle(kind, id))} startIcon={<MineIcon kind={kind} size={20} on={on} />}
        sx={on ? { bgcolor: "background.marked", borderColor: "primary.main", "&:hover": { bgcolor: "background.markedHover" } } : undefined}>
        {kind === "gemt" && !on ? "Gem" : mineLabels[kind]}
      </Button>
    );
  });
}

/**
 * Viser kun de gemte eller besøgte. Besøgt har et trin mere, som skjuler de besøgte i stedet.
 * Knapperne kommer først frem, når der er noget at vise.
 */
export function MineFilter({ chosen, unvisited, onMap = false, onChange }: { chosen: MineKind[]; unvisited: boolean; onMap?: boolean; onChange: (change: Pick<Filters, "mine" | "unvisited">) => void }) {
  const mine = useMine();
  const shown = mineKinds.filter((k) => countOf(mine, k) || chosen.includes(k) || (k === "besoegt" && unvisited));
  return shown.map((kind) => {
    const only = chosen.includes(kind);
    const without = kind === "besoegt" && unvisited;
    const on = only || without;
    const rest = chosen.filter((k) => k !== kind);
    const next = kind === "gemt" ? { mine: only ? rest : [...chosen, kind], unvisited }
      : { mine: only || without ? rest : [...chosen, kind], unvisited: only };
    const title = kind === "gemt" ? undefined : without ? "Vis også besøgte" : only ? "Skjul besøgte" : "Vis kun besøgte";
    return (
      <Button key={kind} variant={on ? "contained" : "outlined"} aria-pressed={on} title={title} onClick={() => onChange(next)}
        startIcon={without ? <EyeSlashIcon size={20} aria-hidden /> : <MineIcon kind={kind} size={20} on={on} />}
        sx={{ flex: onMap ? undefined : 1, whiteSpace: "nowrap", bgcolor: on ? undefined : "background.raised", ...(onMap && { height: 44, px: 1.5, border: "2px solid", borderColor: "text.primary", "&:hover": { bgcolor: on ? undefined : "background.hover" } }) }}>
        {without ? unvisitedLabel : mineLabels[kind]}
        {!without && <Typography component="span" variant="body2" sx={{ ml: onMap ? 0 : "auto", pl: 1 }}>{formatCount(countOf(mine, kind))}</Typography>}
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
