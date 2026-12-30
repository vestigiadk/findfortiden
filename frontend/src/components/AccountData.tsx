import { Alert, Box, Button, Link as MuiLink, Typography } from "@mui/material";
import { DownloadSimpleIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { Link, useLocation } from "react-router";
import { dataQuery, useAccount } from "../account";
import type { components } from "../api/schema";
import { formatCount } from "../geo";
import { mineLabels, useMine } from "../mine";
import { Page } from "./Account";
import { LoadingRows, Notice } from "./ResultList";

type Mark = components["schemas"]["AccountData"]["marks"][number];

const time = new Intl.DateTimeFormat("da-DK", { dateStyle: "long", timeStyle: "short" });
const when = (iso: string) => time.format(new Date(iso));

/** Alt, vi har gemt om brugeren. De samme oplysninger kan hentes som PDF og JSON. */
export function AccountData({ onBack }: { onBack: () => void }) {
  const { search } = useLocation();
  const { data: account, error: accountError, refetch: refetchAccount } = useAccount();
  const pending = Object.keys(useMine().udestaar).length;
  // Venter på kontoen, så ændringer fra denne browser når at komme med.
  const { data, error: dataError, refetch: refetchData } = useQuery({ ...dataQuery, enabled: !!account });
  const error = account === undefined ? accountError : dataError;
  const refetch = () => { if (account) refetchData(); else refetchAccount(); };
  const toAccount = { pathname: "/konto", search };
  if (account !== null && !data && !error) return <LoadingRows />;
  return (
    <Page title="Dine data" back="Tilbage til din konto" onBack={onBack}>
      {account === null ? <Typography><MuiLink component={Link} to={toAccount}>Log ind</MuiLink> for at se, hvad vi har gemt om dig.</Typography>
        : !data ? <Box sx={{ mx: -2.5 }}><Notice action="Prøv igen" onAction={() => refetch()}>Dine data kunne ikke hentes. Tjek din forbindelse.</Notice></Box>
          : <>
            <Typography>Her er alt, vi har gemt om dig. Du kan hente det som et dokument eller som en fil, andre programmer kan læse.</Typography>
            <Box sx={{ display: "flex", flexWrap: "wrap", gap: 1, mt: 2 }}>
              <Button variant="outlined" href="/api/v1/account/data.pdf" download startIcon={<DownloadSimpleIcon size={20} aria-hidden />}>Hent som PDF</Button>
              <Button variant="outlined" href="/api/v1/account/data" download="find-fortiden-mine-data.json" startIcon={<DownloadSimpleIcon size={20} aria-hidden />}>Hent som JSON</Button>
            </Box>
            {pending > 0 && <Alert severity="info" sx={{ mt: 2 }}>De seneste ændringer i denne browser er ikke sendt til kontoen endnu og er derfor ikke med.</Alert>}
            <Typography variant="h2">Konto</Typography>
            <Typography sx={{ overflowWrap: "anywhere" }}>{data.account.email}</Typography>
            <Typography>Oprettet {when(data.account.createdAt)}</Typography>
            <Marks title={mineLabels.gemt} none="Du har ikke gemt nogen fortidsminder." marks={data.marks.filter((m) => m.kind === "saved")} />
            <Marks title={mineLabels.besoegt} none="Du har ikke mærket nogen fortidsminder som besøgt." marks={data.marks.filter((m) => m.kind === "visited")} />
            <Typography variant="h2">Browsere, der er logget ind</Typography>
            <List>{data.sessions.map((s, i) => <li key={i}>Sidst brugt {when(s.lastUsedAt)}{s.current && " (den, du bruger nu)"}</li>)}</List>
            <Typography variant="body2" color="text.secondary">Tidspunktet opdateres højst én gang i døgnet. Vi gemmer ikke, hvilken enhed det er.</Typography>
            <Typography variant="h2">Koder sendt til dig på mail</Typography>
            {data.logins.length ? <List>{data.logins.map((l, i) => <li key={i}>Sendt {when(l.sentAt)}</li>)}</List> : <Typography>Ingen inden for det seneste døgn.</Typography>}
            {data.about.map((a) => <div key={a.title}><Typography variant="h2">{a.title}</Typography><Typography>{a.text}</Typography></div>)}
            <Typography variant="h2">Dataansvarlig</Typography>
            <Typography>{data.controller.name}<br />{data.controller.address}<br />CVR-nr.: {data.controller.cvr}</Typography>
            <Typography sx={{ mt: 3 }}>Vil du have det hele slettet? <MuiLink component={Link} to={toAccount}>Bed os glemme dig</MuiLink></Typography>
          </>}
    </Page>
  );
}

const List = ({ children }: { children: ReactNode }) => <Box component="ul" sx={{ listStyle: "none", p: 0, m: 0, "& li": { py: 0.5 } }}>{children}</Box>;

function Marks({ title, none, marks }: { title: string; none: string; marks: Mark[] }) {
  const { search } = useLocation();
  return (
    <>
      <Typography variant="h2">{title} ({formatCount(marks.length)})</Typography>
      {marks.length ? <List>{marks.map((m) => (
        <li key={m.monumentId}>
          {m.name ? <MuiLink component={Link} to={{ pathname: `/fortidsminde/${m.monumentId}`, search }}>{m.name}</MuiLink> : `Nr. ${m.monumentId}, som ikke længere er i registeret`}
          <Typography variant="body2" color="text.secondary">{m.type && `${m.type}, `}mærket {when(m.markedAt)}</Typography>
        </li>
      ))}</List> : <Typography>{none}</Typography>}
    </>
  );
}
