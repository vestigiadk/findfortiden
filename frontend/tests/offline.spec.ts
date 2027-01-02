import { readFile } from "node:fs/promises";
import { createServer, type Server } from "node:http";
import type { AddressInfo } from "node:net";
import { extname, join } from "node:path";
import { expect, type Page, test as base } from "@playwright/test";
import { monuments } from "./api";
import { answerMap } from "./kortfil";

const bucket = "https://findfortiden-kort.s3.fr-par.scw.cloud/**";
const dist = join(import.meta.dirname, "../../internal/web/dist");
const types: Record<string, string> = { ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".html": "text/html" };

const features = monuments.map(({ id, name, type, period, lon, lat }) => ({ type: "Feature", id, properties: { id, name, type, period }, geometry: { type: "Point", coordinates: [lon, lat] } }));
function answer(path: string): unknown {
  if (path === "/api/v1/meta") return { total: monuments.length, updatedAt: null, types: [], periods: [], worthVisiting: 0, mapLayers: false, accounts: false };
  if (path === "/api/v1/monuments.geojson") return { type: "FeatureCollection", features };
  if (path === "/api/v1/groups") return { total: 0, groups: 0, page: 1, pageSize: 50, items: [] };
  const m = monuments.find((x) => path === `/api/v1/monuments/${x.id}`);
  return m && { ...m, museum: "Vejlemuseerne", sourceUrl: "https://example.com/", articles: [] };
}

/** En rigtig server, så den kan slukkes. Faste svar i browseren når ikke forbi en service worker. */
const test = base.extend<{ site: { url: string; stop: () => Promise<void> } }>({
  site: async ({ context }, use) => {
    await context.route(bucket, (r) => answerMap(r));
    const server: Server = createServer(async (req, res) => {
      const path = new URL(req.url!, "http://x").pathname;
      if (path.startsWith("/api/")) {
        const body = answer(path);
        res.writeHead(body ? 200 : 404, { "Content-Type": "application/json" }).end(JSON.stringify(body ?? { detail: "Findes ikke." }));
        return;
      }
      const name = extname(path) ? path : "/index.html";
      await readFile(join(dist, name)).then(
        (body) => res.writeHead(200, { "Content-Type": types[extname(name)] ?? "application/octet-stream" }).end(body),
        () => res.writeHead(404).end());
    });
    await new Promise<void>((done) => server.listen(0, "127.0.0.1", done));
    const stop = async () => { server.closeAllConnections(); await new Promise((done) => server.close(done)); };
    await use({ url: `http://127.0.0.1:${(server.address() as AddressInfo).port}`, stop });
    await stop();
  },
});
test.use({ serviceWorkers: "allow" });

const kept = (page: Page) => page.evaluate(async () => {
  const active = !!(await navigator.serviceWorker.getRegistration())?.active;
  const names = await caches.keys();
  return { active, details: names.includes("gemte-1") ? (await (await caches.open("gemte-1")).keys()).map((r) => new URL(r.url).pathname) : [], caches: names.length };
});
/** Fliserne i lageret, f.eks. »danmark/15/17240/10215«. */
const keptTiles = (page: Page) => page.evaluate(async () => {
  const name = (await caches.keys()).find((n) => n.startsWith("kort-"));
  return name ? (await (await caches.open(name)).keys()).map((r) => new URL(r.url).pathname.replace("/kort/", "")) : [];
});
const nothing = { active: false, details: [], caches: 0 };

test("et gemt sted kan læses uden net, og resten forklares", async ({ page, context, site }) => {
  await page.goto(`${site.url}/fortidsminde/1`);
  await expect(page.getByRole("heading", { level: 1, name: "Store Jellingsten" })).toBeVisible();
  expect(await kept(page)).toEqual(nothing);
  await page.getByRole("button", { name: "Gem", exact: true }).click();
  await expect(page.getByText(/Husket i denne browser, også uden net/)).toBeVisible();
  await expect.poll(() => kept(page)).toEqual({ active: true, details: ["/api/v1/monuments/1"], caches: 4 });

  await site.stop();
  await context.setOffline(true);
  await page.reload();
  await expect(page.getByRole("heading", { level: 1, name: "Store Jellingsten" })).toBeVisible();
  await expect(page.getByText("Vejlemuseerne")).toBeAttached();
  await expect(page.locator("canvas.maplibregl-canvas")).toBeVisible();

  await page.goto(`${site.url}/fortidsminde/3`);
  await expect(page.getByText(/Du er uden net. Gemmer du et sted/)).toBeVisible({ timeout: 15_000 });

  await page.goto(site.url);
  if (test.info().project.name === "mobil") {
    await expect(page.getByText("Du er uden net", { exact: true })).toBeVisible({ timeout: 15_000 });
    await page.getByRole("button", { name: "Gør listen større" }).click();
  }
  await page.getByRole("button", { name: "Vis dine gemte steder" }).click({ timeout: 15_000 });
  await expect(page.getByRole("link", { name: /Store Jellingsten/ })).toBeAttached();
});

