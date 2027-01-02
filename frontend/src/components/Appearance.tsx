import { Button, Menu, MenuItem, useColorScheme } from "@mui/material";
import { CheckIcon, CircleHalfIcon, type Icon, MoonIcon, SunIcon } from "@phosphor-icons/react";
import { useEffect, useRef, useState } from "react";
import { mapButton } from "./MapLinks";

export const appearances: { mode: "system" | "light" | "dark"; name: string; Icon: Icon }[] = [
  { mode: "system", name: "Som systemet", Icon: CircleHalfIcon },
  { mode: "light", name: "Lyst", Icon: SunIcon },
  { mode: "dark", name: "Mørkt", Icon: MoonIcon },
];

/** Om siden vises mørk lige nu, enten efter eget valg eller systemets. */
export function useDark() {
  const { mode, systemMode } = useColorScheme();
  return (mode === "system" ? systemMode : mode) === "dark";
}

/** Browserens egen ramme skal følge siden og ikke kun systemet. */
export function useBrowserColor() {
  const dark = useDark();
  useEffect(() => {
    document.querySelectorAll('meta[name="theme-color"]').forEach((m) => { m.removeAttribute("media"); m.setAttribute("content", dark ? "#101716" : "#f4f6f3"); });
    document.documentElement.style.colorScheme = dark ? "dark" : "light";
  }, [dark]);
}

/** Vælger lyst eller mørkt udseende. Valget huskes i browseren. */
export function Appearance() {
  const { mode = "system", setMode } = useColorScheme();
  const [open, setOpen] = useState(false);
  const button = useRef<HTMLButtonElement>(null);
  const chosen = appearances.find((c) => c.mode === mode) ?? appearances[0]!;
  return (
    <>
      <Button ref={button} aria-haspopup="menu" aria-expanded={open} aria-label={`Vælg udseende. Nu: ${chosen.name}`} title="Udseende" onClick={() => setOpen(true)} sx={{ ...mapButton, p: 0 }}>
        <chosen.Icon size={24} aria-hidden />
      </Button>
      <Menu open={open} anchorEl={button.current} onClose={() => setOpen(false)} anchorOrigin={{ vertical: "bottom", horizontal: "right" }} transformOrigin={{ vertical: "top", horizontal: "right" }}
        slotProps={{ list: { "aria-label": "Vælg udseende" }, paper: { sx: { mt: 0.75, border: "2px solid", borderColor: "text.primary" } } }}>
        {appearances.map((c) => (
          <MenuItem key={c.mode} role="menuitemradio" aria-checked={c === chosen} selected={c === chosen} onClick={() => { setOpen(false); setMode(c.mode); }} sx={{ gap: 1.5, minHeight: 44 }}>
            <c.Icon size={20} aria-hidden />
            <span style={{ flex: 1 }}>{c.name}</span>
            <CheckIcon size={20} aria-hidden style={{ visibility: c === chosen ? "visible" : "hidden" }} />
          </MenuItem>
        ))}
      </Menu>
    </>
  );
}
