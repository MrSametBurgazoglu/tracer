import { useQuery } from "@tanstack/react-query";
import { fetchProcesses } from "../api/client";
import type { Process } from "../types";

interface UseProcessesResult {
  processes: Process[];
  services: string[];
  isLoading: boolean;
  error: Error | null;
  refetch: () => void;
}

export function useProcesses(pageSize?: number): UseProcessesResult {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["processes", pageSize],
    queryFn: async () => {
      const res = await fetchProcesses({ page_size: pageSize });
      if (res.ErrorMsg) {
        throw new Error(res.ErrorMsg);
      }
      return res.Data;
    },
  });

  const processes = (data?.processes ?? []) as Process[];
  const services = [...new Set(processes.map((p) => p.service_name))].sort();

  return {
    processes,
    services,
    isLoading,
    error,
    refetch,
  };
}
