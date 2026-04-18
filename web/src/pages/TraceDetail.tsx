import { useEffect, useState, useMemo, useCallback } from "react";
import { useParams, Link } from "react-router-dom";
import { fetchTrace } from "../api/client";
import type { Span } from "../types";
import {
  formatDuration,
  formatDurationShort,
  formatDateTime,
} from "../utils/format";
import TypeBadge from "../components/TypeBadge";
import SpanDetail from "../components/SpanDetail";
import { motion, AnimatePresence } from "motion/react";

interface FlatSpan extends Span {
  depth: number;
  childCount: number;
}

function buildTree(spans: Span[]): FlatSpan[] {
  const spanMap = new Map<string, Span & { children: string[] }>();
  const roots: string[] = [];

  for (const s of spans) {
    spanMap.set(s.span_id, { ...s, children: [] });
  }

  for (const s of spans) {
    if (!s.parent_span_id || !spanMap.has(s.parent_span_id)) {
      roots.push(s.span_id);
    } else {
      spanMap.get(s.parent_span_id)!.children.push(s.span_id);
    }
  }

  const result: FlatSpan[] = [];

  function walk(id: string, depth: number) {
    const node = spanMap.get(id)!;
    const childCount = countDescendants(id, spanMap);
    result.push({ ...node, depth, childCount });
    for (const child of node.children) {
      walk(child, depth + 1);
    }
  }

  roots.sort((a, b) => {
    const sa = spanMap.get(a)!;
    const sb = spanMap.get(b)!;
    return new Date(sa.start_time).getTime() - new Date(sb.start_time).getTime();
  });

  for (const rootId of roots) {
    walk(rootId, 0);
  }

  return result;
}

function countDescendants(
  id: string,
  map: Map<string, Span & { children: string[] }>
): number {
  const node = map.get(id);
  if (!node) return 0;
  let count = node.children.length;
  for (const c of node.children) {
    count += countDescendants(c, map);
  }
  return count;
}

const TYPE_BAR_COLORS: Record<string, { normal: string; hover: string }> = {
  internal: { normal: "bg-text-muted/50", hover: "bg-text-muted" },
  database: { normal: "bg-info/60", hover: "bg-info" },
  "internal-service": { normal: "bg-success/60", hover: "bg-success" },
  middleware: { normal: "bg-warning/60", hover: "bg-warning" },
  "external-service": { normal: "bg-external/60", hover: "bg-external" },
};

function getBarColor(type: string, isHovered: boolean, isSelected: boolean): string {
  if (isSelected) return "bg-accent";
  const colors = TYPE_BAR_COLORS[type] ?? TYPE_BAR_COLORS.internal;
  return isHovered ? colors.hover : colors.normal;
}

