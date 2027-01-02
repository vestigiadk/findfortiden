import { Box, Button, Link as MuiLink, Skeleton, Snackbar, Typography } from "@mui/material";
import { ArrowLeftIcon, ArrowSquareOutIcon, BookOpenTextIcon, MagnifyingGlassPlusIcon, NavigationArrowIcon, ShareNetworkIcon } from "@phosphor-icons/react";
import { useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { ApiError, noFilters, useMonument, usePoints } from "../api/client";
import { describeDating } from "../datings";
import { at, distance } from "../geo";
import { articleAbout, KindIcon } from "../kinds";
import { useOnline } from "../offline";
import { directionsLink, osmUrl, usesMapApp } from "../maps";
import { periodOf } from "../periods";
import { frontTitle, siteName } from "../site";
import { MineButtons } from "./Mine";
import { MonumentList, Notice } from "./ResultList";
import { Visit } from "./Visit";
import { Marks } from "./Worth";

const encyclopedia = (url: string) => new URL(url).hostname === "trap.lex.dk" ? "Trap Danmark på Lex" : "Lex – Danmarks Nationalleksikon";

export function Details({ id, onBack, onShow }: { id: number; /** Uden onBack står vejen tilbage uden for indholdet. */ onBack?: () => void; onShow: (lon: number, lat: number) => void }) {
  const { data: m, error, refetch } = useMonument(id);
  const { data: points } = usePoints(noFilters);
  const online = useOnline();
  const [message, setMessage] = useState("");

  useEffect(() => {
    document.title = m ? `${m.name}, ${m.type.toLowerCase()} – ${siteName}` : frontTitle;
    return () => { document.title = frontTitle; };
  }, [m]);

  // Flyt fokus til overskriften, så skærmlæsere opdager, at indholdet er skiftet.
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => { if (m) heading.current?.focus({ preventScroll: true }); }, [m]);

  const neighbours = useMemo(() => {
    if (!m || !points) return [];
    return points.features
      .filter((f) => f.id !== m.id)
      .map((f) => ({ ...f.properties, ...at(f) }))
      .map((other) => ({ ...other, distance: distance(m, other) }))
      .sort((a, b) => a.distance - b.distance).slice(0, 5);
  }, [m, points]);

  const back = onBack && (
    <Box sx={{ position: "sticky", top: 0, zIndex: 1, px: 1.25, py: 0.5, bgcolor: "background.paper" }}>
      <Button onClick={onBack} startIcon={<ArrowLeftIcon size={18} aria-hidden />}>Tilbage til listen</Button>
    </Box>
  );
  if (error) {
    const missing = error instanceof ApiError && error.status === 404;
    return <>{back}<Notice action={missing ? undefined : "Prøv igen"} onAction={() => refetch()}>
      {missing ? "Fortidsmindet findes ikke. Det kan være fjernet fra registeret." : online ? "Fortidsmindet kunne ikke hentes. Tjek din forbindelse." : "Du er uden net. Gemmer du et sted, mens du har forbindelse, kan du også læse om det her uden."}
    </Notice></>;
  }
  if (!m) return <>{back}<Box sx={{ px: 2.5 }} role="status" aria-label="Henter fortidsmindet"><Skeleton height={56} width="70%" /><Skeleton /><Skeleton width="60%" /></Box></>;

  const p = periodOf(m.period);
  const article = articleAbout(m.type);
  const share = async () => {
    const url = `${location.origin}/fortidsminde/${m.id}`;
    try {
      if (navigator.share) await navigator.share({ title: m.name, url });
      else { await navigator.clipboard.writeText(url); setMessage("Linket er kopieret"); }
    } catch (e) {
      if ((e as Error).name !== "AbortError") setMessage(`Kopiér linket selv: ${url}`);
    }
  };
  const facts: [string, ReactNode][] = [
    ["Datering i registeret", m.dating || "Ikke angivet"],
    ["Ansvarligt museum", m.museumUrl ? <MuiLink key="museum" href={m.museumUrl} target="_blank" rel="noreferrer">{m.museum}</MuiLink> : m.museum || "Ikke angivet"],
    ["Koordinater", `${m.lat.toFixed(5)}, ${m.lon.toFixed(5)}`],
  ];
  return (
    <Box component="article" sx={{ pb: 4 }}>
      {back}
      <Box sx={{ px: 2.5 }}>
        <Typography variant="h1" ref={heading} tabIndex={-1} sx={{ "&:focus": { outline: "none" }, hyphens: "auto", overflowWrap: "anywhere" }}>{m.name}</Typography>
        <Box sx={{ display: "flex", alignItems: "center", gap: 1.5, mt: 2 }}>
          <Box sx={{ width: 52, height: 52, flexShrink: 0, borderRadius: "50%", bgcolor: p.color, color: "#fff", display: "grid", placeItems: "center" }}><KindIcon type={m.type} size={30} /></Box>
          <Box>
            <Typography sx={{ fontWeight: 600 }}>{m.type}</Typography>
            <Typography color="text.secondary">{describeDating(m.dating, m.period)}</Typography>
          </Box>
        </Box>
        <Marks attraction={m.attraction} sign={m.sign} />
        {article && (
          <MuiLink href={article.url} target="_blank" rel="noreferrer" sx={{ display: "inline-flex", alignItems: "center", gap: 1.25, mt: 1, minHeight: 44 }}>
            <BookOpenTextIcon size={22} aria-hidden style={{ flexShrink: 0 }} />Læs om {article.about} på Lex
          </MuiLink>
        )}
        <Box sx={{ display: "flex", flexWrap: "wrap", gap: 0.75, mt: 2.5, "& .MuiButton-root": { px: 1.5 } }}>
          <Button variant="contained" startIcon={<NavigationArrowIcon size={20} aria-hidden />} {...directionsLink(m, m.name)}>Find vej</Button>
          <Button variant="outlined" startIcon={<MagnifyingGlassPlusIcon size={20} aria-hidden />} onClick={() => onShow(m.lon, m.lat)}>Zoom ind</Button>
          <Button variant="outlined" startIcon={<ShareNetworkIcon size={20} aria-hidden />} onClick={share}>Del</Button>
        </Box>
        <Box sx={{ display: "flex", gap: 0.75, mt: 0.75, "& .MuiButton-root": { px: 1.5 } }}><MineButtons id={m.id} onMessage={setMessage} /></Box>
        {usesMapApp() && <MuiLink href={osmUrl(m)} target="_blank" rel="noreferrer" variant="body2" sx={{ display: "inline-flex", alignItems: "center", minHeight: 44 }}>Vis på OpenStreetMap</MuiLink>}
        {m.access && <Visit access={m.access} />}
        <Typography variant="body2" sx={{ mt: 2.5, borderLeft: `4px solid ${p.color}`, pl: 1.5 }}>
          Fortidsmindet er beskyttet og må ikke ændres eller beskadiges. Det kan ligge på privat grund, så følg skilte og adgangsregler.
        </Typography>
        {m.articles.length > 0 && <>
          <Typography variant="h2" sx={{ mt: 3 }}>Læs mere</Typography>
          <Box component="ul" sx={{ listStyle: "none", p: 0, m: 0, mt: 0.5 }}>
            {m.articles.map((a) => (
              <li key={a.url}>
                <MuiLink href={a.url} target="_blank" rel="noreferrer" sx={{ display: "flex", alignItems: "center", gap: 1.25, minHeight: 48, py: 0.5 }}>
                  <BookOpenTextIcon size={22} aria-hidden style={{ flexShrink: 0 }} />
                  <Box component="span" sx={{ minWidth: 0, overflowWrap: "anywhere" }}>
                    {a.title}{" "}
                    <Typography component="span" variant="body2" color="text.secondary" sx={{ display: "block" }}>{encyclopedia(a.url)}</Typography>
                  </Box>
                </MuiLink>
              </li>
            ))}
          </Box>
        </>}
      </Box>
      {neighbours.length > 0 && <>
        <Typography variant="h2" sx={{ px: 2.5, mt: 2.5, mb: 0.5 }}>Andre fortidsminder tæt på</Typography>
        <MonumentList rows={neighbours} />
      </>}
      <Box sx={{ px: 2.5 }}>
        <Typography variant="h2" sx={{ mt: 3 }}>Fra registeret</Typography>
        <Box component="dl" sx={{ mt: 1, mb: 0, display: "grid", gridTemplateColumns: "auto minmax(0, 1fr)", rowGap: 1, columnGap: 2, "& dd": { m: 0 }, "& dt": { color: "text.secondary" }, fontSize: 15 }}>
          {facts.filter(([, v]) => v).map(([k, v]) => <Box key={k} sx={{ display: "contents" }}><dt>{k}</dt><dd>{v}</dd></Box>)}
        </Box>
        <MuiLink href={m.sourceUrl} target="_blank" rel="noreferrer" sx={{ display: "inline-flex", alignItems: "center", gap: 0.75, mt: 2, minHeight: 44 }}>
          Se den officielle registrering <ArrowSquareOutIcon size={18} aria-hidden />
        </MuiLink>
      </Box>
      <Snackbar open={!!message} message={message} autoHideDuration={5000} onClose={() => setMessage("")} />
    </Box>
  );
}
