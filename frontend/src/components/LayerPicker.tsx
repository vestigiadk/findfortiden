import { Button, Menu, MenuItem, Typography } from "@mui/material";
import { CheckIcon, StackIcon } from "@phosphor-icons/react";
import { useRef, useState } from "react";
import { type LayerId, layers } from "../layers";

/** Vælger, hvilket kort fortidsminderne vises på. */
export function LayerPicker({ chosen, compact, onChange }: { chosen: LayerId | undefined; compact: boolean; onChange: (id: LayerId | undefined) => void }) {
  const [open, setOpen] = useState(false);
  const button = useRef<HTMLButtonElement>(null);
  const name = layers.find((l) => l.id === chosen)?.name;
  return (
    <>
      <Button ref={button} aria-haspopup="menu" aria-expanded={open} aria-label={`Vælg kort. Nu vises ${name}`} onClick={() => setOpen(true)}
        startIcon={compact ? undefined : <StackIcon size={20} aria-hidden />}
        sx={{ height: 44, minWidth: 44, px: compact ? 0 : 1.5, whiteSpace: "nowrap", color: "text.primary", bgcolor: "#fff", border: "2px solid", borderColor: "text.primary", "&:hover": { bgcolor: "#e6ebe4" } }}>
        {compact ? <StackIcon size={24} weight={chosen ? "fill" : "regular"} aria-hidden /> : name}
      </Button>
      <Menu open={open} anchorEl={button.current} onClose={() => setOpen(false)} anchorOrigin={{ vertical: "bottom", horizontal: "right" }} transformOrigin={{ vertical: "top", horizontal: "right" }}
        slotProps={{ list: { "aria-label": "Vælg kort" }, paper: { sx: { mt: 0.75, border: "2px solid", borderColor: "text.primary" } } }}>
        {layers.map((l) => (
          <MenuItem key={l.name} role="menuitemradio" aria-checked={l.id === chosen} selected={l.id === chosen} onClick={() => { setOpen(false); onChange(l.id); }} sx={{ gap: 2, py: 1 }}>
            <span style={{ flex: 1 }}>
              <Typography component="span" sx={{ display: "block", fontWeight: 600 }}>{l.name}</Typography>
              <Typography component="span" variant="body2" color="text.secondary" sx={{ display: "block" }}>{l.description}</Typography>
            </span>
            <CheckIcon size={20} aria-hidden style={{ visibility: l.id === chosen ? "visible" : "hidden" }} />
          </MenuItem>
        ))}
      </Menu>
    </>
  );
}
