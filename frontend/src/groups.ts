import type { Points } from "./api/client";
import type { Row, RowGroup } from "./components/ResultList";
import { at } from "./geo";

type Member = Row & { group: number };
type LocalGroup = RowGroup & { first: Member; rows: Member[] };

export const membersIn = (points: Points): Member[] =>
  points.features.map(({ properties: { group, ...m }, ...f }) => ({ ...m, ...at(f), group: group ?? m.id }));

/** Samler naboer med samme navn. Gruppen står, hvor dens første fortidsminde ville have stået. */
export function groupRows(sorted: Member[]): LocalGroup[] {
  const groups = new Map<number, Member[]>();
  for (const m of sorted) {
    const rows = groups.get(m.group);
    if (rows) rows.push(m); else groups.set(m.group, [m]);
  }
  return [...groups].map(([id, rows]) => ({
    id, count: rows.length, first: rows[0]!, rows, sign: rows.some((m) => m.sign),
    types: [...new Set(rows.map((m) => m.type))], periods: [...new Set(rows.map((m) => m.period))],
  }));
}

const danish = new Intl.Collator("da-DK");
const ranks = ["world", "national", "local"];
const plain = (text: string) => text.toLowerCase().replaceAll("å", "aa").replaceAll("-", "");

/**
 * Udsnittets fortidsminder i samme rækkefølge som Groups i internal/store/store.go. Bruges, når de
 * besøgte er skjult, for serveren skal ikke have at vide, hvor man har været.
 */
export function groupsInView(points: Points, bbox: string, q: string, worth: boolean) {
  const [w, s, e, n] = bbox.split(",").map(Number) as [number, number, number, number];
  const words = plain(q).split(/\s+/).filter(Boolean);
  const lacks = (m: Member) => (words.every((word) => plain(m.name).includes(word)) ? 0 : 1);
  const rank = (m: Member) => (m.attraction ? ranks.indexOf(m.attraction) : ranks.length);
  const inView = membersIn(points).filter((m) => m.lon >= w && m.lon <= e && m.lat >= s && m.lat <= n);
  const groups = groupRows(inView.sort((a, b) => rank(a) - rank(b) || a.id - b.id))
    .map((g) => ({ g, lacks: lacks(g.first), rank: rank(g.first) }))
    .sort((a, b) => (q || worth ? a.lacks - b.lacks || a.rank - b.rank : 0) || danish.compare(a.g.first.name, b.g.first.name) || a.g.id - b.g.id);
  return { total: inView.length, groups: groups.map(({ g }) => g) };
}
