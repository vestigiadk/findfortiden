import {
  AnchorIcon, BridgeIcon, CastleTurretIcon, ChurchIcon, CrossIcon, DropIcon, FlagIcon, HammerIcon, type Icon,
  MapPinIcon, PathIcon, SignpostIcon,
} from "@phosphor-icons/react";
import type { SVGProps } from "react";

// Phosphor har ingen ikoner for høje og sten. De er tegnet i samme streg.
type Glyph = (props: { size?: number }) => React.ReactNode;
const glyph = (paths: React.ReactNode, props?: SVGProps<SVGSVGElement>): Glyph =>
  function KindGlyph({ size = 20 }) {
    return (
      <svg width={size} height={size} viewBox="0 0 256 256" fill="none" stroke="currentColor" strokeWidth={16}
        strokeLinecap="round" strokeLinejoin="round" aria-hidden {...props}>{paths}</svg>
    );
  };
const phosphor = (I: Icon): Glyph => ({ size = 20 }) => <I size={size} aria-hidden />;

const mound = glyph(<><path d="M20 192h216" /><path d="M36 192c44 0 44-112 92-112s48 112 92 112" /></>);
const longMound = glyph(<><path d="M12 184h232" /><path d="M24 184c16 0 16-64 44-64h120c28 0 28 64 44 64" /></>);
const chamber = glyph(<><path d="M64 200v-72M192 200v-72M128 200v-56" /><path d="M36 124c20-44 150-68 184-4-60 14-130 14-184 4Z" /></>);
const stone = glyph(<><path d="M28 212h200" /><path d="M80 212 92 84c4-44 60-60 76-12l12 140" /></>);
const rune = glyph(<><path d="M28 220h200" /><path d="M72 220 80 80c4-52 84-64 96-8l8 148" /><path d="M128 92v88M128 100l28 24M128 132l28 24" /></>);
const ship = glyph(<path d="M24 128c52-72 156-72 208 0-52 72-156 72-208 0Z" strokeDasharray="4 34" strokeWidth={26} />);
const cup = glyph(<><path d="M40 176c0-72 32-116 88-116s88 44 88 116-176 60-176 0Z" /><path d="M100 124h.1M152 116h.1M128 164h.1" strokeWidth={26} /></>);

const rules: [RegExp, Glyph][] = [
  [/langhøj/i, longMound],
  [/dysse|jættestue|megalit|stenkiste|stenbygget grav/i, chamber],
  [/runesten/i, rune],
  [/skibssætning|stensætning|stenrække/i, ship],
  [/skåltegn|helleristning/i, cup],
  [/høj|gravrøse|^røse|markrøse|tuegrav|brandgrav/i, mound],
  [/krigergrav|gravsten|mindesmærke|kirkegård|^kors/i, phosphor(CrossIcon)],
  [/genforeningssten/i, phosphor(FlagIcon)],
  [/kirke|kloster|kapel/i, phosphor(ChurchIcon)],
  [/voldsted|befæstning|skanse|fæstning|forsvars|batteri|slot|militær|søfort|skyttegrav|vandfyldt grav|voldgrav/i, phosphor(CastleTurretIcon)],
  [/milepæl|kilometer|skelsten|vejmærke|vildtbane|stademærke/i, phosphor(SignpostIcon)],
  [/bro$|^bro|vejkiste/i, phosphor(BridgeIcon)],
  [/vej|hjulspor|vadested|jernbane/i, phosphor(PathIcon)],
  [/kilde|brønd|dæmning|kanal|mølle|vand|^dige|grøft/i, phosphor(DropIcon)],
  [/skib|båd|fisk|havn|sejl|sømærke/i, phosphor(AnchorIcon)],
  [/udvinding|fremstilling|forarbejdning|produktion|skovbrug|stenbrud|kultanlæg/i, phosphor(HammerIcon)],
  [/sten|blok|helle/i, stone],
];

export function KindIcon({ type, size }: { type: string; size?: number }) {
  const I = rules.find(([re]) => re.test(type))?.[1] ?? phosphor(MapPinIcon);
  return <>{I({ size })}</>;
}

// Korte forklaringer af de typer, man oftest møder. Teksterne er guidens egne.
const explanations: Record<string, string> = {
  "Rundhøj": "En rund gravhøj, bygget af jord eller græstørv over én eller flere grave. De fleste er fra bondestenalderen og bronzealderen, og mange er brugt til nye begravelser gennem århundreder.",
  "Langhøj": "En aflang gravhøj, ofte med randsten langs siderne. Mange er fra bondestenalderen og kan rumme et eller flere gravkamre af store sten.",
  "Gravrøse": "En gravhøj bygget af sten i stedet for jord. Røser findes især, hvor der er mange sten i landskabet, for eksempel på Bornholm.",
  "Dysse": "Et gravkammer fra bondestenalderen, bygget af store sten med en eller flere dæksten. Oprindeligt var det helt eller delvist omgivet af en høj.",
  "Jættestue": "Et stort stenkammer fra bondestenalderen med en lang, smal indgang. Kammeret blev brugt til mange begravelser gennem lang tid.",
  "Runesten": "En sten med indskrift i runer. De fleste danske runesten er rejst i vikingetiden, ofte til minde om en slægtning.",
  "Bautasten": "En rejst sten uden indskrift. Den kan markere en grav eller et mindested og står ofte alene i landskabet.",
  "Skibssætning": "Sten sat i form som et skib, ofte omkring en grav. De kendes især fra bronzealderen og vikingetiden.",
  "Skåltegn": "Små, runde fordybninger hugget eller slebet ind i en sten. De er det mest almindelige billedtegn fra bronzealderen, og betydningen er ukendt.",
  "Stenkiste": "En grav bygget af flade sten sat på højkant, med plads til én eller flere døde.",
  "Borg/Voldsted": "Resterne af en befæstet gård eller borg. I dag ses ofte kun banken, volden og gravene, hvor bygningerne engang stod.",
  "Tuegrav": "En lille, lav gravhøj, typisk fra jernalderen. Tuegrave ligger som regel mange sammen.",
  "Hulvej": "En vej, der er slidt ned i terrænet af hjul, hove og regnvand gennem lang tids brug.",
  "Milepæl/-sten": "En sten, der viste afstanden langs hovedvejene. De ældste danske er fra slutningen af 1600-tallet.",
  "Genforeningssten": "En mindesten for Genforeningen i 1920, da Sønderjylland blev dansk igen.",
  "Vildtbaneafmærkning": "En sten, der markerede grænsen for et område, hvor kongen havde jagtretten.",
};
export const explain = (type: string) => explanations[type];
