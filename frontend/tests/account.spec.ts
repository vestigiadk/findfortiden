import AxeBuilder from "@axe-core/playwright";
import { expect, type Page } from "@playwright/test";
import { mockAccounts, mockApi, test } from "./api";

const time = "2026-12-01T10:00:00Z";
const button = (page: Page, name: string) => page.getByRole("article").getByRole("button", { name, exact: true });

async function start(page: Page, path: string, ...account: Parameters<typeof mockAccounts> extends [Page, ...infer R] ? R : never) {
  await mockApi(page);
  const server = await mockAccounts(page, ...account);
  await page.goto(path);
  return server;
}

async function accessible(page: Page) {
  await page.waitForFunction(() => document.getAnimations().every((a) => !(a instanceof CSSTransition) || a.playState !== "running"));
  const { violations } = await new AxeBuilder({ page }).analyze();
  expect(violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.target).join(", ")}`)).toEqual([]);
}

async function signIn(page: Page) {
  await page.getByRole("textbox", { name: "Mailadresse" }).fill("gorm@example.com");
  await page.getByRole("button", { name: "Send kode" }).click();
  await page.getByRole("textbox", { name: "Kode" }).fill("123 456");
  await page.getByRole("button", { name: "Log ind", exact: true }).click();
  await expect(page.getByText("Du er logget ind som gorm@example.com")).toBeVisible();
}

test("steder fra browseren og kontoen bliver til én liste ved første login", async ({ page }) => {
  const server = await start(page, "/fortidsminde/3", { saved: { 1: time }, visited: {} });
  await button(page, "Gem").click();
  await expect(page.getByText("Log ind for at få listen med")).toBeVisible();
  await page.goto("/konto");
  await accessible(page);
  await signIn(page);
  await expect(page.getByText("Du har gemt 2 og besøgt 0")).toBeVisible();
  expect(Object.keys(server.marks.saved)).toEqual(["1", "3"]);
  await accessible(page);
});

test("man bliver kun husket, hvis man selv sætter fluebenet", async ({ page }) => {
  const server = await start(page, "/konto");
  await signIn(page);
  expect(server.remember).toBe(false);
  await page.getByRole("button", { name: "Log ud" }).click();
  await page.getByRole("textbox", { name: "Mailadresse" }).fill("gorm@example.com");
  await page.getByRole("button", { name: "Send kode" }).click();
  const stay = page.getByRole("checkbox", { name: /^Husk mig på denne enhed/ });
  await expect(stay).not.toBeChecked();
  await stay.check();
  await accessible(page);
  await page.getByRole("textbox", { name: "Kode" }).fill("123456");
  await page.getByRole("button", { name: "Log ind", exact: true }).click();
  await expect(page.getByText("Du er logget ind som")).toBeVisible();
  expect(server.remember).toBe(true);
});

test("en forkert kode og en forkert adresse forklares", async ({ page }) => {
  await start(page, "/konto");
  await page.getByRole("textbox", { name: "Mailadresse" }).fill("gorm");
  await page.getByRole("button", { name: "Send kode" }).click();
  await expect(page.getByRole("alert")).toContainText("hel mailadresse");
  await page.getByRole("textbox", { name: "Mailadresse" }).fill("gorm@example.com");
  await page.getByRole("button", { name: "Send kode" }).click();
  await expect(page.getByRole("textbox", { name: "Kode" })).toBeFocused();
  await page.getByRole("textbox", { name: "Kode" }).fill("000000");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("alert")).toContainText("forkert eller udløbet");
  await accessible(page);
  // På en telefon kan siden blive hentet igen, mens man læser sin mail.
  await page.reload();
  await expect(page.getByText("sendt en kode på seks cifre til gorm@example.com")).toBeVisible();
  await page.getByRole("button", { name: "Få en ny kode" }).click();
  await expect(page.getByRole("textbox", { name: "Mailadresse" })).toBeVisible();
});

test("ændringer uden net sendes, når der er forbindelse igen", async ({ page, context }) => {
  const server = await start(page, "/fortidsminde/3", { saved: { 3: time, 5: time }, visited: {} }, true);
  await expect(button(page, "Gemt")).toBeVisible();
  server.offline = true;
  await button(page, "Gemt").click();
  await button(page, "Besøgt").click();
  await expect(button(page, "Gem")).toBeVisible();
  expect(server.marks).toEqual({ saved: { 3: time, 5: time }, visited: {} });
  server.offline = false;
  await context.setOffline(true);
  await context.setOffline(false);
  await expect.poll(() => [Object.keys(server.marks.saved), Object.keys(server.marks.visited)]).toEqual([["5"], ["3"]]);
  await page.reload();
  await expect(button(page, "Besøgt")).toHaveAttribute("aria-pressed", "true");
  await expect(button(page, "Gem")).toBeVisible();
});

test("et gemt sted, man har besøgt, flyttes også på kontoen, og det kan fortrydes", async ({ page }) => {
  const server = await start(page, "/fortidsminde/3", { saved: { 3: time }, visited: {} }, true);
  await expect(button(page, "Gemt")).toBeVisible();
  await button(page, "Besøgt").click();
  await expect.poll(() => [Object.keys(server.marks.saved), Object.keys(server.marks.visited)]).toEqual([[], ["3"]]);
  await page.getByRole("button", { name: "Fortryd" }).click();
  await expect.poll(() => server.marks).toEqual({ saved: { 3: time }, visited: {} });
});

test("ændringer uden net overlever, at siden lukkes", async ({ page }) => {
  const server = await start(page, "/fortidsminde/3", { saved: { 3: time }, visited: {} }, true);
  await expect(button(page, "Gemt")).toBeVisible();
  server.offline = true;
  await button(page, "Gemt").click();
  await expect(button(page, "Gem")).toBeVisible();
  await page.goto("about:blank");
  server.offline = false;
  await page.goto("/fortidsminde/3");
  await expect.poll(() => server.marks.saved).toEqual({});
  await expect(button(page, "Gem")).toBeVisible();
});

test("listen fjernes fra browseren, når man logger ud", async ({ page }) => {
  const server = await start(page, "/konto", { saved: { 3: time }, visited: {} }, true);
  await expect(page.getByText("Du har gemt 1 og besøgt 0")).toBeVisible();
  await page.getByRole("button", { name: "Log ud" }).click();
  await expect(page.getByRole("textbox", { name: "Mailadresse" })).toBeVisible();
  expect(server.marks.saved).toEqual({ 3: time });
  expect(await page.evaluate(() => localStorage.getItem("mine-fortidsminder"))).not.toMatch(/gorm|2026/);
});

test("udløber login, bliver ændringerne sendt efter næste login", async ({ page }) => {
  const server = await start(page, "/fortidsminde/3", { saved: { 3: time }, visited: {} }, true);
  await expect(button(page, "Gemt")).toBeVisible();
  server.signedIn = false;
  await button(page, "Gemt").click();
  await page.goto("/konto");
  await expect(page.getByText("Du er blevet logget ud")).toBeVisible();
  await signIn(page);
  await expect(page.getByText("Du har gemt 0 og besøgt 0")).toBeVisible();
  expect(server.marks.saved).toEqual({});
});

test("en anden konto i samme browser får ikke den førstes steder", async ({ page }) => {
  const server = await start(page, "/konto", { saved: { 3: time }, visited: {} }, true);
  await expect(page.getByText("Du har gemt 1 og besøgt 0")).toBeVisible();
  Object.assign(server, { email: "thyra@example.com", marks: { saved: {}, visited: { 1: time } } });
  await page.reload();
  await expect(page.getByText("Du har gemt 0 og besøgt 1")).toBeVisible();
  expect(server.marks.saved).toEqual({});
});

test("brugeren kan se og hente alt, der er gemt", async ({ page }) => {
  await start(page, "/konto", { saved: { 3: time, 999: time }, visited: { 5: time } }, true);
  await page.getByRole("link", { name: "Se dine data" }).click();
  await expect(page.getByRole("heading", { name: "Gemt (2)" })).toBeVisible();
  await expect(page.getByRole("link", { name: "Poskær Stenhus" })).toBeVisible();
  await expect(page.getByText("Nr. 999, som ikke længere er i registeret")).toBeVisible();
  await expect(page.getByText("(den, du bruger nu)")).toBeVisible();
  await expect(page.getByRole("link", { name: "Hent som PDF" })).toHaveAttribute("href", "/api/v1/account/data.pdf");
  await accessible(page);
  // Et klik ville hente filen uden om de faste svar.
  const json = page.getByRole("link", { name: "Hent som JSON" });
  await expect(json).toHaveAttribute("href", "/api/v1/account/data");
  await expect(json).toHaveAttribute("download", "find-fortiden-mine-data.json");
  await page.getByRole("button", { name: "Tilbage til din konto" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Din konto" })).toBeVisible();
});

test("brugeren kan bede os glemme sig", async ({ page }) => {
  const server = await start(page, "/konto", { saved: { 3: time }, visited: {} }, true);
  await page.getByRole("button", { name: "Glem mig" }).click();
  await page.getByRole("button", { name: "Behold kontoen" }).click();
  await page.getByRole("button", { name: "Glem mig" }).click();
  await page.getByRole("button", { name: "Slet alt om mig" }).click();
  await expect(page.getByText("Vi har glemt dig")).toBeVisible();
  await accessible(page);
  expect(server.marks.saved).toEqual({});
  expect(await page.evaluate(() => JSON.stringify({ ...localStorage, ...sessionStorage }))).not.toMatch(/gorm|2026/);
});

test("siden siger ikke, at man er logget ud, før den ved det", async ({ page }) => {
  await start(page, "/konto", { saved: { 3: time }, visited: {} }, true);
  await expect(page.getByText("Du har gemt 1 og besøgt 0")).toBeVisible();
  let release = () => {};
  const held = new Promise<void>((resolve) => { release = resolve; });
  await page.route("**/api/v1/meta", async (r) => { await held; await r.fallback(); });
  await page.reload();
  await expect(page.getByRole("status", { name: "Henter fortidsminder" })).toBeVisible();
  await expect(page.getByText("Du er blevet logget ud")).toHaveCount(0);
  await expect(page.getByRole("textbox", { name: "Mailadresse" })).toHaveCount(0);
  release();
  await expect(page.getByText("Du er logget ind som gorm@example.com")).toBeVisible();
});

test("uden forbindelse kan man prøve igen på siden med sine data", async ({ page }) => {
  const server = await start(page, "/om", { saved: {}, visited: {} }, true);
  server.offline = true;
  await page.goto("/konto/data");
  await expect(page.getByText("Dine data kunne ikke hentes")).toBeVisible({ timeout: 20_000 });
  server.offline = false;
  await page.getByRole("button", { name: "Prøv igen" }).click();
  await expect(page.getByRole("link", { name: "Hent som PDF" })).toBeVisible();
});

test("er brugeren glemt fra en anden enhed, ryddes listen også her", async ({ page }) => {
  const server = await start(page, "/konto", { saved: { 3: time }, visited: {} }, true);
  await expect(page.getByText("Du har gemt 1 og besøgt 0")).toBeVisible();
  server.signedIn = false;
  await page.reload();
  await expect(page.getByText("Du er blevet logget ud")).toBeVisible();
  expect(await page.evaluate(() => localStorage.getItem("mine-fortidsminder"))).not.toMatch(/gorm|2026/);
});

test("privatlivssiden er tilgængelig, og uden konti er der ingen link til login", async ({ page }) => {
  await start(page, "/privatliv");
  await expect(page.getByRole("heading", { level: 1, name: "Privatliv" })).toBeVisible();
  await accessible(page);
  await page.unrouteAll();
  await mockApi(page);
  await page.goto("/");
  const role = test.info().project.name === "mobil" ? "menuitem" : "link";
  if (role === "menuitem") await page.getByRole("button", { name: "Menu" }).click();
  await expect(page.getByRole(role, { name: /^Om/ })).toBeAttached();
  await expect(page.getByRole(role, { name: /Log ind|konto/i })).toHaveCount(0);
});

test("en side dækker guiden, og man vender tilbage til det samme sted", async ({ page }, { project }) => {
  await start(page, "/?type=Rundh%C3%B8j#13.0/56.2000/10.5000", { saved: {}, visited: {} });
  const mobile = project.name === "mobil";
  const opener = mobile ? page.getByRole("button", { name: "Menu" }) : page.getByRole("link", { name: /^Om/ });
  await expect(page).toHaveURL(/#13\.0\/56\.2000/);
  await opener.focus();
  await page.keyboard.press("Enter");
  if (mobile) await page.getByRole("menuitem", { name: "Om guiden" }).press("Enter");
  await expect(page.getByRole("heading", { level: 1, name: "Find Fortiden" })).toBeVisible();
  await expect(page.getByRole("main")).toBeFocused();
  await expect(page.getByRole("region", { name: "Kort" })).toHaveCount(0);
  await accessible(page);
  await page.getByRole("button", { name: "Tilbage til kortet" }).click();
  await expect(page).toHaveURL(/\/\?type=Rundh%C3%B8j#13\.0\/56\.2000/);
  await expect(page).toHaveTitle("Find Fortiden – Danmarks fortidsminder");
  await expect(opener).toBeFocused();
});

test("fra et fortidsminde kommer man tilbage til det samme fortidsminde", async ({ page }) => {
  await start(page, "/fortidsminde/3", { saved: {}, visited: {} });
  const name = await page.getByRole("heading", { level: 1 }).innerText();
  await expect(page).toHaveTitle(new RegExp(name));
  const mobile = test.info().project.name === "mobil";
  if (mobile) await page.getByRole("button", { name: "Menu" }).click();
  await page.getByRole(mobile ? "menuitem" : "link", { name: "Log ind" }).click();
  await page.getByRole("link", { name: "Sådan bruger vi dine oplysninger" }).click();
  await expect(page).toHaveTitle(/^Privatliv/);
  await page.getByRole("button", { name: "Tilbage til kortet" }).click();
  await expect(page).toHaveURL(/\/fortidsminde\/3/);
  await expect(page.getByRole("heading", { level: 1, name })).toBeVisible();
  await expect(page).toHaveTitle(new RegExp(name));
});

test("en side, der åbnes direkte, henter ikke kortet, før man går til det", async ({ page }) => {
  let fetched = 0;
  page.on("request", (r) => { if (/MapView/.test(r.url())) fetched++; });
  await start(page, "/om#13.0/56.2000/10.5000");
  await expect(page.getByRole("heading", { level: 1, name: "Find Fortiden" })).toBeVisible();
  await page.waitForLoadState("networkidle");
  expect(fetched).toBe(0);
  await page.getByRole("button", { name: "Tilbage til kortet" }).click();
  await expect(page.locator(".maplibregl-canvas")).toBeVisible();
  await expect(page).toHaveURL(/\/#13\.0\/56\.2000/);
  await expect(page).toHaveTitle("Find Fortiden – Danmarks fortidsminder");
});

test("man kan se, hvordan kontoen slettes, uden at være logget ind", async ({ page }) => {
  await start(page, "/konto");
  await expect(page.getByRole("heading", { name: "Slet din konto" })).toBeVisible();
  await expect(page.getByText(/Vil du have din konto på Find Fortiden slettet\? Log ind, og vælg »Glem mig«/)).toBeVisible();
  await expect(page.getByRole("link", { name: "kontakt@vestigia.dk" })).toBeVisible();
  await accessible(page);
  await signIn(page);
  await expect(page.getByRole("heading", { name: "Slet din konto" })).toHaveCount(0);
});
