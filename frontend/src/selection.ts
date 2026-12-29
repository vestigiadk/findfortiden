/** En gruppe med de valg, den omfatter. Bruges både til perioder og typer. */
export type Choices = { name: string; members: string[] };

// Et valg er en liste med navne på grupper og medlemmer. Er alle medlemmer valgt, står kun gruppen i listen.

export const isChosen = (chosen: string[], name: string, group?: Choices) =>
  chosen.includes(name) || (!!group && chosen.includes(group.name));

export function toggle(chosen: string[], name: string, group?: Choices): string[] {
  if (!group) return chosen.includes(name) ? chosen.filter((c) => c !== name) : [...chosen, name];
  if (chosen.includes(group.name)) return [...without(chosen, group), ...group.members.filter((m) => m !== name)];
  const next = toggle(chosen, name);
  return group.members.every((m) => next.includes(m)) ? [...without(next, group), group.name] : next;
}

export const toggleGroup = (chosen: string[], group: Choices): string[] =>
  chosen.includes(group.name) ? without(chosen, group) : [...without(chosen, group), group.name];

/** Om alle, nogle eller ingen i gruppen er valgt. */
export const stateOf = (chosen: string[], group: Choices): boolean | "mixed" =>
  chosen.includes(group.name) || (group.members.some((m) => chosen.includes(m)) && "mixed");

const without = (chosen: string[], group: Choices) => chosen.filter((c) => c !== group.name && !group.members.includes(c));
