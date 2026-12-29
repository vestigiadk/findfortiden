import { Box, Button, IconButton, InputAdornment, InputBase, Typography } from "@mui/material";
import { GpsFixIcon, MagnifyingGlassIcon, XIcon } from "@phosphor-icons/react";
import { useEffect, useState } from "react";
import type { Filters, TypeCount } from "../api/client";
import { labelOf, periodOf } from "../periods";
import { ink } from "../theme";
import { TypePicker } from "./TypePicker";
import { worthLabel } from "./Worth";

type Props = {
  filters: Filters;
  types: TypeCount[];
  near: boolean;
  locating: boolean;
  onChange: (change: Partial<Filters>) => void;
  onNear: () => void;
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

export function FilterBar({ filters, types, near, locating, onChange, onNear }: Props) {
  return (
    <Box sx={{ display: "flex", gap: 1 }}>
      <TypePicker types={types} chosen={filters.types} onChange={(t) => onChange({ types: t })} />
      <Button variant={near ? "contained" : "outlined"} aria-pressed={near} onClick={onNear} loading={locating} loadingPosition="start"
        startIcon={<GpsFixIcon size={20} aria-hidden />} sx={{ whiteSpace: "nowrap", bgcolor: near ? undefined : "#fff" }}>
        I nærheden
      </Button>
    </Box>
  );
}

/** De valgte filtre, som kan fjernes enkeltvis. */
export function FilterTags({ filters, onChange }: { filters: Filters; onChange: (change: Partial<Filters>) => void }) {
  const tags = [
    ...(filters.worth ? [{ key: "worth", label: worthLabel, color: ink, change: { worth: false } }] : []),
    ...filters.periods.map((p) => ({ key: `p${p}`, label: labelOf(p), color: periodOf(p).color, change: { periods: filters.periods.filter((x) => x !== p) } })),
    ...filters.types.map((t) => ({ key: `t${t}`, label: t, color: ink, change: { types: filters.types.filter((x) => x !== t) } })),
  ];
  if (!tags.length) return null;
  return (
    <Box sx={{ display: "flex", flexWrap: "wrap", gap: 0.75, px: 2.5, pb: 1, maxHeight: 132, overflowY: "auto" }}>
      {tags.map((t) => (
        <Box key={t.key} sx={{ display: "inline-flex", alignItems: "center", minWidth: 0, bgcolor: t.color, color: "#fff", borderRadius: 1, pl: 1.25 }}>
          <Typography variant="body2" noWrap sx={{ fontWeight: 600 }}>{t.label}</Typography>
          <IconButton size="small" aria-label={`Fjern ${t.label}`} onClick={() => onChange(t.change)} sx={{ color: "inherit", width: 34, height: 34 }}><XIcon size={15} /></IconButton>
        </Box>
      ))}
      {tags.length > 1 && <Button size="small" onClick={() => onChange({ periods: [], types: [], worth: false })} sx={{ minHeight: 34, py: 0 }}>Ryd alle</Button>}
    </Box>
  );
}
