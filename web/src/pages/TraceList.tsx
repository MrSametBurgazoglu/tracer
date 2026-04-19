import { useState, useMemo, useRef } from "react";
import { Link } from "react-router-dom";
import { fetchTraces } from "../api/client";
import type { Trace, Span } from "../types";
import { formatDuration, formatRelativeTime, getProcessDisplayName } from "../utils/format";
import TypeBadge from "../components/TypeBadge";
import { motion, AnimatePresence } from "motion/react";
import { useTraces } from "../hooks/useTraces";
import { useProcesses } from "../hooks/useProcesses";

const SPAN_TYPES = [
  "internal",
  "database",
  "internal-service",
  "middleware",
  "external-service",
];

function getRootSpan(trace: Trace): Span | undefined {
  return trace.spans.find(
    (s) => !s.parent_span_id || s.parent_span_id === ""
  );
}

function getServiceName(trace: Trace): string {
  const root = getRootSpan(trace);
  return root?.process?.service_name ?? root?.tags?.["service.name"] ?? "—";
}

function getTraceDuration(trace: Trace): number {
  if (trace.spans.length === 0) return 0;
  const root = getRootSpan(trace);
  return root?.duration_ns ?? 0;
}

function getTraceType(trace: Trace): string {
  const root = getRootSpan(trace);
  return root?.type ?? "internal";
}

