import { Box } from "@mui/material";

/** Guidens monogram, det samme som ikonet i browserens fane. Navnet står altid ved siden af eller på linket. */
export const Logo = ({ size = 36 }: { size?: number }) => <Box component="img" src="/favicon.svg" alt="" sx={{ width: size, height: size, flexShrink: 0, display: "block" }} />;
