import { Box, Link, type SxProps } from "@mui/material";
import mark from "../assets/vestigia-mark.svg";

export const vestigiaUrl = "https://vestigia.dk/";

const Mark = ({ height }: { height: number }) => <Box component="img" src={mark} alt="" sx={{ height, width: "auto", flexShrink: 0 }} />;

/** Afsenderen under guidens navn. */
export function Sender({ sx }: { sx?: SxProps }) {
  return (
    <Link href={vestigiaUrl} underline="hover" sx={{ display: "flex", width: "fit-content", alignItems: "center", gap: 1.25, mt: 0.5, minHeight: 26, fontSize: 13, lineHeight: 1.2, color: "text.secondary", ...sx }}>
      <Mark height={18} />Vestigia
    </Link>
  );
}

/** Kun fodaftrykket, hvor der ikke er plads til teksten. */
export function SenderMark({ sx }: { sx?: SxProps }) {
  return (
    <Link href={vestigiaUrl} aria-label="Vestigia" title="Vestigia" sx={{ width: 44, height: 40, flexShrink: 0, display: "grid", placeItems: "center", ...sx }}>
      <Mark height={26} />
    </Link>
  );
}