export default function TraceList() {
  const [search, setSearch] = useState("");
  const [selectedType, setSelectedType] = useState("");
  const [selectedService, setSelectedService] = useState("");
  const [sortDesc, setSortDesc] = useState(true);
  const [extraTraces, setExtraTraces] = useState<Trace[]>([]);
  const [extraNextToken, setExtraNextToken] = useState("");
  const [loadingMore, setLoadingMore] = useState(false);
  const [moreError, setMoreError] = useState<string | null>(null);

  const { services } = useProcesses(1000);

  const filters = useMemo(() => ({
    service_name: selectedService || undefined,
    type: selectedType || undefined,
    operation_name: search || undefined,
    sort_by: "duration",
    sort_order: sortDesc ? "desc" : "asc",
    page_size: 50,
  }), [selectedService, selectedType, search, sortDesc]);

  const { traces, nextToken: hookNextToken, isLoading, error, refetch } = useTraces(filters);

  // Reset accumulation when filters change
  const filtersRef = useRef(filters);
  if (filtersRef.current !== filters) {
    filtersRef.current = filters;
    setExtraTraces([]);
    setExtraNextToken("");
  }

  const allTraces = useMemo(() => [...traces, ...extraTraces], [traces, extraTraces]);
  const nextToken = extraNextToken || hookNextToken;

  const loadMore = async () => {
    if (!nextToken || loadingMore) return;
    setLoadingMore(true);
    setMoreError(null);
    try {
      const res = await fetchTraces({
        ...filters,
        page_token: nextToken,
      });
      if (res.ErrorMsg) {
        setMoreError(res.ErrorMsg);
        return;
      }
      setExtraTraces((prev) => [...prev, ...res.Data.traces]);
      setExtraNextToken(res.Data.next_page_token);
    } catch (err) {
      setMoreError(err instanceof Error ? err.message : "Failed to fetch traces");
    } finally {
      setLoadingMore(false);
    }
  };

  return (
    <div className="flex h-full flex-col">
      <div className="flex items-center justify-between border-b border-border bg-deep px-6 py-3">
        <h1 className="text-lg font-semibold text-text-primary">Traces</h1>
        <div className="flex items-center gap-3">
          <select
            value={selectedType}
            onChange={(e) => setSelectedType(e.target.value)}
            className="h-8 rounded-md border border-border bg-surface px-3 text-sm text-text-primary transition-colors focus:border-border-focus focus:outline-none"
          >
            <option value="">All types</option>
            {SPAN_TYPES.map((t) => (
              <option key={t} value={t}>
                {t}
              </option>
            ))}
          </select>
          <select
            value={selectedService}
            onChange={(e) => setSelectedService(e.target.value)}
            className="h-8 rounded-md border border-border bg-surface px-3 text-sm text-text-primary transition-colors focus:border-border-focus focus:outline-none"
          >
            <option value="">All services</option>
            {services.map((s) => (
              <option key={s} value={s}>
                {s}
              </option>
            ))}
          </select>
          <div className="relative">
            <svg
              className="absolute top-1/2 left-3 h-3.5 w-3.5 -translate-y-1/2 text-text-muted"
              viewBox="0 0 16 16"
              fill="none"
            >
              <circle
                cx="7"
                cy="7"
                r="5"
                stroke="currentColor"
                strokeWidth="1.5"
              />
              <path
                d="M11 11l3 3"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
              />
            </svg>
            <input
              type="text"
              placeholder="Filter by operation…"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              className="h-8 w-72 rounded-md border border-border bg-surface pl-9 pr-3 text-sm text-text-primary placeholder-text-muted transition-colors focus:border-border-focus focus:outline-none"
            />
          </div>
          <button
            onClick={() => refetch()}
            disabled={isLoading}
            className="flex h-8 items-center gap-1.5 rounded-md border border-border bg-surface px-3 text-xs font-medium text-text-secondary transition-colors hover:bg-elevated hover:text-text-primary disabled:opacity-50"
          >
            <svg
              className={`h-3 w-3 ${isLoading ? "animate-spin" : ""}`}
              viewBox="0 0 16 16"
              fill="none"
            >
              <path
                d="M14 8A6 6 0 1 1 8 2"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
              />
            </svg>
            Refresh
          </button>
        </div>
      </div>

      <div className="flex-1 overflow-y-auto">
        {(error || moreError) && (
          <div className="mx-6 mt-4 rounded-md border border-error/30 bg-error-dim/20 px-4 py-3 text-sm text-error">
            {(error ? (error instanceof Error ? error.message : String(error)) : null) || moreError}
          </div>
        )}

        {!isLoading && allTraces.length === 0 && !error && !moreError && (
          <div className="flex flex-col items-center justify-center py-24 text-text-muted">
            <svg
              className="mb-3 h-10 w-10 opacity-30"
              viewBox="0 0 16 16"
              fill="none"
            >
              <path
                d="M2 3h4M8 3h6M2 8h6M10 8h4M2 13h3M7 13h7"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
              />
            </svg>
            <p className="text-sm">No traces found</p>
          </div>
        )}

        <table className="w-full">
          {(isLoading && allTraces.length === 0) && (
            <tbody>
              {Array.from({ length: 6 }, (_, i) => (
                <tr key={`skeleton-${i}`} className="border-b border-border-subtle">
                  <td colSpan={6} className="px-6 py-3">
                    <div className="h-4 animate-pulse rounded bg-surface/50" style={{ width: "70%" }} />
                  </td>
                </tr>
              ))}
            </tbody>
          )}
          <thead>
            <tr className="border-b border-border text-xs uppercase tracking-wider text-text-muted">
              <th className="px-6 py-2.5 text-left font-semibold">
                Operation
              </th>
              <th className="px-4 py-2.5 text-left font-semibold">Service</th>
              <th className="px-4 py-2.5 text-right font-semibold">Spans</th>
              <th className="px-4 py-2.5 text-right font-semibold">
                <button onClick={() => setSortDesc((d) => !d)} className="inline-flex items-center gap-1 hover:text-text-primary transition-colors">
                  Duration
                  <span className="text-[10px]">{sortDesc ? "↓" : "↑"}</span>
                </button>
              </th>
              <th className="px-4 py-2.5 text-center font-semibold">Type</th>
              <th className="px-4 py-2.5 text-right font-semibold">Time</th>
            </tr>
          </thead>
          <AnimatePresence>
            <tbody>
              {allTraces.map((trace, i) => {
                const root = getRootSpan(trace);
                const duration = getTraceDuration(trace);
                const traceType = getTraceType(trace);
                return (
                  <motion.tr
                    key={trace.trace_id}
                    initial={{ opacity: 0, y: 8 }}
                    animate={{ opacity: 1, y: 0 }}
                    transition={{ delay: i * 0.02, duration: 0.2 }}
                    className="group border-b border-border-subtle transition-colors hover:bg-surface/50"
                  >
                    <td className="max-w-[300px] truncate px-6 py-3">
                      <Link
                        to={`/trace/${trace.trace_id}`}
                        className="text-sm font-medium text-text-primary transition-colors hover:text-accent"
                      >
                        {getProcessDisplayName(root?.process)}
                      </Link>
                    </td>
                    <td className="px-4 py-3">
                      <span className="inline-flex items-center rounded bg-accent-subtle px-2 py-0.5 font-mono text-xs text-accent-dim">
                        {getServiceName(trace)}
                      </span>
                    </td>
                    <td className="px-4 py-3 text-right font-mono text-sm text-text-secondary">
                      {trace.spans.length}
                    </td>
                    <td className="px-4 py-3 text-right font-mono text-sm text-text-secondary">
                      {formatDuration(duration)}
                    </td>
                    <td className="px-4 py-3 text-center">
                      <TypeBadge type={traceType} />
                    </td>
                    <td className="px-4 py-3 text-right text-xs text-text-muted">
                      {root ? formatRelativeTime(root.start_time) : "—"}
                    </td>
                  </motion.tr>
                );
              })}
            </tbody>
          </AnimatePresence>
        </table>

        {nextToken && (
          <div className="flex justify-center border-t border-border py-4">
            <button
              onClick={loadMore}
              disabled={isLoading || loadingMore}
              className="rounded-md border border-border bg-surface px-4 py-2 text-xs font-medium text-text-secondary transition-colors hover:bg-elevated hover:text-text-primary disabled:opacity-50"
            >
              {loadingMore ? "Loading…" : "Load more"}
            </button>
          </div>
        )}
      </div>
    </div>
  );
}
