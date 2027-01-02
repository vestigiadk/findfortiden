import { Box, Button, ButtonBase, Skeleton, Typography } from "@mui/material";
import { CaretDownIcon, StackIcon } from "@phosphor-icons/react";
import { type ReactNode, useEffect } from "react";
import { Link, useLocation } from "react-router";
import { type Filters, type Group, type Monument, useGroup } from "../api/client";
import { formatCount, formatDistance } from "../geo";
import { dropHovered, showsOnMap } from "../hovered";
import { KindIcon } from "../kinds";
import { periodOf } from "../periods";
import { nounFor } from "../site";
import { themeColor } from "../theme";
import { MineMarks } from "./Mine";
import { Mark } from "./Worth";

export type Row = Omit<Monument, "dating"> & { distance?: number };
/** En linje i listen: ét fortidsminde eller flere med samme navn tæt på hinanden. */
export type RowGroup = Omit<Group, "first"> & { first: Row };

export function RowList({ groups, open, onToggle, members }: {
  groups: RowGroup[]; open: ReadonlySet<number>; onToggle: (group: number) => void; members: (group: RowGroup) => ReactNode;
}) {
  return (
    <Box component="ul" sx={{ listStyle: "none", m: 0, p: 0 }}>
      {groups.map((g) => (g.count === 1
        ? <MonumentRow key={g.id} row={g.first} />
        : <GroupRow key={g.id} group={g} open={open.has(g.id)} onToggle={() => onToggle(g.id)}>{members(g)}</GroupRow>))}
    </Box>
  );
}

const rowStyle = { width: "100%", textAlign: "left", justifyContent: "flex-start", gap: 1.5, px: 2.5, py: 1.25, minHeight: 60, "&:hover": { bgcolor: "background.hover" }, "&:focus-visible": { outlineOffset: -3 } } as const;

function useDropHovered(id: number) {
  useEffect(() => () => dropHovered(id), [id]);
}

function Icon({ color, small, children }: { color: string | undefined; small?: boolean; children: ReactNode }) {
  const size = small ? 30 : 38;
  return <Box sx={{ width: size, height: size, flexShrink: 0, borderRadius: "50%", bgcolor: color ?? "text.primary", color: color ? "#fff" : "background.paper", display: "grid", placeItems: "center" }}>{children}</Box>;
}

const Distance = ({ m }: { m?: number }) => m !== undefined && <Typography variant="body2" sx={{ whiteSpace: "nowrap" }}>{formatDistance(m)}</Typography>;

/** I en gruppe står navnet allerede øverst, så her er typen overskriften. */
function MonumentRow({ row: m, inGroup = false }: { row: Row; inGroup?: boolean }) {
  const { search } = useLocation();
  useDropHovered(m.id);
  const p = periodOf(m.period);
  return (
    <li>
      <ButtonBase component={Link} to={{ pathname: `/fortidsminde/${m.id}`, search }}
        {...showsOnMap(m)} sx={{ ...rowStyle, ...(inGroup && { py: 0.75, minHeight: 52 }) }}>
        <Icon color={p.color} small={inGroup}><KindIcon type={m.type} size={inGroup ? 18 : 22} /></Icon>
        <Box sx={{ minWidth: 0, flex: 1 }}>
          <Typography sx={{ fontWeight: 600, lineHeight: 1.3 }}>{inGroup ? m.type : m.name}</Typography>
          <Typography variant="body2" color="text.secondary">{inGroup ? p.label : `${m.type}, ${p.label.toLowerCase()}`}</Typography>
          <Mark attraction={m.attraction} sign={m.sign} visit={m.visit} />
        </Box>
        <MineMarks id={m.id} />
        <Distance m={m.distance} />
      </ButtonBase>
    </li>
  );
}

function GroupRow({ group: { id, count, types, periods, sign, first }, open, onToggle, children }: { group: RowGroup; open: boolean; onToggle: () => void; children: ReactNode }) {
  useDropHovered(first.id);
  const kinds = types.length > 2 ? `${types.length} forskellige typer` : types.map((t, i) => (i ? t.toLowerCase() : t)).join(" og ");
  return (
    <li>
      <ButtonBase onClick={onToggle} aria-expanded={open} aria-controls={open ? `group-${id}` : undefined} {...showsOnMap(first)} sx={rowStyle}>
        <Icon color={periods.length === 1 ? periodOf(first.period).color : undefined}>{types.length === 1 ? <KindIcon type={first.type} size={22} /> : <StackIcon size={22} aria-hidden />}</Icon>
        <Box sx={{ minWidth: 0, flex: 1 }}>
          <Typography sx={{ fontWeight: 600, lineHeight: 1.3 }}>{first.name}, {formatCount(count)} {nounFor(first.visit ? "buildings" : "monuments")}</Typography>
          <Typography variant="body2" color="text.secondary">{kinds}</Typography>
          <Mark attraction={first.attraction} sign={sign} visit={first.visit} />
        </Box>
        <Distance m={first.distance} />
        <CaretDownIcon size={18} aria-hidden style={{ flexShrink: 0, transform: open ? "rotate(180deg)" : undefined }} />
      </ButtonBase>
      {open && <Box id={`group-${id}`} sx={{ ml: 4.75, borderLeft: `2px solid ${themeColor("divider")}` }}>{children}</Box>}
    </li>
  );
}

/** Fortidsminder hver for sig. Med group er de medlemmer af gruppen med det navn. */
export const MonumentList = ({ rows, group }: { rows: Row[]; group?: string }) => (
  <Box component="ul" aria-label={group} sx={{ listStyle: "none", m: 0, p: 0 }}>{rows.map((m) => <MonumentRow key={m.id} row={m} inGroup={!!group} />)}</Box>
);

/** Henter gruppens fortidsminder, når den foldes ud. */
export function FetchedMembers({ group, filters, bbox }: { group: RowGroup; filters: Filters; bbox?: string }) {
  const { data, error, refetch, hasNextPage, isFetchingNextPage, fetchNextPage } = useGroup(group.id, filters, bbox);
  if (error) return <Notice action="Prøv igen" onAction={() => refetch()}>Stederne kunne ikke hentes.</Notice>;
  if (!data) return <LoadingRows />;
  return <>
    <MonumentList group={group.first.name} rows={data.pages.flatMap((p) => p.items)} />
    {hasNextPage && <Box sx={{ px: 2.5, py: 1 }}><Button fullWidth variant="outlined" loading={isFetchingNextPage} onClick={() => fetchNextPage()}>Vis flere i gruppen</Button></Box>}
  </>;
}

export function LoadingRows() {
  return (
    <Box aria-label="Henter steder" role="status" sx={{ px: 2.5 }}>
      {[70, 55, 80, 60].map((w) => (
        <Box key={w} sx={{ display: "flex", gap: 1.5, py: 1.25 }}>
          <Skeleton variant="circular" width={38} height={38} />
          <Box sx={{ flex: 1 }}><Skeleton width={`${w}%`} /><Skeleton width="45%" /></Box>
        </Box>
      ))}
    </Box>
  );
}

export function Notice({ children, action, onAction }: { children: ReactNode; action?: string; onAction?: () => void }) {
  return (
    <Box sx={{ px: 2.5, py: 2 }}>
      <Typography>{children}</Typography>
      {action && <Button variant="outlined" onClick={onAction} sx={{ mt: 1.5 }}>{action}</Button>}
    </Box>
  );
}
