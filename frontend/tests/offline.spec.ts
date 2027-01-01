import { readFile } from "node:fs/promises";
import { createServer, type Server } from "node:http";
import type { AddressInfo } from "node:net";
import { extname, join } from "node:path";
import { expect, type Page, test as base } from "@playwright/test";
import { monuments } from "./api";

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
    await context.route("https://findfortiden-kort.s3.fr-par.scw.cloud/**", (r) => r.abort());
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
const nothing = { active: false, details: [], caches: 0 };

test("et gemt sted kan læses uden net, og resten forklares", async ({ page, context, site }) => {
  await page.goto(`${site.url}/fortidsminde/1`);
  await expect(page.getByRole("heading", { level: 1, name: "Store Jellingsten" })).toBeVisible();
  expect(await kept(page)).toEqual(nothing);
  await page.getByRole("button", { name: "Gem", exact: true }).click();
  await expect(page.getByText(/Husket i denne browser, også uden net/)).toBeVisible();
  await expect.poll(() => kept(page)).toEqual({ active: true, details: ["/api/v1/monuments/1"], caches: 3 });

  await site.stop();
  await context.setOffline(true);
  await page.reload();
  await expect(page.getByRole("heading", { level: 1, name: "Store Jellingsten" })).toBeVisible();
  await expect(page.getByText("Vejlemuseerne")).toBeAttached();
  await expect(page.locator("canvas.maplibregl-canvas")).toBeVisible();

  await page.goto(`${site.url}/fortidsminde/3`);
  await expect(page.getByText(/Du er uden net. Gemmer du et sted/)).toBeVisible({ timeout: 15_000 });

  await page.goto(site.url);
  await page.getByRole("button", { name: "Vis dine gemte steder" }).click({ timeout: 15_000 });
  await expect(page.getByRole("link", { name: /Store Jellingsten/ })).toBeAttached();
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
