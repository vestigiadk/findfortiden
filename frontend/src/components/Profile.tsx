import { Box, ButtonBase } from "@mui/material";
import { themeColor } from "../theme";
import { groups, membersOf, undated } from "../periods";
import { isChosen, stateOf, toggle, toggleGroup } from "../selection";

type Props = {
  /** De valgte perioder og grupper. */
  chosen: string[];
  /** Det, der fremhæves: valgene eller perioden for det åbne fortidsminde. */
  shown: string[];
  compact?: boolean;
  /** Der er ikke plads til årstallene ved siden af gruppernes navne. */
  low?: boolean;
  onSelect: (periods: string[]) => void;
};

const paper = themeColor("background-paper");
const undatedHeight = 48;

/** Perioderne som jordlag med det ældste nederst. Oldtid og historisk tid står til venstre for de perioder, de omfatter. */
export function Profile({ chosen, shown, compact = false, low = false, onSelect }: Props) {
  const lit = new Set(shown.flatMap(membersOf));
  const layer = (member: string, color: string, pressed: boolean | "mixed", next: string[]) => {
    const on = !shown.length || lit.has(member);
    return {
      "aria-pressed": pressed,
      onClick: () => onSelect(next),
      sx: {
        // Lag uden for valget bliver lyse, men beholder deres farve i kanten, så kortets prikker stadig kan aflæses.
        bgcolor: on ? color : `color-mix(in srgb, ${color} 16%, ${paper})`, color: on ? "#fff" : "text.primary",
        boxShadow: on ? "none" : `inset 5px 0 0 ${color}`,
        "&:hover": { bgcolor: on ? `color-mix(in srgb, ${color} 86%, #000)` : `color-mix(in srgb, ${color} 32%, ${paper})` },
        "&:focus-visible": { outlineOffset: -4 },
      },
    };
  };
  return (
    <Box component="section" aria-label="Vælg periode" sx={{ height: "100%", minHeight: 6 * 52 + undatedHeight, display: "flex", flexDirection: "column", gap: "2px", bgcolor: paper }}>
      {groups.map((g) => {
        const strip = layer(g.other, g.color, stateOf(chosen, g), toggleGroup(chosen, g));
        return (
          <Box key={g.name} sx={{ flex: `${g.periods.length} 1 0`, minHeight: 0, display: "flex", gap: "2px" }}>
            <ButtonBase {...strip} sx={{ ...strip.sx, width: compact ? 30 : 44, flexShrink: 0 }}>
              <Box sx={{ writingMode: "vertical-rl", rotate: "180deg", whiteSpace: "nowrap", lineHeight: 1 }}>
                <Box component="span" sx={{ fontFamily: "Grenze, Georgia, serif", fontWeight: 600, fontSize: compact ? 17 : 20 }}>{g.name}</Box>
                {!low && <Box component="span" sx={{ fontSize: compact ? 12 : 13, ml: 0, mt: 1 }}> {g.years}</Box>}
              </Box>
            </ButtonBase>
            <Box sx={{ flex: 1, minWidth: 0, display: "flex", flexDirection: "column", gap: "2px" }}>
              {g.periods.map((p) => {
                const { sx, ...props } = layer(p.name, p.color, isChosen(chosen, p.name, g), toggle(chosen, p.name, g));
                return (
                  <ButtonBase key={p.name} {...props} sx={{ ...sx, flex: "1 1 0", minHeight: 0, flexDirection: "column", alignItems: "flex-start", px: compact ? 1.25 : 2, textAlign: "left", whiteSpace: "nowrap" }}>
                    <Box component="span" sx={{ fontFamily: "Grenze, Georgia, serif", fontWeight: 600, fontSize: compact ? 17 : 20, lineHeight: 1.1 }}>{p.label}</Box>
                    <Box component="span" sx={{ fontSize: compact ? 12 : 13, lineHeight: 1.35 }}>{p.years}</Box>
                  </ButtonBase>
                );
              })}
            </Box>
          </Box>
        );
      })}
      {(() => {
        const { sx, ...props } = layer(undated.name, undated.color, isChosen(chosen, undated.name), toggle(chosen, undated.name));
        return <ButtonBase {...props} sx={{ ...sx, height: undatedHeight, flexShrink: 0, fontFamily: "Grenze, Georgia, serif", fontWeight: 600, fontSize: compact ? 17 : 20 }}>{undated.label}</ButtonBase>;
      })()}
    </Box>
  );
}
