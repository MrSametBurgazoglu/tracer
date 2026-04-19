export interface Span {
  trace_id: string;
  span_id: string;
  parent_span_id: string;
  operation: string;
  name: string;
  type: string;
  start_time: string;
  duration_ns: number;
  tags: Record<string, string>;
  logs: SpanLog[];
  extra: string;
  process?: Process;
}

export interface SpanLog {
  message: string;
  timestamp: string;
  fields: Record<string, string>;
}

export interface Trace {
  trace_id: string;
  spans: Span[];
}

export interface Process {
  id: string;
  service_name: string;
  name: string;
  host: string;
  type: string;
  tags: Record<string, string>;
  extra: string;
  created_at: string;
}

export interface ApiResponse<T> {
  Data: T;
  ErrorMsg: string;
}

export interface TracesResponse {
  traces: Trace[];
  next_page_token: string;
}

export interface TraceDetailResponse {
  spans: Span[];
}

export interface ProcessesResponse {
  processes: Process[];
  next_page_token: string;
}

export interface SpansResponse {
  spans: Span[];
  next_page_token: string;
}

export type ApiResult<T> =
  | { success: true; data: T }
  | { success: false; error: string };
