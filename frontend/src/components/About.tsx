import { Box, Button, Link, Typography } from "@mui/material";
import { ArrowLeftIcon } from "@phosphor-icons/react";
import { useEffect } from "react";
import { useMeta } from "../api/client";
import { formatCount } from "../geo";
import { frontTitle, siteName } from "../site";

export function About({ onBack }: { onBack: () => void }) {
  const { data } = useMeta();
  useEffect(() => {
    document.title = `Om guiden – ${siteName}`;
    return () => { document.title = frontTitle; };
  }, []);
  const updated = data?.updatedAt && new Intl.DateTimeFormat("da-DK", { dateStyle: "long" }).format(new Date(data.updatedAt));
  return (
    <Box component="article" sx={{ pb: 4 }}>
      <Button onClick={onBack} startIcon={<ArrowLeftIcon size={18} aria-hidden />} sx={{ ml: 1.25, my: 0.5 }}>Tilbage til listen</Button>
      <Box sx={{ px: 2.5, "& h2": { mt: 3, mb: 0.5 } }}>
        <Typography variant="h1">Om guiden</Typography>
        <Typography sx={{ mt: 1.5 }}>
          Her kan du finde {data ? `alle ${formatCount(data.total)}` : "Danmarks"} beskyttede fortidsminder, der står i det officielle register. Guiden er en prototype og ikke en officiel tjeneste.
        </Typography>
        <Typography variant="h2">Perioderne</Typography>
        <Typography>
          Perioderne vises som jordlag, hvor det ældste ligger nederst. Inddelingen er guidens egen forenkling af registerets dateringer. Mange høje er kun dateret til oldtiden. De vises, når du vælger hele oldtiden, men ikke under de enkelte perioder. På det enkelte fortidsminde følger årstallene styrelsens egen liste over dateringer. Alle årstal er omtrentlige.
        </Typography>
        <Typography variant="h2">Værd at besøge</Typography>
        <Typography>
          Filteret viser de fortidsminder, som registeret udpeger som verdensarv, national eller lokal seværdighed, og dem, der har et skilt på stedet. Vi har selv tilføjet de fem vikingeborge og de to høje i Jelling som verdensarv, fordi registeret mangler dem. Skiltet er med, fordi det gør det lettere at forstå, hvad man ser. Stederne er tegnet lidt større på kortet. Registeret er ikke fuldstændigt, og mange andre fortidsminder er også et besøg værd.
        </Typography>
        <Typography variant="h2">Gemt og besøgt</Typography>
        <Typography>
          Når du gemmer et fortidsminde eller mærker det som besøgt, bliver det {data?.accounts ? "uden en konto " : ""}kun husket i den browser, du bruger. Listen sendes ikke til vores server og følger ikke med til dine andre enheder. Den forsvinder, hvis du sletter browserens data. Safari kan også slette den, hvis der går mere end en uge, uden at du bruger guiden.{data?.accounts && " Er du logget ind, ligger listen på din konto."}
        </Typography>
        <Typography variant="h2">Din placering</Typography>
        <Typography>Når du vælger »I nærheden«, beregner din egen enhed afstandene. Guiden sender ikke din præcise placering til vores server. Kortet viser området omkring dig, så listen og OpenStreetMap modtager det kortudsnit, du ser.</Typography>
        <Typography variant="h2">Data</Typography>
        <Typography>
          Oplysningerne kommer fra <Link href="https://kulturarv.slks.dk/">Fund og Fortidsminder</Link>, som Slots- og Kulturstyrelsen og de arkæologiske museer vedligeholder.{updated && ` De er senest hentet ${updated}.`} Styrelsen angiver, at dokumentationen er udgivet under <Link href="https://creativecommons.org/licenses/by-nc-nd/4.0/deed.da">CC BY-NC-ND 4.0</Link>. Grupperingen af typerne er guidens egen. Det samme er samlingen i listen af fortidsminder med samme navn, som ligger tæt på hinanden.
        </Typography>
        <Typography variant="h2">Artikler</Typography>
        <Typography>
          Mange fortidsminder har et link til en artikel i <Link href="https://trap.lex.dk/">Trap Danmark</Link> eller et andet værk på <Link href="https://lex.dk/">Lex, Danmarks Nationalleksikon</Link>. Guiden finder artiklerne ud fra navn, type og placering og viser kun dem, der passer tydeligt. De almindeligste typer har også et link til en artikel om typen. En del af koblingerne kommer fra <Link href="https://www.wikidata.org/">Wikidata</Link>.
        </Typography>
        <Typography variant="h2">Parkering, toiletter og kørestol</Typography>
        <Typography>
          Oplysningerne kommer fra <Link href="https://www.openstreetmap.org/copyright">OpenStreetMaps bidragydere</Link> (ODbL) og fra GeoFA, hvor kommuner og Naturstyrelsen registrerer friluftsfaciliteter. Data fra GeoFA: <Link href="https://www.geodanmark.dk/home/vejledninger/vilkaar-for-data-anvendelse/">@geodanmark</Link> (CC BY 4.0). Er kilderne uenige om et toilet, viser guiden den dårligste vurdering. Kørestolsadgang er kun vurderet for ganske få fortidsminder.
        </Typography>
        <Typography variant="h2">Byer, øer og kommuner</Typography>
        <Typography>
          Når du søger, foreslår guiden også byer, øer og kommuner. Listen kommer fra <Link href="https://www.openstreetmap.org/copyright">OpenStreetMaps bidragydere</Link> (ODbL) og ligger på guidens egen server, så dine søgninger ikke sendes videre til andre.
        </Typography>
        <Typography variant="h2">Kort og kildekode</Typography>
        <Typography>
          Kortet bygger på data fra <Link href="https://www.openstreetmap.org/copyright">OpenStreetMaps bidragydere</Link>. Terræn, luftfoto og målebordsblade er fra <Link href="https://datafordeler.dk/vejledning/brugervilkaar/dmikg-geografiske-data/">Danmarks Meteorologiske Institut, Kort og Grunddata</Link> (CC BY 4.0). De går gennem guidens egen server, så din adresse ikke sendes videre. Koden er åben og ligger på <Link href="https://github.com/vestigiadk/findfortiden">GitHub</Link>. Her er <Link href="/licenses.txt">licenserne</Link> for de biblioteker og skrifttyper, guiden bruger.
        </Typography>
      </Box>
    </Box>
  );
}
