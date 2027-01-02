import { Box, Button, Typography } from "@mui/material";
import { DoorOpenIcon, EyeIcon, SignpostIcon, StarIcon } from "@phosphor-icons/react";
import type { Monument } from "../api/client";
import { formatCount } from "../geo";

export const worthLabel = "Værd at besøge";

type Marks = Pick<Monument, "attraction" | "sign" | "visit">;

const attractions = { world: "Verdensarv", national: "National seværdighed", local: "Lokal seværdighed" };

const visits = { inside: { Icon: DoorOpenIcon, text: "Kan besøges" }, outside: { Icon: EyeIcon, text: "Ses udefra" } };

const marksOf = ({ attraction, sign, visit }: Marks) => [
  ...(attraction ? [{ Icon: StarIcon, text: attractions[attraction] }] : []),
  ...(sign ? [{ Icon: SignpostIcon, text: "Skilt på stedet" }] : []),
  ...(visit ? [visits[visit]] : []),
];

/** Registerets vigtigste mærke, til lister. */
export function Mark(marks: Marks) {
  const mark = marksOf(marks)[0];
  if (!mark) return null;
  return (
    <Typography variant="body2" component="span" sx={{ display: "flex", alignItems: "center", gap: 0.5 }}>
      <mark.Icon size={15} weight="fill" aria-hidden style={{ flexShrink: 0 }} />{mark.text}
    </Typography>
  );
}

/** Stedets kategori som seværdighed, om der er skilt, og om en fredet bygning kan besøges. */
export function Marks(marks: Marks) {
  const all = marksOf(marks);
  if (!all.length) return null;
  return (
    <Box component="ul" aria-label="Seværdighed og adgang" sx={{ listStyle: "none", p: 0, m: 0, mt: 1.5, display: "flex", flexWrap: "wrap", columnGap: 2.5, rowGap: 0.5 }}>
      {all.map(({ Icon, text }) => (
        <Box component="li" key={text} sx={{ display: "flex", alignItems: "center", gap: 1 }}>
          <Icon size={20} weight="fill" aria-hidden style={{ flexShrink: 0 }} />{text}
        </Box>
      ))}
    </Box>
  );
}

export function WorthButton({ chosen, count, onMap = false, onChange }: { chosen: boolean; count?: number; onMap?: boolean; onChange: (chosen: boolean) => void }) {
  // Før første import med oplysningerne er der intet at vælge.
  if (!count && !chosen) return null;
  return (
    <Button variant={chosen ? "contained" : "outlined"} aria-pressed={chosen} onClick={() => onChange(!chosen)}
      startIcon={<StarIcon size={20} weight={chosen ? "fill" : "regular"} aria-hidden />}
      sx={{ whiteSpace: "nowrap", bgcolor: chosen ? undefined : "background.raised", ...(onMap && { height: 44, px: 1.5, border: "2px solid", borderColor: "text.primary", "&:hover": { bgcolor: chosen ? undefined : "background.hover" } }) }}>
      {worthLabel}
      {!onMap && !!count && <Typography component="span" variant="body2" sx={{ ml: "auto", pl: 1 }}>{formatCount(count)}</Typography>}
    </Button>
  );
}
