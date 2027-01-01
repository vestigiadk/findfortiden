export type LayerId = "terraen" | "luftfoto" | "1800-tallet";

/** Kortene, man kan vælge. Det første er vores eget, se mapStyle.ts, og har ingen id. */
export const layers: { id?: LayerId; name: string; description: string }[] = [
  { name: "Kort", description: "Veje, byer og stednavne" },
  { id: "terraen", name: "Terræn", description: "Volde og høje uden træer og bygninger" },
  { id: "luftfoto", name: "Luftfoto", description: "Landskabet fra oven, før træerne springer ud" },
  { id: "1800-tallet", name: "1800-tallet", description: "Målebordsblade fra 1842–1912" },
];

export const layerOf = (value: string | null) => layers.find((l) => l.id && l.id === value)?.id;