test("kortet omkring et gemt sted virker uden net", async ({ page, context, site }) => {
  await page.goto(`${site.url}/fortidsminde/1`);
  await page.getByRole("button", { name: "Gem", exact: true }).click();
  // 25 fliser helt tæt på er de sidste, der hentes.
  await expect.poll(async () => (await keptTiles(page)).filter((t) => t.startsWith("danmark/15/")).length).toBe(25);
  const first = await keptTiles(page);
  expect(first).toContain("omkring/0/0/0");

  await site.stop();
  const asked: string[] = [];
  await context.unroute(bucket);
  await context.route(bucket, (r) => { asked.push(r.request().url()); return r.abort(); });
  await page.setViewportSize({ width: 390, height: 760 });
  // Med stedet i adressen flyver kortet ikke hen over resten af landet først.
  await page.goto("about:blank");
  await page.goto(`${site.url}/fortidsminde/1#15/55.756/9.42`);
  await expect(page.getByRole("heading", { level: 1, name: "Store Jellingsten" })).toBeVisible();
  await expect(page.locator("canvas.maplibregl-canvas")).toBeVisible();
  await page.waitForTimeout(3000); // Alle fliser skal nå at blive spurgt efter.
  expect(asked.filter((url) => !url.endsWith("/aktuel.json"))).toEqual([]);
});

const mapNames = (page: Page) => page.evaluate(async () => (await caches.keys()).filter((n) => n.startsWith("kort-")));
const near = async (page: Page) => (await keptTiles(page)).filter((t) => t.startsWith("danmark/15/")).length;

test("et nyt kort afløser det gemte, når det er hentet", async ({ page, context, site }) => {
  await page.goto(`${site.url}/fortidsminde/1`);
  await page.getByRole("button", { name: "Gem", exact: true }).click();
  await expect.poll(() => near(page)).toBe(25);
  expect(await mapNames(page)).toEqual(["kort-20270201"]);

  const asked: string[] = [];
  await context.unroute(bucket);
  await context.route(bucket, (r) => { asked.push(r.request().url()); return answerMap(r, "20270301"); });
  await page.reload();
  await expect.poll(() => mapNames(page)).toEqual(["kort-20270301"]);
  await expect.poll(() => near(page)).toBe(25);
  expect(asked.filter((url) => url.includes("20270201"))).toEqual([]);
});

test("det gemte kort bliver, når datoen på det nyeste ikke kan hentes", async ({ page, context, site }) => {
  await page.goto(`${site.url}/fortidsminde/1`);
  await page.getByRole("button", { name: "Gem", exact: true }).click();
  await expect.poll(() => near(page)).toBe(25);

  const asked: string[] = [];
  await context.unroute(bucket);
  await context.route(bucket, (r) => {
    const url = r.request().url();
    if (url.endsWith("/aktuel.json")) return r.fulfill({ status: 403, body: "<Error/>", headers: { "Access-Control-Allow-Origin": "*" } });
    asked.push(url);
    return answerMap(r);
  });
  await page.reload();
  await page.goto(`${site.url}/fortidsminde/3`);
  await page.getByRole("button", { name: "Gem", exact: true }).click();
  await expect.poll(() => near(page)).toBeGreaterThan(25);
  expect(await mapNames(page)).toEqual(["kort-20270201"]);
  expect(asked.filter((url) => !url.includes("20270201"))).toEqual([]);
});

