import { useQuery } from "@tanstack/react-query";
import { fetchSpans } from "../api/client";
import type { Span } from "../types";

interface UseSpansParams {
  service_name?: string;
  type?: string;
  operation?: string;
  sort_by?: string;
  sort_order?: string;
  page_size?: number;
  page_token?: string;
}

interface UseSpansResult {
  spans: Span[];
  nextToken: string;
  isLoading: boolean;
  error: Error | null;
  refetch: () => void;
}

export function useSpans(params?: UseSpansParams): UseSpansResult {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["spans", params],
    queryFn: async () => {
      const res = await fetchSpans(params);
      if (res.ErrorMsg) {
        throw new Error(res.ErrorMsg);
      }
      return res.Data;
    },
  });

  return {
    spans: (data?.spans ?? []) as Span[],
    nextToken: data?.next_page_token ?? "",
    isLoading,
    error,
    refetch,
  };
}
