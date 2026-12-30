import { Link, Typography } from "@mui/material";
import { Page, Section } from "./Page";

/** De samme oplysninger står i brugerens egne data, internal/web/accountdata.go. */
export function Privacy({ onBack }: { onBack: () => void }) {
  return (
    <Page title="Privatliv" onBack={onBack}>
      <Section>
        <Typography>Du kan bruge hele guiden uden konto. Her står, hvad vi gemmer, hvis du opretter en.</Typography>
      </Section>
      <Section title="Hvad vi gemmer">
        <Typography>Din mailadresse, de fortidsminder, du har gemt eller mærket som besøgt, og hvornår du gjorde det. Listen er kun synlig for dig, når du er logget ind. Vi bruger den ikke til andet end at vise dig den, og vi giver den ikke videre til andre formål.</Typography>
      </Section>
      <Section title="Hvorfor vi må">
        <Typography>Vi behandler oplysningerne for at levere den konto, du selv har bedt om. Det er databeskyttelsesforordningens artikel 6, stk. 1, litra b.</Typography>
      </Section>
      <Section title="Hvor længe">
        <Typography>Oplysningerne bliver liggende, til du fjerner dem eller sletter kontoen. Sletningen sker med det samme. Vores sikkerhedskopier overskrives efter syv dage. Mailadresser, der har fået tilsendt en kode, gemmes i omkring et døgn for at begrænse misbrug, også hvis der ikke bliver oprettet en konto.</Typography>
        <Typography>Lettermint sletter mailen og din adresse efter 28 dage, også selv om du sletter kontoen før. Deres sikkerhedskopier forsvinder op til 14 dage senere, og statistik over mails, hvor adressen er erstattet af en kode, efter 90 dage. Kan en mail ikke leveres, eller melder du den som spam, står adressen på Lettermints spærreliste, indtil vi fjerner den. Skriv til os, hvis du vil have den fjernet.</Typography>
      </Section>
      <Section title="Hvem der hjælper os">
        <Typography>Guiden og databasen ligger hos Scaleway i Frankrig. Mailen med koden bliver sendt af Lettermint i Holland. De handler på vores vegne som databehandlere, og oplysningerne bliver i EU.</Typography>
        <Typography>Når du beder om en kode, husker serveren din IP-adresse i op til en time for at begrænse misbrug. Den bliver ikke skrevet i databasen. Når nogen besøger guiden, også uden konto, gemmer Scaleway desuden IP-adresse, tidspunkt og browsertype i 70 dage af hensyn til drift og sikkerhed. Hvilke sider det gælder, gemmes ikke.</Typography>
      </Section>
      <Section title="Cookies">
        <Typography>Når du logger ind, sætter vi en cookie, som husker dig i op til et halvt år, efter du sidst har brugt guiden. En anden bruges i ti minutter, mens du skriver koden. De er nødvendige for at logge ind og bruges ikke til at følge dig.</Typography>
      </Section>
      <Section title="Dine rettigheder">
        <Typography>Når du er logget ind, kan du under »Din konto« se alt, vi har gemt om dig, hente det som PDF eller JSON og bede os glemme dig. Du har også ret til at få forkerte oplysninger rettet, til at gøre indsigelse og til at bede om, at brugen begrænses. Er du utilfreds, kan du klage til <Link href="https://www.datatilsynet.dk/">Datatilsynet</Link>.</Typography>
      </Section>
      <Section title="Dataansvarlig">
        <Typography>Vestigia<br />Kratvej 43<br />2760 Måløv<br />CVR-nr.: 46487982</Typography>
      </Section>
    </Page>
  );
}
