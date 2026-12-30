import { Alert, Box, Button, Link as MuiLink, TextField, Typography } from "@mui/material";
import { ArrowLeftIcon, ListMagnifyingGlassIcon } from "@phosphor-icons/react";
import { useQueryClient } from "@tanstack/react-query";
import { type SubmitEvent, type ReactNode, useEffect, useRef, useState } from "react";
import { Link, useLocation } from "react-router";
import { type Account as AccountInfo, accountQuery, deleteAccount, enterCode, logout, requestCode, useAccount } from "../account";
import { ApiError } from "../api/client";
import { formatCount } from "../geo";
import { countOf, useMine } from "../mine";
import { frontTitle, siteName } from "../site";
import { LoadingRows, Notice } from "./ResultList";

export function Page({ title, back = "Tilbage til listen", onBack, children }: { title: string; back?: string; onBack: () => void; children: ReactNode }) {
  useEffect(() => {
    document.title = `${title} – ${siteName}`;
    return () => { document.title = frontTitle; };
  }, [title]);
  return (
    <Box component="article" sx={{ pb: 4 }}>
      <Button onClick={onBack} startIcon={<ArrowLeftIcon size={18} aria-hidden />} sx={{ ml: 1.25, my: 0.5 }}>{back}</Button>
      <Box sx={{ px: 2.5, "& h2": { mt: 3, mb: 0.5 } }}>
        <Typography variant="h1" sx={{ mb: 1.5 }}>{title}</Typography>
        {children}
      </Box>
    </Box>
  );
}

const messageOf = (e: unknown) => (e instanceof ApiError ? e.message : "Der er ingen forbindelse. Prøv igen, når du har net.");

/** Kører en handling ad gangen og husker fejlen, til man prøver igen. */
function useAction() {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const run = async (work: () => Promise<unknown>) => {
    setBusy(true);
    setError("");
    try { await work(); } catch (e) { setError(messageOf(e)); } finally { setBusy(false); }
  };
  return { busy, error, run, clear: () => setError("") };
}

export function Account({ onBack }: { onBack: () => void }) {
  const { enabled, data, error, refetch } = useAccount();
  const [forgotten, setForgotten] = useState(false);
  if (error && !data) return <Page title="Din konto" onBack={onBack}><Box sx={{ mx: -2.5 }}><Notice action="Prøv igen" onAction={() => refetch()}>Kontoen kunne ikke hentes. Tjek din forbindelse.</Notice></Box></Page>;
  if (enabled !== false && data === undefined) return <LoadingRows />;
  return <Page title="Din konto" onBack={onBack}>{data ? <SignedIn account={data} onForgotten={() => setForgotten(true)} />
    : forgotten ? <Alert severity="success">Vi har glemt dig. Din konto og alle dine steder er slettet.</Alert>
      : <SignIn />}</Page>;
}

// På en telefon kan siden blive hentet igen, mens man finder koden i sin mail.
const waitingKey = "login-mail";
function remember(email: string) {
  try { if (email) sessionStorage.setItem(waitingKey, email); else sessionStorage.removeItem(waitingKey); } catch { /* Så må man bede om en ny kode. */ }
}
function remembered() {
  try { return sessionStorage.getItem(waitingKey) ?? ""; } catch { return ""; }
}

