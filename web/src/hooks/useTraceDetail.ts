import { useQuery } from "@tanstack/react-query";
import { fetchTrace } from "../api/client";
import type { Span } from "../types";

export function useTraceDetail(traceId: string) {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["trace", traceId],
    queryFn: async () => {
      const res = await fetchTrace(traceId);
      if (res.ErrorMsg) {
        throw new Error(res.ErrorMsg);
      }
      return res.Data;
    },
    enabled: !!traceId,
  });

  return {
    spans: (data?.spans ?? []) as Span[],
    isLoading,
    error,
    refetch,
  };
}
