import { keepPreviousData, useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import createClient from "openapi-fetch";
import { membersOf } from "../periods";
import type { components, paths } from "./schema";

export type Monument = components["schemas"]["Monument"];
export type MonumentDetails = components["schemas"]["MonumentDetails"];
export type TypeCount = components["schemas"]["TypeCount"];
export type Place = components["schemas"]["Place"];
export type Points = components["schemas"]["PointCollection"];
export type Filters = { q: string; types: string[]; periods: string[]; worth: boolean };

const api = createClient<paths>({ baseUrl: "/api/v1" });

export class ApiError extends Error {
  constructor(readonly status: number, detail?: string) { super(detail ?? "Der opstod en fejl. Prøv igen om lidt."); }
}

function unwrap<T>(r: { data?: T; error?: { detail?: string }; response: Response }): T {
  if (r.data === undefined) throw new ApiError(r.response.status, r.error?.detail);
  return r.data;
}

const clean = (f: Filters) => ({ q: f.q || undefined, type: f.types.length ? f.types : undefined, period: f.periods.length ? f.periods.flatMap(membersOf) : undefined, worthVisiting: f.worth || undefined });

export const useMeta = () =>
  useQuery({ queryKey: ["meta"], queryFn: async () => unwrap(await api.GET("/meta")), staleTime: Infinity });

export const noFilters: Filters = { q: "", types: [], periods: [], worth: false };

/**
 * Kortets punkter. Serveren søger kun på fritekst. Resten filtreres her,
 * så kortet skifter med det samme.
 */
export function usePoints({ q, types, periods, worth }: Filters) {
  const { data: all, error, refetch, isPlaceholderData } = useQuery({
    queryKey: ["points", q],
    queryFn: async ({ signal }) => unwrap(await api.GET("/monuments.geojson", { params: { query: { q: q || undefined } }, signal })),
    staleTime: Infinity, placeholderData: keepPreviousData, structuralSharing: false,
  });
  const { data: meta, error: metaError, refetch: refetchMeta } = useMeta();
  const data = useMemo(() => {
    if (!all || (!types.length && !periods.length && !worth)) return all;
    if (types.length && !meta) return undefined; // Grupperne kendes først, når meta er hentet.
    const wantedPeriods = new Set(periods.flatMap(membersOf));
    const chosen = new Set(types);
    const wantedTypes = new Set([...types, ...(meta?.types ?? []).filter((t) => chosen.has(t.group)).map((t) => t.name)]);
    return {
      ...all,
      features: all.features.filter(({ properties: p }) =>
        (!worth || p.attraction || p.sign) && (!wantedTypes.size || wantedTypes.has(p.type)) && (!wantedPeriods.size || wantedPeriods.has(p.period))),
    };
  }, [all, meta, types, periods, worth]);
  const needsMeta = types.length > 0 && !meta;
  return {
    data, isPlaceholderData, error: error ?? (needsMeta ? metaError : null),
    refetch: () => { if (error) refetch(); if (metaError) refetchMeta(); },
  };
}

export const useMonuments = (f: Filters, bbox: string | undefined, enabled: boolean) =>
  useInfiniteQuery({
    queryKey: ["monuments", f, bbox],
    queryFn: async ({ pageParam, signal }) =>
      unwrap(await api.GET("/monuments", { params: { query: { ...clean(f), bbox, page: pageParam } }, signal })),
    initialPageParam: 1,
    getNextPageParam: (last) => (last.page * last.pageSize < last.total ? last.page + 1 : undefined),
    placeholderData: keepPreviousData, enabled,
  });

/** Byer og kommuner, hvis navn begynder med teksten. Fejler opslaget, er der bare ingen forslag. */
export const usePlaces = (q: string) =>
  useQuery({
    queryKey: ["places", q],
    queryFn: async ({ signal }) => unwrap(await api.GET("/places", { params: { query: { q } }, signal })).items,
    staleTime: Infinity, enabled: q.length > 1,
  }).data ?? noPlaces;
const noPlaces: Place[] = [];

export const useMonument = (id: number, enabled = true) =>
  useQuery({
    queryKey: ["monument", id],
    queryFn: async ({ signal }) => unwrap(await api.GET("/monuments/{id}", { params: { path: { id } }, signal })),
    staleTime: Infinity, enabled,
  });
