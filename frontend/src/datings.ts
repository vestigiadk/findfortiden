import { periodOf } from "./periods";

/**
 * Registerets dateringer på almindeligt dansk. Årstal og folkelige navne følger
 * styrelsens egen liste, https://kulturarv.slks.dk/api/ff/dateringTyper. De brede
 * dateringer, for eksempel »Oldtid«, mangler med vilje og vises som guidens perioder.
 */
const datings: Record<string, string> = {
  "Mesolitikum": "Jægerstenalder, 9000–3950 f.Kr.",
  "Ældre Maglemosekultur": "Jægerstenalder, 9000–7800 f.Kr.",
  "Maglemosekultur": "Jægerstenalder, 9000–6400 f.Kr.",
  "Ertebøllekultur": "Jægerstenalder, 5400–3950 f.Kr.",
  "Neolitikum": "Bondestenalder, 3950–1700 f.Kr.",
  "Tragtbægerkultur": "Bondestenalder, 3950–2800 f.Kr.",
  "Ældre Tragtbægerkultur": "Bondestenalder, 3950–3300 f.Kr.",
  "Mellemneolitisk Tragtbægerkultur": "Bondestenalder, 3300–2800 f.Kr.",
  "Enkeltgravskultur": "Bondestenalder, 2800–2350 f.Kr.",
  "Ældre Enkeltgravskultur": "Bondestenalder, 2800–2600 f.Kr.",
  "Mell. Enkeltgravskultur": "Bondestenalder, 2600–2450 f.Kr.",
  "Yngre Enkeltgravskultur": "Bondestenalder, 2450–2350 f.Kr.",
  "Senneolitikum": "Bondestenalder, 2350–1700 f.Kr.",
  "Ældre Bronzealder": "Ældre bronzealder, 1700–1100 f.Kr.",
  "Ældre Bronzealder per.2": "Ældre bronzealder, 1500–1300 f.Kr.",
  "Ældre Bronzealder per.3": "Ældre bronzealder, 1300–1100 f.Kr.",
  "Yngre Bronzealder": "Yngre bronzealder, 1100–500 f.Kr.",
  "Yngre Bronzealder per.4": "Yngre bronzealder, 1100–900 f.Kr.",
  "Yngre Bronzealder per.6": "Yngre bronzealder, 700–500 f.Kr.",
  "Ældre Jernalder": "Ældre jernalder, 500 f.Kr.–375 e.Kr.",
  "Førromersk Jernalder": "Ældre jernalder, de sidste 500 år f.Kr.",
  "Romersk Jernalder": "Ældre jernalder, 1–375 e.Kr.",
  "Ældre Romersk Jernalder": "Ældre jernalder, 1–175 e.Kr.",
  "Yngre Romersk Jernalder": "Ældre jernalder, 175–375 e.Kr.",
  "Yngre Romersk Jernalder, C3": "Ældre jernalder, 310–375 e.Kr.",
  "Yngre Jernalder (Germansk jernalder og Vikingetid)": "Yngre jernalder eller vikingetid, 375–1066",
  "Germansk Jernalder": "Yngre jernalder, 375–750",
  "Yngre Germansk Jernalder": "Yngre jernalder, 550–750",
  "Ældre Vikingetid": "Ældre vikingetid, 750–900",
  "Yngre Vikingetid": "Yngre vikingetid, 900–1066",
  "Ældre Middelalder (1066 - 1300)": "Ældre middelalder, 1067–1300",
  "Ældre middelalder (1067 - 1100-tal)": "Ældre middelalder, 1067–1200",
  "Ældre middelalder (1200-tal)": "Ældre middelalder, 1200-tallet",
  "Yngre Middelalder (1300 - 1535)": "Yngre middelalder, 1300–1535",
  "Yngre middelalder (1300-tal)": "Yngre middelalder, 1300-tallet",
  "Yngre middelalder (1400-tal)": "Yngre middelalder, 1400-tallet",
  "Yngre middelalder (1500-tal)": "Yngre middelalder, 1500–1535",
  "Efterreformatorisk tid (1536-1660)": "Tiden efter Reformationen, 1536–1660",
  "Enevælde": "Enevælden, 1661–1848",
  "Nyere tid (1661 - )": "Nyere tid, efter 1661",
  "Nyere tid, 1600 tallet": "Nyere tid, slutningen af 1600-tallet",
  "Nyere tid, 1700 tallet": "Nyere tid, 1700-tallet",
  "Nyere tid, 1800 tallet": "Nyere tid, 1800-tallet",
  "Nyere tid, 1900 tallet": "Nyere tid, 1900-tallet",
  "Tidligt demokrati og industrialisering": "Nyere tid, 1849–1913",
  "1914-18, 1. Verdenskrig": "1. verdenskrig, 1914–1918",
  "1919-39, Mellemskrigstiden": "Mellemkrigstiden, 1919–1939",
  "1940-45, 2. Verdenskrig": "2. verdenskrig, 1940–1945",
  "Velfærdsstaten (1946 -)": "Nyere tid, efter 1946",
};

/** Den mest præcise datering, vi kender. Nye dateringer i registeret falder tilbage på perioden. */
export function describeDating(dating: string, period: string) {
  const known = datings[dating.replace(/\s+/g, " ")];
  if (known) return known;
  const { label, years } = periodOf(period);
  return years ? `${label}, ${years}` : label;
}
