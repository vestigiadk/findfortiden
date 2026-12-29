import { Autocomplete, Box, Button, IconButton, InputAdornment, InputBase, TextField, Typography } from "@mui/material";
import { GpsFixIcon, MagnifyingGlassIcon, XIcon } from "@phosphor-icons/react";
import { useEffect, useState } from "react";
import type { Filters } from "../api/client";
import { formatCount } from "../geo";
import { KindIcon } from "../kinds";
import { periodOf } from "../periods";

type Props = {
  filters: Filters;
  types: { name: string; count: number }[];
  near: boolean;
  locating: boolean;
  onChange: (change: Partial<Filters>) => void;
  onNear: () => void;
  onFocus?: () => void;
};

export function SearchField({ value, onChange, onFocus }: { value: string; onChange: (q: string) => void; onFocus?: () => void }) {
  const [text, setText] = useState(value);
  useEffect(() => setText(value), [value]);
  useEffect(() => {
    if (text.trim() === value) return;
    const timer = setTimeout(() => onChange(text.trim()), 300);
    return () => clearTimeout(timer);
  }, [text, value, onChange]);
  return (
    <Box component="form" role="search" onSubmit={(e) => { e.preventDefault(); onChange(text.trim()); (document.activeElement as HTMLElement | null)?.blur(); }}
      sx={{ bgcolor: "#fff", border: "2px solid", borderColor: "text.primary", borderRadius: 1.5, "&:focus-within": { boxShadow: "0 0 0 3px #e0a400" } }}>
      <InputBase fullWidth value={text} onChange={(e) => setText(e.target.value)} onFocus={onFocus} placeholder="Søg efter sted, type eller nummer"
        inputProps={{ "aria-label": "Søg efter fortidsminder", maxLength: 100, enterKeyHint: "search" }}
        sx={{ height: 46, px: 1.25, "& input:focus-visible": { outline: "none" } }}
        startAdornment={<InputAdornment position="start"><MagnifyingGlassIcon size={22} color="#1d2b2a" aria-hidden /></InputAdornment>}
        endAdornment={text && <IconButton aria-label="Ryd søgning" onClick={() => { setText(""); onChange(""); }}><XIcon size={18} /></IconButton>} />
    </Box>
  );
}

export function FilterBar({ filters, types, near, locating, onChange, onNear, onFocus }: Props) {
  return (
    <Box sx={{ display: "flex", gap: 1 }}>
      <Autocomplete size="small" sx={{ flex: 1, minWidth: 0 }} options={types} value={types.find((t) => t.name === filters.type) ?? null}
        getOptionLabel={(t) => t.name} getOptionKey={(t) => t.name} isOptionEqualToValue={(a, b) => a.name === b.name}
        onChange={(_, t) => onChange({ type: t?.name ?? "" })} onOpen={onFocus} noOptionsText="Ingen typer matcher"
        slotProps={{ popper: { placement: "bottom-start", style: { width: 300 } } }}
        clearText="Ryd type" openText="Vis typer" closeText="Luk"
        renderOption={({ key, ...props }, t) => (
          <Box component="li" key={key} {...props} sx={{ gap: 1.25, minHeight: 44 }}>
            <KindIcon type={t.name} size={20} /><span>{t.name}</span>
            <Typography component="span" variant="body2" color="text.secondary" sx={{ ml: "auto" }}>{formatCount(t.count)}</Typography>
          </Box>
        )}
        renderInput={(params) => <TextField {...params} label="Type" sx={{ "& .MuiInputBase-root": { minHeight: 44, bgcolor: "#fff" } }} />} />
      <Button variant={near ? "contained" : "outlined"} aria-pressed={near} onClick={onNear} loading={locating} loadingPosition="start"
        startIcon={<GpsFixIcon size={20} aria-hidden />} sx={{ whiteSpace: "nowrap", bgcolor: near ? undefined : "#fff" }}>
        Nær mig
      </Button>
    </Box>
  );
}

export function PeriodTag({ period, onClear }: { period: string; onClear: () => void }) {
  const p = periodOf(period);
  return (
    <Box sx={{ display: "inline-flex", alignItems: "center", bgcolor: p.color, color: "#fff", borderRadius: 1, pl: 1.5, alignSelf: "flex-start" }}>
      <Typography variant="body2" sx={{ fontWeight: 600 }}>{p.label}</Typography>
      <IconButton size="small" aria-label={`Fjern ${p.label}`} onClick={onClear} sx={{ color: "inherit", width: 40, height: 36 }}><XIcon size={16} /></IconButton>
    </Box>
  );
}
