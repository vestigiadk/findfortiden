export const siteName = "Find Fortiden";
export const contact = "kontakt@vestigia.dk";
// Forsidens titel. Den skal svare til frontTitle i internal/web/web.go.
export const frontTitle = `${siteName} – Danmarks fortidsminder`;

/** Fælles ord for det, listen viser, i ental og flertal. */
export const nounFor = (only: "monuments" | "buildings" | undefined, n = 2) =>
  only === "monuments" ? (n === 1 ? "fortidsminde" : "fortidsminder") : only === "buildings" ? (n === 1 ? "fredet bygning" : "fredede bygninger") : n === 1 ? "sted" : "steder";
