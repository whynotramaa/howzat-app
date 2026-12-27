import {
  dehydrate,
  hydrate,
  infiniteQueryOptions,
  QueryClient,
  queryOptions,
  useMutation,
  useQueryClient,
} from "@tanstack/react-query";
import { newId } from "../lib/id";
import { toast } from "../ui/toast";
import { ApiError, request, Unreachable } from "./client";
import { keep, recall } from "./db";
import { explain } from "./problems";

const week = 7 * 24 * 60 * 60 * 1000;
const cacheKey = "cache";
const saveEvery = 1000;

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 15_000,
      gcTime: week,
      networkMode: "offlineFirst",
      retry: (count, error) =>
        count < 2 &&
        (error instanceof Unreachable || (error instanceof ApiError && error.status >= 500)),
      retryDelay: (count, error) =>
        error instanceof Unreachable && error.retryAfter
          ? error.retryAfter * 1000
          : 800 * 2 ** count,
    },
    mutations: { networkMode: "always" },
  },
});

export const keyOf = (path: string) => path.split(/[/?&]/).filter(Boolean);

export const read = <T>(path: string, open = false) =>
  queryOptions({
    queryKey: keyOf(path),
    queryFn: ({ signal }) => request<T>(path, { signal, open }),
    meta: { keep: !open && !path.startsWith("/admin") },
  });

const pageSize = 50;

type Cursor = Record<string, string>;

export const pages = <Row>(path: string, next: (last: Row) => Cursor, first: Cursor = {}) =>
  infiniteQueryOptions({
    queryKey: [...keyOf(path), "pages"],
    queryFn: ({ pageParam, signal }) =>
      request<Row[]>(`${path}?${new URLSearchParams({ ...first, ...pageParam })}`, { signal }),
    initialPageParam: {} as Cursor,
    getNextPageParam: (rows) => {
      const last = rows[pageSize - 1];
      return last && next(last);
    },
  });

export const refresh = (...paths: string[]) =>
  Promise.all(paths.map((path) => queryClient.invalidateQueries({ queryKey: keyOf(path) })));

export const send = <T = void>(method: string, path: string, body?: unknown) =>
  request<T>(path, { method, body, key: newId() });

type SaveOptions<In, Out> = {
  refresh?: string[];
  done?: string;
  after?: (out: Out, input: In) => void;
  quiet?: boolean;
};

export function useSave<In = void, Out = void>(
  run: (input: In) => Promise<Out>,
  options: SaveOptions<In, Out> = {},
) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: run,
    onSuccess: (out, input) => {
      for (const path of options.refresh ?? [])
        void client.invalidateQueries({ queryKey: keyOf(path) });
      if (options.done) toast({ title: options.done });
      options.after?.(out, input);
    },
    onError: (error) => {
      if (!options.quiet) toast({ title: explain(error), tone: "live" });
    },
  });
}

let saving: ReturnType<typeof setTimeout> | undefined;
let paused = false;

export function pauseCache() {
  paused = true;
  clearTimeout(saving);
}

function saveCache() {
  saving = undefined;
  const queries = dehydrate(queryClient, {
    shouldDehydrateQuery: (query) =>
      query.state.data !== undefined &&
      query.meta?.keep !== false &&
      Date.now() - query.state.dataUpdatedAt < week,
  });
  void keep(cacheKey, queries);
}

export async function openCache() {
  const saved = await recall<unknown>(cacheKey);
  if (saved) hydrate(queryClient, saved);
  queryClient.getQueryCache().subscribe((change) => {
    if (paused || change.type !== "updated" || change.action.type !== "success") return;
    saving ??= setTimeout(saveCache, saveEvery);
  });
}

export function closeCache() {
  clearTimeout(saving);
  saving = undefined;
  queryClient.clear();
}
