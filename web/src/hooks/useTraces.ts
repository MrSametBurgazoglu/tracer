import { useQuery } from "@tanstack/react-query";
import { fetchTraces } from "../api/client";
import type { Trace } from "../types";

interface UseTracesParams {
  service_name?: string;
  type?: string;
  operation_name?: string;
  sort_by?: string;
  sort_order?: string;
  page_size?: number;
  page_token?: string;
}

interface UseTracesResult {
  traces: Trace[];
  nextToken: string;
  isLoading: boolean;
  error: Error | null;
  refetch: () => void;
}

export function useTraces(params?: UseTracesParams): UseTracesResult {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["traces", params],
    queryFn: async () => {
      const res = await fetchTraces(params);
      if (res.ErrorMsg) {
        throw new Error(res.ErrorMsg);
      }
      return res.Data;
    },
  });

  return {
    traces: (data?.traces ?? []) as Trace[],
    nextToken: data?.next_page_token ?? "",
    isLoading,
    error,
    refetch,
  };
}