test("et besøgt sted kan også læses uden net, og det bliver liggende, når man besøger et gemt", async ({ page, context, site }) => {
  await page.goto(`${site.url}/fortidsminde/1`);
  await page.getByRole("button", { name: "Gem", exact: true }).click();
  await expect.poll(async () => (await keptTiles(page)).filter((t) => t.startsWith("danmark/15/")).length).toBe(25);
  await page.getByRole("button", { name: "Besøgt", exact: true }).click();
  await expect(page.getByRole("button", { name: "Gem", exact: true })).toBeVisible();
  await page.goto(`${site.url}/fortidsminde/3`);
  await page.getByRole("button", { name: "Besøgt", exact: true }).click();
  await expect.poll(async () => (await kept(page)).details.sort()).toEqual(["/api/v1/monuments/1", "/api/v1/monuments/3"]);
  await expect.poll(async () => (await keptTiles(page)).filter((t) => t.startsWith("danmark/15/")).length).toBeGreaterThan(25);

  await site.stop();
  await context.setOffline(true);
  await page.goto(site.url);
  if (test.info().project.name === "mobil") {
    await expect(page.getByText("Du er uden net", { exact: true })).toBeVisible({ timeout: 15_000 });
    await page.getByRole("button", { name: "Gør listen større" }).click();
  }
  await page.getByRole("button", { name: "Vis dine besøgte steder" }).click({ timeout: 15_000 });
  await page.getByRole("link", { name: /Poskær Stenhus/ }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Poskær Stenhus" })).toBeVisible();
  await expect(page.getByText("Vejlemuseerne")).toBeAttached();
});

test("gemte steder hentes før besøgte", async ({ page, site }) => {
  await page.addInitScript(() => localStorage.setItem("mine-fortidsminder", JSON.stringify({
    gemt: { 5: "2026-12-01T10:00:00Z" }, besoegt: Object.fromEntries([1, 2, 3, 4, 6].map((id) => [id, "2026-12-30T10:00:00Z"])),
  })));
  const asked: string[] = [];
  page.on("request", (r) => { const { pathname } = new URL(r.url()); if (/monuments\/\d+$/.test(pathname)) asked.push(pathname); });
  await page.goto(site.url);
  await expect.poll(async () => (await kept(page)).details.length).toBe(6);
  expect(asked[0]).toBe("/api/v1/monuments/5");
});

test("et besøgt sted fjernes fra browseren, når mærket fjernes", async ({ page, site }) => {
  await page.goto(`${site.url}/fortidsminde/1`);
  await page.getByRole("button", { name: "Besøgt", exact: true }).click();
  await expect.poll(async () => (await kept(page)).active).toBe(true);
  await page.getByRole("button", { name: "Besøgt", exact: true }).click();
  await expect.poll(() => kept(page)).toEqual(nothing);
});

test("kortet følger med de gemte steder", async ({ page, site }) => {
  const near = async () => (await keptTiles(page)).filter((t) => t.startsWith("danmark/15/")).sort();
  const save = async (id: number, from: string) => { await page.goto(`${site.url}/fortidsminde/${id}`); await page.getByRole("button", { name: from, exact: true }).click(); };
  await save(1, "Gem");
  await expect.poll(async () => (await near()).length).toBe(25);
  const first = await near();
  await save(3, "Gem");
  await expect.poll(async () => (await near()).length).toBeGreaterThan(25);
  await save(3, "Gemt");
  await expect.poll(near).toEqual(first);
});

test("alt fjernes fra browseren, når det sidste sted ikke er gemt længere", async ({ page, site }) => {
  await page.goto(`${site.url}/fortidsminde/1`);
  await page.getByRole("button", { name: "Gem", exact: true }).click();
  await expect.poll(async () => (await kept(page)).active).toBe(true);
  await page.getByRole("button", { name: "Gemt", exact: true }).click();
  await expect.poll(() => kept(page)).toEqual(nothing);
});

test("et sted kan gemmes igen, efter alt er fjernet", async ({ page, site }) => {
  await page.goto(`${site.url}/fortidsminde/1`);
  await page.getByRole("button", { name: "Gem", exact: true }).click();
  await expect.poll(async () => (await kept(page)).active).toBe(true);
  await page.reload();
  await page.getByRole("button", { name: "Gemt", exact: true }).click();
  await expect.poll(() => kept(page)).toEqual(nothing);
  await page.getByRole("button", { name: "Gem", exact: true }).click();
  await expect.poll(async () => (await kept(page)).details).toEqual(["/api/v1/monuments/1"]);
  await expect.poll(async () => (await kept(page)).active).toBe(true);
  await expect.poll(() => page.evaluate(async () => !!(await caches.match("/")) && !!(await caches.match("/api/v1/monuments.geojson")))).toBe(true);
  await site.stop();
  await page.reload();
  await expect(page.getByRole("heading", { level: 1, name: "Store Jellingsten" })).toBeVisible();
});