function SignIn() {
  const { search } = useLocation();
  const client = useQueryClient();
  const mine = useMine();
  const [email, setEmail] = useState(remembered() || mine.konto || "");
  const [sentTo, setSentTo] = useState(remembered);
  const [code, setCode] = useState("");
  const { busy, error, run, clear } = useAction();
  const codeField = useRef<HTMLInputElement>(null);
  const moved = useRef(false);
  useEffect(() => { if (moved.current && sentTo) codeField.current?.focus(); }, [sentTo]);

  const send = (e: SubmitEvent) => {
    e.preventDefault();
    run(async () => { await requestCode(email); remember(email.trim()); moved.current = true; setCode(""); setSentTo(email.trim()); });
  };
  const enter = (e: SubmitEvent) => {
    e.preventDefault();
    run(async () => { await enterCode(code); remember(""); await client.fetchQuery({ ...accountQuery, staleTime: 0 }); });
  };
  const restart = () => { remember(""); clear(); setSentTo(""); };
  const form = { display: "grid", gap: 1.5, mt: 2 };

  if (sentTo) return (
    <>
      <Typography>Vi har sendt en kode på seks cifre til <strong style={{ overflowWrap: "anywhere" }}>{sentTo}</strong>. Den virker i 10 minutter. Kig i mappen med uønsket mail, hvis den ikke kommer.</Typography>
      <Box component="form" onSubmit={enter} noValidate sx={form}>
        <TextField label="Kode" value={code} onChange={(e) => setCode(e.target.value)} inputRef={codeField} required error={!!error}
          slotProps={{ htmlInput: { inputMode: "numeric", autoComplete: "one-time-code", maxLength: 9 } }} />
        {error && <Alert severity="error">{error}</Alert>}
        <Button type="submit" variant="contained" loading={busy} disabled={code.replace(/\s/g, "").length !== 6}>Log ind</Button>
        <Button onClick={restart} disabled={busy}>Få en ny kode</Button>
      </Box>
    </>
  );
  return (
    <>
      <Typography>{mine.konto || mine.loggetUd
        ? "Du er blevet logget ud. Log ind igen for at se listen på din konto."
        : "Med en konto følger dine gemte og besøgte steder med fra telefon til computer. Har du allerede gemt steder i denne browser, kommer de med."}</Typography>
      <Box component="form" onSubmit={send} noValidate sx={form}>
        <TextField label="Mailadresse" type="email" value={email} onChange={(e) => setEmail(e.target.value)} required error={!!error} slotProps={{ htmlInput: { autoComplete: "email", maxLength: 254 } }} />
        {error && <Alert severity="error">{error}</Alert>}
        <Button type="submit" variant="contained" loading={busy} disabled={!email.trim()}>Send kode</Button>
      </Box>
      <Typography sx={{ mt: 2 }}>Du får en kode på mail og skal ikke finde på en adgangskode. Kontoen oprettes, første gang du logger ind. <MuiLink component={Link} to={{ pathname: "/privatliv", search }}>Sådan bruger vi dine oplysninger</MuiLink></Typography>
    </>
  );
}

function SignedIn({ account, onForgotten }: { account: AccountInfo; onForgotten: () => void }) {
  const { search } = useLocation();
  const client = useQueryClient();
  const mine = useMine();
  const [confirming, setConfirming] = useState(false);
  const { busy, error, run } = useAction();
  const signedOut = () => client.setQueryData(accountQuery.queryKey, null);
  const pending = Object.keys(mine.udestaar).length;
  return (
    <>
      <Typography>Du er logget ind som <strong style={{ overflowWrap: "anywhere" }}>{account.email}</strong>.</Typography>
      <Typography sx={{ mt: 1 }}>Du har gemt {formatCount(countOf(mine, "gemt"))} og besøgt {formatCount(countOf(mine, "besoegt"))}. {pending > 0
        ? "De seneste ændringer bliver sendt til kontoen, når du har net."
        : "Listen er den samme på alle enheder, hvor du er logget ind."}</Typography>
      <Button variant="outlined" disabled={busy} onClick={() => run(async () => { await logout(); signedOut(); })} sx={{ mt: 2 }}>Log ud</Button>
      <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>Når du logger ud, fjernes listen fra denne browser, men den bliver på kontoen.</Typography>
      <Typography variant="h2">Dine data</Typography>
      <Typography>Se alt, vi har gemt om dig, og hent det som PDF eller JSON.</Typography>
      <Button variant="outlined" component={Link} to={{ pathname: "/konto/data", search }} startIcon={<ListMagnifyingGlassIcon size={20} aria-hidden />} sx={{ mt: 1.5 }}>Se dine data</Button>
      <Typography variant="h2">Glem mig</Typography>
      <Typography>Vi sletter din mailadresse, dine steder og dine login med det samme, og det kan ikke fortrydes. Dine andre enheder rydder deres egen kopi af listen, næste gang du åbner guiden på dem. Vores sikkerhedskopier overskrives efter syv dage, og vores mailleverandør sletter din adresse efter 28 dage. <MuiLink component={Link} to={{ pathname: "/privatliv", search }}>Læs mere</MuiLink></Typography>
      {error && <Alert severity="error" sx={{ mt: 2 }}>{error}</Alert>}
      <Box sx={{ display: "flex", flexWrap: "wrap", gap: 1, mt: 1.5 }}>
        {confirming ? <>
          <Button autoFocus onClick={() => setConfirming(false)} disabled={busy} variant="outlined">Behold kontoen</Button>
          <Button color="error" variant="contained" loading={busy} onClick={() => run(async () => { await deleteAccount(); onForgotten(); signedOut(); })}>Slet alt om mig</Button>
        </> : <Button color="error" variant="outlined" disabled={busy} onClick={() => setConfirming(true)}>Glem mig</Button>}
      </Box>
      <Typography sx={{ mt: 3 }}><MuiLink component={Link} to={{ pathname: "/privatliv", search }}>Sådan bruger vi dine oplysninger</MuiLink></Typography>
    </>
  );
}
