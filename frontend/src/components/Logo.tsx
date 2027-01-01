import { Box } from "@mui/material";

/** Guidens logo. Ikonet i fanen er firkantet, for Safari lægger en hvid plade bag et rundt. Her klippes det til en cirkel. Navnet står altid ved siden af eller på linket. */
export const Logo = ({ size = 36 }: { size?: number }) => <Box component="img" src="/favicon.svg" alt="" sx={{ borderRadius: "50%", width: size, height: size, flexShrink: 0, display: "block" }} />;
