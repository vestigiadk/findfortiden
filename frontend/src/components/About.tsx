import { Box, Link, Typography } from "@mui/material";
import { useMeta } from "../api/client";
import { formatCount } from "../geo";
import logo from "../assets/vestigia-logo.svg";
import { siteName } from "../site";
import { Page, Section } from "./Page";
import { vestigiaUrl } from "./Vestigia";

export function About({ onBack }: { onBack: () => void }) {
  const { data } = useMeta();
  const updated = data?.updatedAt && new Intl.DateTimeFormat("da-DK", { dateStyle: "long" }).format(new Date(data.updatedAt));
  return (
    <Page title="Om guiden" onBack={onBack}>
      <Section>
        <Typography>
          Her kan du finde {data ? `alle ${formatCount(data.total)}` : "Danmarks"} beskyttede fortidsminder, der står i det officielle register. Guiden er en prototype og ikke en officiel tjeneste.
        </Typography>
      </Section>
      <Section title="Hvem står bag">
        <Link href={vestigiaUrl} sx={{ display: "block", width: "fit-content", mt: 1, mb: 3 }}>
          <Box component="img" src={logo} alt="Vestigia" sx={{ display: "block", height: 104, maxWidth: "100%", width: "auto" }} />
        </Link>
        <Typography>
          {siteName} er lavet af Vestigia, som arbejder med kulturformidling, blandt andet audioguides, plancher og interaktive museumsinstallationer. Vestigia er latin og betyder spor eller fodspor. Derfor er vores mærke et fodaftryk.
        </Typography>
        <Typography>
          Du kan læse mere om os på <Link href={vestigiaUrl}>vestigia.dk</Link>.
        </Typography>
      </Section>
      <Section title="Perioderne">
        <Typography>
          Perioderne vises som jordlag, hvor det ældste ligger nederst. Inddelingen er guidens egen forenkling af registerets dateringer. Mange høje er kun dateret til oldtiden. De vises, når du vælger hele oldtiden, men ikke under de enkelte perioder. På det enkelte fortidsminde følger årstallene styrelsens egen liste over dateringer. Alle årstal er omtrentlige.
        </Typography>
      </Section>
      <Section title="Værd at besøge">
        <Typography>
          Filteret viser de fortidsminder, som registeret udpeger som verdensarv, national eller lokal seværdighed, og dem, der har et skilt på stedet. Vi har selv tilføjet de fem vikingeborge og de to høje i Jelling som verdensarv, fordi registeret mangler dem. Skiltet er med, fordi det gør det lettere at forstå, hvad man ser. Stederne er tegnet lidt større på kortet. Registeret er ikke fuldstændigt, og mange andre fortidsminder er også et besøg værd.
        </Typography>
      </Section>
      <Section title="Gemt og besøgt">
        <Typography>
          Når du gemmer et fortidsminde eller mærker det som besøgt, bliver det {data?.accounts ? "uden en konto " : ""}kun husket i den browser, du bruger. Listen sendes ikke til vores server og følger ikke med til dine andre enheder. Den forsvinder, hvis du sletter browserens data. Safari kan også slette den, hvis der går mere end en uge, uden at du bruger guiden.{data?.accounts && " Er du logget ind, ligger listen på din konto."}
        </Typography>
      </Section>
      <Section title="Din placering">
        <Typography>Når du vælger »I nærheden«, beregner din egen enhed afstandene. Guiden sender ikke din præcise placering til vores server. Kortet viser området omkring dig, så listen og OpenStreetMap modtager det kortudsnit, du ser.</Typography>
      </Section>
      <Section title="Data">
        <Typography>
          Oplysningerne kommer fra <Link href="https://kulturarv.slks.dk/">Fund og Fortidsminder</Link>, som Slots- og Kulturstyrelsen og de arkæologiske museer vedligeholder.{updated && ` De er senest hentet ${updated}.`} Styrelsen angiver, at dokumentationen er udgivet under <Link href="https://creativecommons.org/licenses/by-nc-nd/4.0/deed.da">CC BY-NC-ND 4.0</Link>. Grupperingen af typerne er guidens egen. Det samme er samlingen i listen af fortidsminder med samme navn, som ligger tæt på hinanden.
        </Typography>
      </Section>
      <Section title="Artikler">
        <Typography>
          Mange fortidsminder har et link til en artikel i <Link href="https://trap.lex.dk/">Trap Danmark</Link> eller et andet værk på <Link href="https://lex.dk/">Lex, Danmarks Nationalleksikon</Link>. Guiden finder artiklerne ud fra navn, type og placering og viser kun dem, der passer tydeligt. De almindeligste typer har også et link til en artikel om typen. En del af koblingerne kommer fra <Link href="https://www.wikidata.org/">Wikidata</Link>.
        </Typography>
      </Section>
      <Section title="Parkering, toiletter og kørestol">
        <Typography>
          Oplysningerne kommer fra <Link href="https://www.openstreetmap.org/copyright">OpenStreetMaps bidragydere</Link> (ODbL) og fra GeoFA, hvor kommuner og Naturstyrelsen registrerer friluftsfaciliteter. Data fra GeoFA: <Link href="https://www.geodanmark.dk/home/vejledninger/vilkaar-for-data-anvendelse/">@geodanmark</Link> (CC BY 4.0). Er kilderne uenige om et toilet, viser guiden den dårligste vurdering. Kørestolsadgang er kun vurderet for ganske få fortidsminder.
        </Typography>
      </Section>
      <Section title="Byer, øer og kommuner">
        <Typography>
          Når du søger, foreslår guiden også byer, øer og kommuner. Listen kommer fra <Link href="https://www.openstreetmap.org/copyright">OpenStreetMaps bidragydere</Link> (ODbL) og ligger på guidens egen server, så dine søgninger ikke sendes videre til andre.
        </Typography>
      </Section>
      <Section title="Kort og kildekode">
        <Typography>
          Kortet bygger på data fra <Link href="https://www.openstreetmap.org/copyright">OpenStreetMaps bidragydere</Link>. Terræn, luftfoto og målebordsblade er fra <Link href="https://datafordeler.dk/vejledning/brugervilkaar/dmikg-geografiske-data/">Danmarks Meteorologiske Institut, Kort og Grunddata</Link> (CC BY 4.0). De går gennem guidens egen server, så din adresse ikke sendes videre. Koden er åben og ligger på <Link href="https://github.com/vestigiadk/findfortiden">GitHub</Link>. Her er <Link href="/licenses.txt">licenserne</Link> for de biblioteker og skrifttyper, guiden bruger.
        </Typography>
      </Section>
    </Page>
  );
}
