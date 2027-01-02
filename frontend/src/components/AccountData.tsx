import { Alert, Box, Button, Link as MuiLink, Typography } from "@mui/material";
import { DownloadSimpleIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { Link, useLocation } from "react-router";
import { dataQuery, useAccount } from "../account";
import type { components } from "../api/schema";
import { formatCount } from "../geo";
import { mineLabels, useMine } from "../mine";
import { Page, Section } from "./Page";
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
  const page = (children: ReactNode) => <Page title="Dine data" back="Tilbage til din konto" onBack={onBack}>{children}</Page>;
  if (account === null) return page(<Section><Typography><MuiLink component={Link} to={toAccount}>Log ind</MuiLink> for at se, hvad vi har gemt om dig.</Typography></Section>);
  if (!data) return page(<Section><Box sx={{ mx: -2.5 }}>{error ? <Notice action="Prøv igen" onAction={refetch}>Dine data kunne ikke hentes. Tjek din forbindelse.</Notice> : <LoadingRows />}</Box></Section>);
  return page(
    <>
      <Section>
        <Typography>Her er alt, vi har gemt om dig. Du kan hente det som et dokument eller som en fil, andre programmer kan læse.</Typography>
        <Box sx={{ display: "flex", flexWrap: "wrap", gap: 1 }}>
          <Button variant="outlined" href="/api/v1/account/data.pdf" download startIcon={<DownloadSimpleIcon size={20} aria-hidden />}>Hent som PDF</Button>
          <Button variant="outlined" href="/api/v1/account/data" download="find-fortiden-mine-data.json" startIcon={<DownloadSimpleIcon size={20} aria-hidden />}>Hent som JSON</Button>
        </Box>
        {pending > 0 && <Alert severity="info">De seneste ændringer på denne enhed er ikke sendt til kontoen endnu og er derfor ikke med.</Alert>}
      </Section>
      <Section title="Konto">
        <Typography><span style={{ overflowWrap: "anywhere" }}>{data.account.email}</span><br />Oprettet {when(data.account.createdAt)}</Typography>
      </Section>
      <Marks title={mineLabels.gemt} none="Du har ikke gemt nogen fortidsminder." marks={data.marks.filter((m) => m.kind === "saved")} />
      <Marks title={mineLabels.besoegt} none="Du har ikke markeret nogen fortidsminder som besøgt." marks={data.marks.filter((m) => m.kind === "visited")} />
      <Section title="Browsere, der er logget ind">
        <List>{data.sessions.map((s, i) => <li key={i}>Sidst brugt {when(s.lastUsedAt)}{s.current && " (den, du bruger nu)"}{s.remember && ". Du har bedt om at blive husket."}</li>)}</List>
        <Typography variant="body2" color="text.secondary">Tidspunktet opdateres højst én gang i døgnet. Vi gemmer ikke, hvilken enhed det er.</Typography>
      </Section>
      <Section title="Koder sendt til dig på mail">
        {data.logins.length ? <List>{data.logins.map((l, i) => <li key={i}>Sendt {when(l.sentAt)}</li>)}</List> : <Typography>Ingen inden for det seneste døgn.</Typography>}
      </Section>
      {data.about.map((a) => <Section key={a.title} title={a.title}><Typography>{a.text}</Typography></Section>)}
      <Section title="Dataansvarlig">
        <Typography>{data.controller.name}<br />{data.controller.address}<br />CVR-nr.: {data.controller.cvr}<br /><MuiLink href={`mailto:${data.controller.email}`}>{data.controller.email}</MuiLink></Typography>
        <Typography>Vil du have det hele slettet? <MuiLink component={Link} to={toAccount}>Bed os glemme dig</MuiLink></Typography>
      </Section>
    </>,
  );
}

const List = ({ children }: { children: ReactNode }) => <Box component="ul" sx={{ listStyle: "none", p: 0, m: 0, "& li": { py: 0.5 } }}>{children}</Box>;

function Marks({ title, none, marks }: { title: string; none: string; marks: Mark[] }) {
  const { search } = useLocation();
  return (
    <Section title={`${title} (${formatCount(marks.length)})`}>
      {marks.length ? <List>{marks.map((m) => (
        <li key={m.monumentId}>
          {m.name ? <MuiLink component={Link} to={{ pathname: `/fortidsminde/${m.monumentId}`, search }}>{m.name}</MuiLink> : `Nr. ${m.monumentId}, som ikke længere er i registeret`}
          <Typography variant="body2" color="text.secondary">{m.type && `${m.type}, `}markeret {when(m.markedAt)}</Typography>
        </li>
      ))}</List> : <Typography>{none}</Typography>}
    </Section>
  );
}
