// Prøver appen på en tilsluttet telefon eller emulator mod findfortiden.dk: et gemt sted skal kunne læses uden net.
import { execFileSync } from "node:child_process";
import { mkdirSync } from "node:fs";
import { _android } from "playwright-core";

const pkg = "dk.vestigia.findfortiden";
const [device] = await _android.devices();
if (!device) throw new Error("Ingen Android-enhed er tilsluttet.");
mkdirSync("billeder", { recursive: true });
const wait = (ms) => new Promise((done) => setTimeout(done, ms));
const picture = async (name) => { await wait(3000); await device.screenshot({ path: `billeder/${name}.png` }); };
const online = (on) => ["wifi", "data"].map((x) => execFileSync("adb", ["shell", "svc", x, on ? "enable" : "disable"]));
async function open() {
  await device.shell(`am force-stop ${pkg}`);
  await device.shell(`am start -W -n ${pkg}/.MainActivity`);
  const page = await (await device.webView({ pkg }, { timeout: 60_000 })).page();
  page.setDefaultTimeout(60_000);
  return page;
}

try {
  let page = await open();
  // Emulatoren kan være startet, før den er på nettet. Så prøver vi igen som en bruger.
  const map = page.locator("canvas.maplibregl-canvas");
  for (let i = 0; i < 3 && !(await map.waitFor({ timeout: 30_000 }).then(() => true, () => false)); i++) await page.getByText("Prøv igen").click({ timeout: 5_000 }).catch(() => {});
  await map.waitFor();
  await picture("1-forside");
  await page.goto("https://findfortiden.dk/fortidsminde/" + await page.evaluate(async () =>
    (await (await fetch("/api/v1/monuments.geojson")).json()).features.find((f) => f.properties.attraction).id));
  const name = await page.locator("article h1").innerText();
  await page.getByRole("button", { name: "Gem", exact: true }).click();
  // page.waitForFunction venter ikke på et asynkront svar, så vi spørger selv.
  const stored = () => page.evaluate(async () => !!(await navigator.serviceWorker.getRegistration())?.active
    && (await caches.has("gemte-1")) && (await (await caches.open("gemte-1")).keys()).length === 1);
  for (let i = 0; !(await stored()); i++) {
    if (i === 60) throw new Error("Stedet blev ikke gemt til brug uden net.");
    await wait(1000);
  }
  await picture("2-gemt");

  online(false);
  await wait(3000);
  page = await open();
  await page.getByRole("button", { name: /^Gemt/ }).click();
  await page.getByRole("button", { name: "Gør listen større" }).click();
  await page.getByRole("link", { name: new RegExp(name.replace(/[^\p{L}\p{N} ]/gu, ".")) }).click();
  await page.locator("article h1", { hasText: name }).waitFor();
  await picture("3-uden-net");
  console.log(`»${name}« kan læses uden net.`);
} catch (e) {
  await picture("fejl");
  throw e;
} finally {
  online(true);
  await device.close();
}
