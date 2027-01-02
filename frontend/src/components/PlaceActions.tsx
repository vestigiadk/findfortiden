import { Box, IconButton, Snackbar } from "@mui/material";
import { MagnifyingGlassPlusIcon, ShareNetworkIcon } from "@phosphor-icons/react";
import { useState } from "react";

/** Zoom ind og del, som står ved siden af »Tilbage til listen«. */
export function PlaceActions({ place: { id, name, lon, lat }, onShow }: { place: { id: number; name: string; lon: number; lat: number }; onShow: (lon: number, lat: number) => void }) {
  const [message, setMessage] = useState("");
  const share = async () => {
    const url = `${location.origin}/fortidsminde/${id}`;
    try {
      if (navigator.share) await navigator.share({ title: name, url });
      else { await navigator.clipboard.writeText(url); setMessage("Linket er kopieret"); }
    } catch (e) {
      if ((e as Error).name !== "AbortError") setMessage(`Kopiér linket selv: ${url}`);
    }
  };
  return (
    <Box sx={{ ml: "auto", display: "flex", flexShrink: 0, "& .MuiIconButton-root": { width: 44, height: 44 } }}>
      <IconButton color="primary" aria-label="Zoom ind" title="Zoom ind" onClick={() => onShow(lon, lat)}><MagnifyingGlassPlusIcon size={22} /></IconButton>
      <IconButton color="primary" aria-label="Del" title="Del" onClick={share}><ShareNetworkIcon size={22} /></IconButton>
      <Snackbar open={!!message} message={message} autoHideDuration={5000} onClose={() => setMessage("")} />
    </Box>
  );
}
