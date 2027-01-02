// Tager butiksbillederne af findfortiden.dk: node billeder.mjs [mappe ...]. Kræver npm ci i frontend og Chrome.
import { createRequire } from "node:module";
const { chromium } = createRequire(new URL("../frontend/", import.meta.url))("@playwright/test");

const devices = { iphone: [440, 956, 3], "iphone-mellem": [402, 874, 3], ipad: [1032, 1376, 2], android: [360, 800, 3] };
const only = process.argv.slice(2);
const saved = { gemt: Object.fromEntries([45414, 46729, 111031, 114740].map((id, i) => [id, `2027-01-01T1${i}:00:00Z`])), besoegt: {} };

const browser = await chromium.launch({ channel: "chrome" });
await Promise.all(Object.entries(devices).filter(([dir]) => !only.length || only.includes(dir)).map(async ([dir, [width, height, deviceScaleFactor]]) => {
  const shoot = async (name, path, { mine = saved, colorScheme = "light", act } = {}) => {
    const context = await browser.newContext({
      baseURL: "https://findfortiden.dk", viewport: { width, height }, deviceScaleFactor, isMobile: true, hasTouch: true, locale: "da-DK", colorScheme,
      serviceWorkers: "block", geolocation: { latitude: 56.2335, longitude: 10.548 }, permissions: ["geolocation"],
    });
    if (mine) await context.addInitScript((m) => localStorage.setItem("mine-fortidsminder", JSON.stringify(m)), mine);
    const page = await context.newPage();
    // Kortet skal være hentet og tegnet færdigt.
    const drawn = async () => { await page.waitForTimeout(1000); await page.waitForLoadState("networkidle"); await page.waitForTimeout(3000); };
    await page.goto(path, { waitUntil: "networkidle" });
    await drawn();
    if (act) { await act(page); await drawn(); }
    await page.screenshot({ path: new URL(`${dir}/${name}.png`, import.meta.url).pathname });
    await context.close();
  };
  await shoot("1-kort", "/", { mine: null });
  await shoot("2-sted", "/fortidsminde/114740");
  await shoot("3-terraen", "/fortidsminde/111031?kort=terraen#15.2/55.3941/11.2653");
  await shoot("4-naer", "/", { act: (p) => p.getByRole("button", { name: "I nærheden" }).first().tap() });
  await shoot("5-gemt", "/", { act: async (p) => {
    // På telefonen skal panelet op først, så kortet viser de gemte steder over det.
    const larger = p.getByRole("button", { name: "Gør listen større" });
    if (await larger.count()) { await larger.tap(); await p.waitForTimeout(700); }
    await p.getByRole("button", { name: /^Gemt/ }).first().tap();
  } });
  await shoot("6-moerkt", "/#11.2/56.22/10.55", { colorScheme: "dark" });
}));
await browser.close();
