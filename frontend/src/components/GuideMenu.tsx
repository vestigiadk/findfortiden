import { Button, Divider, ListSubheader, Menu, MenuItem, useColorScheme } from "@mui/material";
import { CheckIcon, InfoIcon, ListIcon, MapTrifoldIcon, UserIcon } from "@phosphor-icons/react";
import { useRef, useState } from "react";
import { Link, useLocation } from "react-router";
import { useAccount } from "../account";
import { appearances } from "./Appearance";
import { mapButton } from "./MapLinks";

export const menuId = "menu";
// Dobbelt &, fordi MUI ellers gør linjerne lavere på brede skærme, også når telefonen ligger ned.
const row = { gap: 1.5, "&&": { minHeight: 46 } } as const;

/** Samler det, man sjældent bruger, så det ikke dækker kortet på små skærme. */
export function GuideMenu({ height = 44, onDenmark }: { height?: number; onDenmark?: () => void }) {
  const { search, pathname: here } = useLocation();
  const account = useAccount();
  const { mode = "system", setMode } = useColorScheme();
  const [open, setOpen] = useState(false);
  const button = useRef<HTMLButtonElement>(null);
  const close = () => setOpen(false);
  const link = (pathname: string, name: string, icon: React.ReactNode) => (
    <MenuItem component={Link} to={{ pathname, search }} aria-current={pathname === here ? "page" : undefined} selected={pathname === here} onClick={close} sx={row}>{icon}{name}</MenuItem>
  );
  return (
    <>
      <Button id={menuId} ref={button} aria-haspopup="menu" aria-expanded={open} aria-label="Menu" onClick={() => setOpen(true)} sx={{ ...mapButton, height, flexShrink: 0, p: 0 }}>
        <ListIcon size={24} aria-hidden />
      </Button>
      <Menu open={open} anchorEl={button.current} onClose={close} anchorOrigin={{ vertical: "bottom", horizontal: "right" }} transformOrigin={{ vertical: "top", horizontal: "right" }}
        slotProps={{ list: { "aria-label": "Menu" }, paper: { sx: { mt: 0.75, minWidth: 220, border: "2px solid", borderColor: "text.primary" } } }}>
        {onDenmark && <MenuItem onClick={() => { close(); onDenmark(); }} sx={row}><MapTrifoldIcon size={22} aria-hidden />Vis hele Danmark</MenuItem>}
        {account.enabled && link("/konto", account.data === null ? "Log ind" : "Din konto", <UserIcon size={22} weight={account.data ? "fill" : "regular"} aria-hidden />)}
        {link("/om", "Om guiden", <InfoIcon size={22} aria-hidden />)}
        <Divider role="presentation" component="li" />
        <ListSubheader role="presentation" disableSticky sx={{ bgcolor: "transparent", color: "text.secondary", lineHeight: "36px" }}>Udseende</ListSubheader>
        {appearances.map((c) => (
          <MenuItem key={c.mode} role="menuitemradio" aria-checked={c.mode === mode} onClick={() => { close(); setMode(c.mode); }} sx={row}>
            <c.Icon size={22} aria-hidden />
            <span style={{ flex: 1 }}>{c.name}</span>
            <CheckIcon size={20} aria-hidden style={{ visibility: c.mode === mode ? "visible" : "hidden" }} />
          </MenuItem>
        ))}
      </Menu>
    </>
  );
}
