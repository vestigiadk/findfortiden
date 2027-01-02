export const siteName = "Find Fortiden";
export const contact = "kontakt@vestigia.dk";
// Forsidens titel. Den skal svare til frontTitle i internal/web/web.go.
export const frontTitle = `${siteName} – Danmarks fortidsminder`;

/** Fælles ord for det, listen viser, i ental og flertal. */
const nouns = { monuments: ["fortidsminde", "fortidsminder"], buildings: ["fredet bygning", "fredede bygninger"], churches: ["kirke", "kirker"], all: ["sted", "steder"] } as const;
export const nounFor = (only: "monuments" | "buildings" | "churches" | undefined, n = 2) => nouns[only ?? "all"][n === 1 ? 0 : 1];
