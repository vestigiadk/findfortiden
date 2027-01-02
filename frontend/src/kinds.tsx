import {
  AnchorIcon, BankIcon, BridgeIcon, BuildingsIcon, CastleTurretIcon, ChurchIcon, CrossIcon, DropIcon, FlagIcon, FactoryIcon, FireTruckIcon, GraduationCapIcon, HammerIcon, HospitalIcon, HouseLineIcon, type Icon, LighthouseIcon,
  MapPinIcon, MaskHappyIcon, PaintBrushIcon, PathIcon, SignpostIcon, SwimmingPoolIcon, TrainIcon, TreeIcon, WarehouseIcon, WindmillIcon, BedIcon, EnvelopeSimpleIcon, BooksIcon, LightningIcon,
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

/** Typerne på fredede bygninger er guidens egne, se internal/building/approved.csv. */
const buildings: Record<string, Glyph> = {
  "Slot eller palæ": phosphor(CastleTurretIcon), "Herregård": phosphor(CastleTurretIcon), "Fæstning eller kaserne": phosphor(CastleTurretIcon),
  "Landsted": phosphor(HouseLineIcon), "Gård eller landhus": phosphor(HouseLineIcon), "Præstegård": phosphor(HouseLineIcon),
  "Kunstnerhus eller mindestue": phosphor(PaintBrushIcon), "Byhus eller anden bygning": phosphor(BuildingsIcon), "Kirke eller kloster": phosphor(ChurchIcon),
  "Rådhus eller tinghus": phosphor(BankIcon), "Handel og bank": phosphor(BankIcon), "Skole eller universitet": phosphor(GraduationCapIcon),
  "Hospital eller stiftelse": phosphor(HospitalIcon), "Museum eller bibliotek": phosphor(BooksIcon), "Teater eller forlystelse": phosphor(MaskHappyIcon),
  "Sport og fritid": phosphor(SwimmingPoolIcon), "Post- og telegrafbygning": phosphor(EnvelopeSimpleIcon), "Brandstation eller sprøjtehus": phosphor(FireTruckIcon),
  "Jernbane eller lufthavn": phosphor(TrainIcon), "Havn og søfart": phosphor(AnchorIcon), "Fyr": phosphor(LighthouseIcon), "Bro eller viadukt": phosphor(BridgeIcon),
  "Mølle": phosphor(WindmillIcon), "Vand- eller elværk": phosphor(LightningIcon), "Fabrik eller værksted": phosphor(FactoryIcon),
  "Købmandsgård eller pakhus": phosphor(WarehouseIcon), "Kro eller hotel": phosphor(BedIcon), "Have eller plads": phosphor(TreeIcon), "Monument": phosphor(FlagIcon),
};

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
  const I = buildings[type] ?? rules.find(([re]) => re.test(type))?.[1] ?? phosphor(MapPinIcon);
  return <>{I({ size })}</>;
}

/**
 * Artikler på Lex om de typer, der har en. Kun artikler, der handler om selve typen,
 * er med. Listen vedligeholdes i hånden.
 */
const articles: Record<string, { about: string; url: string }> = {
  "Rundhøj": { about: "gravhøje", url: "https://trap.lex.dk/gravhøj" },
  "Langhøj": { about: "de første langhøje", url: "https://danmarksoldtid.lex.dk/De_første_langhøje" },
  "Gravrøse": { about: "røser", url: "https://lex.dk/røse" },
  "Tuegrav": { about: "tuegrave", url: "https://lex.dk/tuegrav" },
  "Megalitgrav (uspecificeret type)": { about: "megalitgrave", url: "https://lex.dk/megalitgrav" },
  "Dysse": { about: "dysser og jættestuer", url: "https://trap.lex.dk/dysse_eller_jættestue" },
  "Jættestue": { about: "jættestuer", url: "https://lex.dk/jættestue" },
  "Stenkiste": { about: "stenkister", url: "https://trap.lex.dk/stenkiste" },
  "Skibssætning": { about: "skibssætninger", url: "https://lex.dk/skibssætning" },
  "Bautasten": { about: "bautasten", url: "https://trap.lex.dk/bautasten" },
  "Runesten": { about: "runesten", url: "https://lex.dk/runesten" },
  "Skåltegn": { about: "skåltegn", url: "https://lex.dk/skåltegn" },
  "Helleristning/billedsten": { about: "helleristninger", url: "https://lex.dk/helleristninger" },
  "Borg/Voldsted": { about: "voldsteder", url: "https://lex.dk/voldsted" },
  "Skanse": { about: "skanser", url: "https://lex.dk/skanse_-_befæstningsanlæg" },
  "Klosteranlæg": { about: "klostre", url: "https://lex.dk/kloster" },
  "Helligkilde": { about: "helligkilder", url: "https://lex.dk/helligkilde" },
  "Hulvej": { about: "hulveje", url: "https://trap.lex.dk/hulvej" },
  "Milepæl/-sten": { about: "milesten", url: "https://trap.lex.dk/milesten" },
  "Genforeningssten": { about: "genforeningssten", url: "https://lex.dk/genforeningssten" },
  "Skaldynge": { about: "køkkenmøddinger", url: "https://lex.dk/køkkenmødding" },
};
export const articleAbout = (type: string) => articles[type];
