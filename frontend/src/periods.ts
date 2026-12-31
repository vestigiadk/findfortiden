// Farverne er taget fra periodernes materialer: flint, irret bronze, myremalm,
// vajdblå, munkesten og græstørv. Alle har mindst 4,5:1 mod hvid tekst.
export type Period = { name: string; label: string; years: string; color: string };

export const historic: Period[] = [
  { name: "Nyere tid", label: "Nyere tid", years: "efter 1536", color: "#47653a" },
  { name: "Middelalder", label: "Middelalder", years: "1066–1536", color: "#a23e2a" },
];

export const prehistoric: Period[] = [
  { name: "Vikingetid", label: "Vikingetid", years: "750–1066", color: "#2c5c8a" },
  { name: "Jernalder", label: "Jernalder", years: "500 f.Kr.–750", color: "#9c5c0c" },
  { name: "Bronzealder", label: "Bronzealder", years: "1700–500 f.Kr.", color: "#1f766a" },
  { name: "Stenalder", label: "Stenalder", years: "før 1700 f.Kr.", color: "#454b54" },
];

export const historicOther: Period = {
  name: "Historisk tid, uspecificeret", label: "Historisk tid", years: "efter 1066, ikke nærmere dateret", color: "#7a6a58",
};
export const prehistoricOther: Period = {
  name: "Oldtid, uspecificeret", label: "Oldtid", years: "før 1066, ikke nærmere dateret", color: "#7c5288",
};

/** Oldtid og historisk tid omfatter både de enkelte perioder og det, der kun er bredt dateret. */
export type Group = { name: string; years: string; color: string; periods: Period[]; members: string[]; other: string };
const group = (other: Period, years: string, periods: Period[]): Group =>
  ({ name: other.label, years, color: other.color, periods, members: [...periods, other].map((p) => p.name), other: other.name });
export const groups = [group(historicOther, "efter 1066", historic), group(prehistoricOther, "før 1066", prehistoric)];

/** De perioder i data, som et valg omfatter. */
export const membersOf = (choice: string) => groups.find((g) => g.name === choice)?.members ?? [choice];

/** Teksten på et valg. Den bredt daterede del af en gruppe skal kunne kendes fra hele gruppen. */
export const labelOf = (choice: string) => groups.some((g) => g.other === choice) ? `${periodOf(choice).label}, bredt dateret` : periodOf(choice).label;

/** Det valg, der dækker en periode. Bredt daterede hører til hele oldtiden eller historisk tid. */
export const choiceOf = (period: string) => [historicOther, prehistoricOther].find((p) => p.name === period)?.label ?? period;

export const undated: Period = { name: "Udateret", label: "Udateret", years: "", color: "#666c71" };

const all = [...historic, ...prehistoric, historicOther, prehistoricOther, undated];
const byName = new Map(all.flatMap((p) => [[p.name, p], [p.label, p]]));

export const periodOf = (name: string): Period => byName.get(name) ?? { ...undated, name, label: name };

export const periodColors = all.flatMap((p) => [p.name, p.color]);

// De samme farver, bare lysere, så prikkerne også kan ses på det mørke kort.
const onDark: Record<string, string> = {
  "Nyere tid": "#8db57a", Middelalder: "#e27d66", Vikingetid: "#6fa9e0", Jernalder: "#dd9c43", Bronzealder: "#4fbcaa", Stenalder: "#a9b2be",
  [historicOther.name]: "#bda98f", [prehistoricOther.name]: "#c597d2", [undated.name]: "#8f979c",
};
export const colorOnDark = (name: string) => onDark[name] ?? onDark[undated.name]!;
export const periodColorsOnDark = all.flatMap((p) => [p.name, colorOnDark(p.name)]);
