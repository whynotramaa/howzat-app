import { useQuery } from "@tanstack/react-query";
import type { AppInfo } from "../data/gen/api";
import { read } from "../data/queries";

export const useAppInfo = () =>
  useQuery({ ...read<AppInfo>("/app", true), staleTime: Number.POSITIVE_INFINITY });

export const useVoice = () => useAppInfo().data?.voice ?? false;
