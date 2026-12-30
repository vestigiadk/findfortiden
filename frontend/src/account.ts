import { queryOptions, useQuery } from "@tanstack/react-query";
import { api, ApiError, useMeta } from "./api/client";
import type { components } from "./api/schema";
import { clearMine, forgetSignedOut, countOf, type Marked, type MineKind, mineKinds, readMine, subscribeMine, writeMine } from "./mine";

export type Account = NonNullable<components["schemas"]["Session"]["account"]>;

const names = { gemt: "saved", besoegt: "visited" } as const;

function check<T>({ data, error, response }: { data?: T; error?: { detail?: string }; response: Response }) {
  if (!response.ok) throw new ApiError(response.status, error?.detail);
  return data;
}
const fetchAccount = async () => {
  const account = check(await api.GET("/account", { cache: "no-store" }))?.account ?? null;
  if (!account) forgetSignedOut();
  return account;
};

/** Alt, der er gemt om brugeren. Hentes på ny, hver gang siden åbnes. */
export const dataQuery = queryOptions({
  queryKey: ["account", "data"], gcTime: 0,
  queryFn: async () => check(await api.GET("/account/data", { cache: "no-store" }))!,
});

async function sendPending() {
  for (let pending = readMine().udestaar; Object.keys(pending).length; pending = readMine().udestaar) {
    const saved: Record<string, string> = {}, visited: Record<string, string> = {};
    for (const [name, time] of Object.entries(pending)) {
      const [kind, id] = name.split("/") as [MineKind, string];
      if (time) (kind === "gemt" ? saved : visited)[id] = time;
      else check(await api.DELETE("/account/marks/{kind}/{id}", { params: { path: { kind: names[kind], id: Number(id) } } }));
    }
    if (Object.keys(saved).length || Object.keys(visited).length) check(await api.POST("/account/marks", { body: { saved, visited } }));
    // Det, der er ændret igen undervejs, bliver liggende til næste runde.
    const now = readMine();
    writeMine({ ...now, udestaar: Object.fromEntries(Object.entries(now.udestaar).filter(([name, time]) => !(name in pending) || pending[name as keyof typeof pending] !== time)) });
  }
}

// Én ad gangen, så en sletning ikke overhales af den tilføjelse, den skulle fjerne.
let queue: Promise<unknown> = Promise.resolve();
function inTurn<T>(work: () => Promise<T>): Promise<T> {
  const result = queue.then(work);
  queue = result.catch(() => undefined);
  return result;
}

let waiting = false;
/** Sender ændringer til kontoen. Uden net bliver de liggende, til der er forbindelse igen. */
function flush() {
  if (waiting || !Object.keys(readMine().udestaar).length) return;
  waiting = true;
  inTurn(() => { waiting = false; return sendPending(); }).catch(() => undefined);
}
subscribeMine(flush);
window.addEventListener("online", flush);

/** Henter kontoen og gør listen her og på kontoen ens. */
const sync = () => inTurn(async () => {
  let account = await fetchAccount();
  if (!account) return null;
  const { konto, udestaar: _, ...own } = readMine();
  if (konto === account.email) {
    await sendPending();
    account = await fetchAccount();
  } else if (!konto && mineKinds.some((k) => countOf(own, k))) {
    // Første login i denne browser: det, der allerede er gemt her, kommer med på kontoen.
    check(await api.POST("/account/marks", { body: { saved: own.gemt, visited: own.besoegt } }));
    account = await fetchAccount();
  }
  if (!account) return null;
  const now = readMine();
  // Er noget ændret, mens vi hentede, er listen her den nyeste. Den sendes af flush.
  if (now.konto !== account.email || !Object.keys(now.udestaar).length)
    writeMine({ konto: account.email, udestaar: {}, gemt: account.marks.saved as Marked, besoegt: account.marks.visited as Marked });
  return account;
});

export const accountQuery = queryOptions({ queryKey: ["account"], queryFn: sync, staleTime: 60_000 });

/** Kontoen, null uden login og undefined, indtil det er afklaret, eller hvis konti er slået fra. enabled er undefined, indtil vi ved det. */
export function useAccount() {
  const meta = useMeta();
  const enabled = meta.data?.accounts;
  const account = useQuery({ ...accountQuery, enabled: !!enabled });
  return { enabled, data: account.data, error: meta.error ?? account.error, refetch: () => { if (meta.data) account.refetch(); else meta.refetch(); } };
}

export const requestCode = async (email: string) => { check(await api.POST("/account/login", { body: { email } })); };
export const enterCode = async (code: string, remember: boolean) => { check(await api.POST("/account/session", { body: { code, remember } })); };

/** Sender det sidste til kontoen, logger ud og fjerner listen fra browseren. */
export const logout = () => inTurn(async () => {
  await sendPending();
  check(await api.DELETE("/account/session"));
  clearMine();
});
export const deleteAccount = () => inTurn(async () => {
  check(await api.DELETE("/account"));
  clearMine();
});
