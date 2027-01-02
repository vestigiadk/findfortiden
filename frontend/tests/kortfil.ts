import type { Route } from "@playwright/test";

const varint = (n: number): number[] => (n < 128 ? [n] : [(n % 128) + 128, ...varint(Math.floor(n / 128))]);

/** En lillebitte kortfil, hvor alle fliser fra zoom 0 til 15 er den samme: et tomt lag, der hedder »earth«. */
function mapFile() {
  const tile = Buffer.from([0x1a, 9, 0x0a, 5, ...Buffer.from("earth"), 0x78, 2]);
  const all = (4 ** 16 - 1) / 3;
  const directory = Buffer.from([1, 0, ...varint(all), ...varint(tile.length), 1]);
  const head = Buffer.alloc(127);
  head.write("PMTiles");
  head[7] = 3;
  const place = (at: number, offset: number, length: number) => { head.writeBigUInt64LE(BigInt(offset), at); head.writeBigUInt64LE(BigInt(length), at + 8); };
  const end = head.length + directory.length;
  place(8, head.length, directory.length);
  place(24, end, 0);
  place(40, end, 0);
  place(56, end, tile.length);
  head.set([1, 1, 1, 1, 0, 15], 96); // Samlet, ikke komprimeret, vektorfliser, zoom 0-15.
  return Buffer.concat([head, directory, tile]);
}
const file = mapFile();

/** Svarer som bucketen: kun den del af filen, der bliver bedt om. */
export function answerMap(route: Route, version = "20270201") {
  if (route.request().url().endsWith("/aktuel.json")) return route.fulfill({ json: { version }, headers: { "Access-Control-Allow-Origin": "*" } });
  const [, from, to] = /bytes=(\d+)-(\d+)/.exec(route.request().headers().range ?? "") ?? [];
  const body = file.subarray(Number(from ?? 0), Number(to ?? file.length) + 1);
  return route.fulfill({ status: 206, body, headers: { "Access-Control-Allow-Origin": "*", "Content-Length": `${body.length}` } });
}
