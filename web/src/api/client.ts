import type {
  ApiResponse,
  TracesResponse,
  TraceDetailResponse,
  ProcessesResponse,
  SpansResponse,
} from "../types";

const API_BASE =
  import.meta.env.VITE_API_URL ?? "http://localhost:8080";

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    headers: { Accept: "application/json" },
    ...init,
  });
  if (!res.ok) {
    throw new Error(`API error ${res.status}: ${res.statusText}`);
  }
  return res.json();
}

export async function fetchTraces(params?: {
  service_name?: string;
  type?: string;
  operation_name?: string;
  page_size?: number;
  page_token?: string;
}): Promise<ApiResponse<TracesResponse>> {
  const qs = new URLSearchParams();
  if (params?.service_name) qs.set("service_name", params.service_name);
  if (params?.type) qs.set("type", params.type);
  if (params?.operation_name) qs.set("operation_name", params.operation_name);
  if (params?.page_size) qs.set("page_size", String(params.page_size));
  if (params?.page_token) qs.set("page_token", params.page_token);
  const query = qs.toString();
  return request<ApiResponse<TracesResponse>>(
    `/api/traces${query ? `?${query}` : ""}`
  );
}

export async function fetchTrace(
  traceId: string
): Promise<ApiResponse<TraceDetailResponse>> {
  return request<ApiResponse<TraceDetailResponse>>(
    `/api/traces/${encodeURIComponent(traceId)}`
  );
}

export async function fetchProcesses(params?: {
  page_size?: number;
  page_token?: string;
}): Promise<ApiResponse<ProcessesResponse>> {
  const qs = new URLSearchParams();
  if (params?.page_size) qs.set("page_size", String(params.page_size));
  if (params?.page_token) qs.set("page_token", params.page_token);
  const query = qs.toString();
  return request<ApiResponse<ProcessesResponse>>(
    `/api/processes${query ? `?${query}` : ""}`
  );
}

export async function fetchSpans(params?: {
  service_name?: string;
  type?: string;
  operation?: string;
  sort_by?: string;
  sort_order?: string;
  page_size?: number;
  page_token?: string;
}): Promise<ApiResponse<SpansResponse>> {
  const qs = new URLSearchParams();
  if (params?.service_name) qs.set("service_name", params.service_name);
  if (params?.type) qs.set("type", params.type);
  if (params?.operation) qs.set("operation", params.operation);
  if (params?.sort_by) qs.set("sort_by", params.sort_by);
  if (params?.sort_order) qs.set("sort_order", params.sort_order);
  if (params?.page_size) qs.set("page_size", String(params.page_size));
  if (params?.page_token) qs.set("page_token", params.page_token);
  const query = qs.toString();
  return request<ApiResponse<SpansResponse>>(
    `/api/spans${query ? `?${query}` : ""}`
  );
}
