import { keepPreviousData, useInfiniteQuery, useQuery } from "@tanstack/react-query";
import createClient from "openapi-fetch";
import { membersOf } from "../periods";
import type { components, paths } from "./schema";

export type Monument = components["schemas"]["Monument"];
export type MonumentDetails = components["schemas"]["MonumentDetails"];
export type TypeCount = components["schemas"]["TypeCount"];
export type Points = components["schemas"]["PointCollection"];
export type Filters = { q: string; types: string[]; periods: string[] };

const api = createClient<paths>({ baseUrl: "/api/v1" });

export class ApiError extends Error {
  constructor(readonly status: number, detail?: string) { super(detail ?? "Der opstod en fejl. Prøv igen om lidt."); }
}

function unwrap<T>(r: { data?: T; error?: { detail?: string }; response: Response }): T {
  if (r.data === undefined) throw new ApiError(r.response.status, r.error?.detail);
  return r.data;
}

const clean = (f: Filters) => ({ q: f.q || undefined, type: f.types.length ? f.types : undefined, period: f.periods.length ? f.periods.flatMap(membersOf) : undefined });

export const useMeta = () =>
  useQuery({ queryKey: ["meta"], queryFn: async () => unwrap(await api.GET("/meta")), staleTime: Infinity });

export const noFilters: Filters = { q: "", types: [], periods: [] };

export const usePoints = (f: Filters, enabled = true) =>
  useQuery({
    queryKey: ["points", f],
    queryFn: async ({ signal }) => unwrap(await api.GET("/monuments.geojson", { params: { query: clean(f) }, signal })),
    staleTime: Infinity, placeholderData: keepPreviousData, structuralSharing: false, enabled,
  });

export const useMonuments = (f: Filters, bbox: string | undefined, enabled: boolean) =>
  useInfiniteQuery({
    queryKey: ["monuments", f, bbox],
    queryFn: async ({ pageParam, signal }) =>
      unwrap(await api.GET("/monuments", { params: { query: { ...clean(f), bbox, page: pageParam } }, signal })),
    initialPageParam: 1,
    getNextPageParam: (last) => (last.page * last.pageSize < last.total ? last.page + 1 : undefined),
    placeholderData: keepPreviousData, enabled,
  });

export const useMonument = (id: number, enabled = true) =>
  useQuery({
    queryKey: ["monument", id],
    queryFn: async ({ signal }) => unwrap(await api.GET("/monuments/{id}", { params: { path: { id } }, signal })),
    staleTime: Infinity, enabled,
  });