export default function TraceDetail() {
  const { traceId } = useParams<{ traceId: string }>();
  const [spans, setSpans] = useState<Span[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [selectedSpan, setSelectedSpan] = useState<Span | null>(null);
  const [hoveredSpan, setHoveredSpan] = useState<string | null>(null);

  const loadTrace = useCallback(async () => {
    if (!traceId) return;
    setLoading(true);
    setError(null);
    setSelectedSpan(null);
    try {
      const res = await fetchTrace(traceId);
      if (res.ErrorMsg) {
        setError(res.ErrorMsg);
        return;
      }
      setSpans(res.Data.spans);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Failed to fetch trace"
      );
    } finally {
      setLoading(false);
    }
  }, [traceId]);

  useEffect(() => {
    loadTrace();
  }, [loadTrace]);

  const flatSpans = useMemo(() => buildTree(spans), [spans]);

  const timeRange = useMemo(() => {
    if (spans.length === 0) return { start: 0, end: 1 };
    const times = spans.map((s) => new Date(s.start_time).getTime());
    const endTimes = spans.map(
      (s) => new Date(s.start_time).getTime() + s.duration_ns / 1_000_000
    );
    const start = Math.min(...times);
    const end = Math.max(...endTimes);
    return { start, end: Math.max(end, start + 1) };
  }, [spans]);

  const totalDuration = timeRange.end - timeRange.start;

  const rootSpan = spans.find(
    (s) => !s.parent_span_id || s.parent_span_id === ""
  );

  const tickCount = 6;
  const ticks = Array.from({ length: tickCount + 1 }, (_, i) => {
    const pct = (i / tickCount) * 100;
    const ms = (i / tickCount) * totalDuration;
    return { pct, label: formatDurationShort(ms * 1_000_000) };
  });

  const handleSpanClick = useCallback(
    (span: Span) => {
      setSelectedSpan((prev) =>
        prev?.span_id === span.span_id ? null : span
      );
    },
    []
  );

  if (loading) {
    return (
      <div className="flex h-full items-center justify-center">
        <div className="flex flex-col items-center gap-3">
          <svg
            className="h-6 w-6 animate-spin text-accent"
            viewBox="0 0 24 24"
            fill="none"
          >
            <circle
              cx="12"
              cy="12"
              r="10"
              stroke="currentColor"
              strokeWidth="2"
              strokeDasharray="32"
              strokeLinecap="round"
            />
          </svg>
          <span className="text-sm text-text-muted">Loading trace…</span>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="flex h-full items-center justify-center p-8">
        <div className="max-w-md rounded-lg border border-error/30 bg-error-dim/20 p-6 text-center">
          <p className="mb-4 text-sm text-error">{error}</p>
          <button
            onClick={loadTrace}
            className="rounded-md border border-border bg-surface px-4 py-2 text-sm text-text-secondary hover:bg-elevated"
          >
            Retry
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="flex h-full">
      <div className="flex min-w-0 flex-1 flex-col">
        <div className="flex items-center justify-between border-b border-border bg-deep px-6 py-3">
          <div className="flex items-center gap-3">
            <Link
              to="/"
              className="flex h-7 w-7 items-center justify-center rounded-md border border-border text-text-muted transition-colors hover:bg-surface hover:text-text-primary"
            >
              <svg width="14" height="14" viewBox="0 0 14 14" fill="none">
                <path
                  d="M9 3L5 7l4 4"
                  stroke="currentColor"
                  strokeWidth="1.5"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                />
              </svg>
            </Link>
            <div>
              <h1 className="text-base font-semibold text-text-primary">
                {rootSpan?.operation ?? "Trace"}
              </h1>
              <p className="font-mono text-xs text-text-muted">
                {traceId}
              </p>
            </div>
          </div>
          <div className="flex items-center gap-4">
            <div className="text-right">
              <div className="text-xs text-text-muted">Duration</div>
              <div className="font-mono text-sm text-text-primary">
                {rootSpan ? formatDuration(rootSpan.duration_ns) : "—"}
              </div>
            </div>
            <div className="text-right">
              <div className="text-xs text-text-muted">Spans</div>
              <div className="font-mono text-sm text-text-primary">
                {spans.length}
              </div>
            </div>
            <div>
              <TypeBadge type={rootSpan?.type ?? "internal"} />
            </div>
            <button
              onClick={loadTrace}
              className="flex h-7 w-7 items-center justify-center rounded-md border border-border text-text-muted transition-colors hover:bg-surface hover:text-text-primary"
            >
              <svg
                className="h-3.5 w-3.5"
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
            </button>
          </div>
        </div>

        <div className="flex-1 overflow-y-auto">
          {spans.length === 0 ? (
            <div className="flex h-full items-center justify-center text-text-muted">
              <p className="text-sm">No spans in this trace</p>
            </div>
          ) : (
            <div className="min-w-[800px]">
              <div className="sticky top-0 z-10 flex border-b border-border bg-deep/95 backdrop-blur-sm">
                <div className="w-[340px] shrink-0 px-6 py-2 text-xs font-semibold uppercase tracking-wider text-text-muted">
                  Operation
                </div>
                <div className="relative flex-1 px-2 py-2">
                  {ticks.map((tick, i) => (
                    <div
                      key={i}
                      className="absolute top-0 bottom-0 border-l border-border-subtle"
                      style={{ left: `${tick.pct}%` }}
                    >
                      <span className="absolute -top-0 left-1 font-mono text-[10px] text-text-muted">
                        {tick.label}
                      </span>
                    </div>
                  ))}
                </div>
              </div>

              <AnimatePresence>
                {flatSpans.map((span, i) => {
                  const spanStart =
                    new Date(span.start_time).getTime() - timeRange.start;
                  const spanWidth =
                    span.duration_ns / 1_000_000 / totalDuration * 100;
                  const leftPct = (spanStart / totalDuration) * 100;
                  const isHovered = hoveredSpan === span.span_id;
                  const isSelected = selectedSpan?.span_id === span.span_id;

                  return (
                    <motion.div
                      key={span.span_id}
                      initial={{ opacity: 0 }}
                      animate={{ opacity: 1 }}
                      transition={{ delay: i * 0.015, duration: 0.15 }}
                      className={`flex cursor-pointer border-b border-border-subtle transition-colors ${
                        isSelected
                          ? "bg-accent-glow"
                          : isHovered
                            ? "bg-surface/40"
                            : ""
                      }`}
                      onMouseEnter={() => setHoveredSpan(span.span_id)}
                      onMouseLeave={() => setHoveredSpan(null)}
                      onClick={() => handleSpanClick(span)}
                    >
                      <div className="flex w-[340px] shrink-0 items-center px-6 py-1.5">
                        <div
                          style={{
                            paddingLeft: `${span.depth * 16}px`,
                          }}
                        >
                          <div className="flex items-center gap-1.5">
                            {span.depth > 0 && (
                              <span className="text-text-muted/40">
                                {"└"}
                              </span>
                            )}
                            <span
                              className={`max-w-[240px] truncate text-sm ${
                                isSelected
                                  ? "font-medium text-accent"
                                  : "text-text-primary"
                              }`}
                            >
                              {span.operation}
                            </span>
                          </div>
                        </div>
                      </div>

                      <div className="relative flex-1 py-1.5">
                        {ticks.map((tick, ti) => (
                          <div
                            key={ti}
                            className="absolute top-0 bottom-0 border-l border-border-subtle/40"
                            style={{ left: `${tick.pct}%` }}
                          />
                        ))}

                        <div
                          className="absolute top-1/2 h-5 -translate-y-1/2 rounded-sm transition-all duration-100"
                          style={{
                            left: `${leftPct}%`,
                            width: `${Math.max(spanWidth, 1.5)}%`,
                          }}
                        >
                          <div
                            className={`h-full rounded-sm ${getBarColor(
                              span.type,
                              isHovered,
                              isSelected
                            )} ${
                              isSelected
                                ? "shadow-[0_0_8px_rgba(0,212,255,0.4)]"
                                : ""
                            }`}
                          />

                          {spanWidth > 8 && (
                            <span className="absolute top-1/2 right-1 -translate-y-1/2 whitespace-nowrap font-mono text-[10px] text-text-inverse/80">
                              {formatDurationShort(span.duration_ns)}
                            </span>
                          )}
                        </div>

                        {spanWidth <= 8 && (
                          <span
                            className="absolute top-1/2 whitespace-nowrap -translate-y-1/2 font-mono text-[10px] text-text-muted"
                            style={{
                              left: `${leftPct + spanWidth + 0.5}%`,
                            }}
                          >
                            {formatDurationShort(span.duration_ns)}
                          </span>
                        )}
                      </div>
                    </motion.div>
                  );
                })}
              </AnimatePresence>

              {rootSpan && (
                <div className="border-t border-border bg-deep/50 px-6 py-2">
                  <div className="flex items-center gap-6 text-xs text-text-muted">
                    <span>
                      Started{" "}
                      <span className="text-text-secondary">
                        {formatDateTime(rootSpan.start_time)}
                      </span>
                    </span>
                    <span>
                      Root duration{" "}
                      <span className="font-mono text-text-secondary">
                        {formatDuration(rootSpan.duration_ns)}
                      </span>
                    </span>
                    <span>
                      {spans.length} span{spans.length !== 1 ? "s" : ""}
                    </span>
                  </div>
                </div>
              )}
            </div>
          )}
        </div>
      </div>

      {selectedSpan && (
        <SpanDetail
          span={selectedSpan}
          selected={true}
          onSelect={handleSpanClick}
        />
      )}
    </div>
  );
}
