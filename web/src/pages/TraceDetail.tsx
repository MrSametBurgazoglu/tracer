import { useEffect, useState, useMemo, useCallback } from "react";
import { useParams, Link } from "react-router-dom";
import { fetchTrace } from "../api/client";
import type { Span } from "../types";
import {
  formatDuration,
  formatDurationShort,
  getProcessDisplayName,
} from "../utils/format";
import TypeBadge from "../components/TypeBadge";
import SpanDetail from "../components/SpanDetail";
import { motion, AnimatePresence } from "motion/react";

interface FlatSpan extends Span {
  depth: number;
  childCount: number;
}

function buildTree(spans: Span[]): FlatSpan[] {
  if (spans.length === 0) return [];

  const spanMap = new Map<string, Span>();
  for (const s of spans) spanMap.set(s.span_id, s);

  const childrenMap = new Map<string, FlatSpan[]>();
  const nodeMap = new Map<string, FlatSpan>();

  function getNode(id: string): FlatSpan {
    if (nodeMap.has(id)) return nodeMap.get(id)!;
    const s = spanMap.get(id)!;
    const node: FlatSpan = { ...s, depth: 0, childCount: 0 };
    nodeMap.set(id, node);
    return node;
  }

  const roots: FlatSpan[] = [];
  for (const s of spans) {
    const node = getNode(s.span_id);
    if (!s.parent_span_id || !spanMap.has(s.parent_span_id)) {
      roots.push(node);
    } else {
      const pid = s.parent_span_id;
      if (!childrenMap.has(pid)) childrenMap.set(pid, []);
      childrenMap.get(pid)!.push(node);
    }
  }

  for (const children of childrenMap.values()) {
    children.sort(
      (a, b) =>
        new Date(a.start_time).getTime() - new Date(b.start_time).getTime()
    );
  }
  roots.sort(
    (a, b) =>
      new Date(a.start_time).getTime() - new Date(b.start_time).getTime()
  );

  function computeMeta(node: FlatSpan, depth: number): number {
    node.depth = depth;
    const children = childrenMap.get(node.span_id) || [];
    let count = children.length;
    for (const c of children) count += computeMeta(c, depth + 1);
    node.childCount = count;
    return count;
  }

  for (const root of roots) computeMeta(root, 0);

  const result: FlatSpan[] = [];
  function walk(node: FlatSpan) {
    result.push(node);
    const children = childrenMap.get(node.span_id) || [];
    for (const c of children) walk(c);
  }
  for (const root of roots) walk(root);

  return result;
}

const SPAN_COLORS: Record<
  string,
  { color: string; bg: string; border: string; glow: string }
> = {
  database: {
    color: "#7bd0ff",
    bg: "rgba(123, 208, 255, 0.15)",
    border: "rgba(123, 208, 255, 0.4)",
    glow: "rgba(123, 208, 255, 0.15)",
  },
  "internal-service": {
    color: "#b9c8de",
    bg: "rgba(185, 200, 222, 0.15)",
    border: "rgba(185, 200, 222, 0.4)",
    glow: "rgba(185, 200, 222, 0.15)",
  },
  "external-service": {
    color: "#ffb2b7",
    bg: "rgba(255, 178, 183, 0.15)",
    border: "rgba(255, 178, 183, 0.4)",
    glow: "rgba(255, 178, 183, 0.15)",
  },
  middleware: {
    color: "#ffdadb",
    bg: "rgba(255, 218, 219, 0.15)",
    border: "rgba(255, 218, 219, 0.4)",
    glow: "rgba(255, 218, 219, 0.15)",
  },
  internal: {
    color: "#bec8d2",
    bg: "rgba(190, 200, 210, 0.15)",
    border: "rgba(190, 200, 210, 0.4)",
    glow: "rgba(190, 200, 210, 0.15)",
  },
};

const DEFAULT_COLOR = SPAN_COLORS.internal;

function getSpanColor(type: string) {
  return SPAN_COLORS[type] ?? DEFAULT_COLOR;
}

interface SpanRowProps {
  span: FlatSpan;
  index: number;
  totalSpans: number;
  flatSpans: FlatSpan[];
  timeRange: { start: number; end: number };
  totalDuration: number;
  ticks: number[];
  isSelected: boolean;
  isHovered: boolean;
  onSelect: (span: Span) => void;
  onHover: (spanId: string | null) => void;
}

function SpanRow({
  span,
  index,
  flatSpans,
  timeRange,
  totalDuration,
  ticks,
  isSelected,
  isHovered,
  onSelect,
  onHover,
}: SpanRowProps) {
  const colors = getSpanColor(span.type);

  const spanStart =
    new Date(span.start_time).getTime() - timeRange.start;
  let startPct = (spanStart / totalDuration) * 100;
  let widthPct = Math.max(
    (span.duration_ns / 1_000_000 / totalDuration) * 100,
    0.2
  );

  if (span.parent_span_id) {
    const parentIdx = flatSpans.findIndex(
      (s) => s.span_id === span.parent_span_id
    );
    if (parentIdx >= 0) {
      const parent = flatSpans[parentIdx];
      const parentStart =
        (new Date(parent.start_time).getTime() - timeRange.start) /
        totalDuration * 100;
      const parentEnd =
        parentStart +
        Math.max(
          (parent.duration_ns / 1_000_000 / totalDuration) * 100,
          0.2
        );
      if (startPct + widthPct > parentEnd) {
        widthPct = Math.max(parentEnd - startPct - 0.1, 0.2);
      }
    }
  }

  const rowConnectorTop = isSelected ? "-24px" : "-20px";
  const rowConnectorExtend = isSelected ? "-24px" : "-20px";
  const nextSpan = flatSpans[index + 1];
  const nextDepth = nextSpan?.depth ?? 0;

  return (
    <motion.div
      initial={{ opacity: 0, y: 4 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ delay: index * 0.012, duration: 0.2 }}
      className={`flex cursor-pointer transition-colors ${
        isSelected
          ? "h-12 bg-elevated border-y border-border/30 shadow-[0_0_20px_rgba(0,0,0,0.3)]"
          : isHovered
            ? "h-10 bg-panel/60"
            : "h-10"
      }`}
      onClick={() => onSelect(span)}
      onMouseEnter={() => onHover(span.span_id)}
      onMouseLeave={() => onHover(null)}
    >
      <div
        className="relative w-64 shrink-0 flex items-center"
        style={{ paddingLeft: `${span.depth * 24 + 12}px` }}
      >
        {span.depth > 0 &&
          Array.from({ length: span.depth }, (_, d) => {
            const left = d * 24 + 11;

            if (d === span.depth - 1) {
              const extendsBelow = nextDepth >= span.depth;
              return (
                <div key={`e-${d}`}>
                  <div
                    className="absolute w-px bg-border/40"
                    style={{
                      left: `${left}px`,
                      top: rowConnectorTop,
                      bottom: extendsBelow ? rowConnectorExtend : "50%",
                    }}
                  />
                  <div
                    className="absolute h-px bg-border/40"
                    style={{
                      left: `${left}px`,
                      top: "50%",
                      width: "16px",
                    }}
                  />
                </div>
              );
            }

            if (nextDepth > d) {
              return (
                <div
                  key={`c-${d}`}
                  className="absolute w-px bg-border/30"
                  style={{
                    left: `${left}px`,
                    top: rowConnectorTop,
                    bottom: rowConnectorExtend,
                  }}
                />
              );
            }
            return null;
          })}

        <span
          className="mr-2 h-2 w-2 shrink-0 rounded-full"
          style={{ backgroundColor: colors.color }}
        />

        <div className="min-w-0">
          <div className="truncate text-xs font-semibold text-text-primary leading-tight">
            {span.name || span.operation}
          </div>
          {span.name && span.name !== span.operation && (
            <div className="truncate text-[10px] text-text-muted leading-tight">
              {span.operation}
            </div>
          )}
        </div>
      </div>

      <div className="relative flex-1 h-full">
        {ticks.map((tick, ti) => {
          const pct = (tick / totalDuration) * 100;
          return (
            <div
              key={ti}
              className="absolute top-0 bottom-0 border-l border-dashed border-border/15"
              style={{ left: `${pct}%` }}
            />
          );
        })}

        <div
          className={`absolute rounded-sm top-1/2 -translate-y-1/2 ${
            isSelected ? "h-5" : "h-4"
          }`}
          style={{
            left: `${startPct}%`,
            width: `${widthPct}%`,
            backgroundColor: colors.bg,
            border: `1px solid ${colors.border}`,
            boxShadow: isSelected ? `0 0 10px ${colors.glow}` : "none",
          }}
        />

        {widthPct > 6 && (
          <span
            className="absolute top-1/2 -translate-y-1/2 whitespace-nowrap font-mono text-[10px] text-text-primary/60"
            style={{ left: `calc(${startPct}% + 6px)` }}
          >
            {formatDurationShort(span.duration_ns)}
          </span>
        )}
      </div>
    </motion.div>
  );
}

export default function TraceDetail() {
  const { traceId } = useParams<{ traceId: string }>();
  const [spans, setSpans] = useState<Span[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [selectedSpan, setSelectedSpan] = useState<Span | null>(null);
  const [hoveredSpan, setHoveredSpan] = useState<string | null>(null);

  const loadTrace = useCallback(async (signal?: AbortSignal) => {
    if (!traceId) return;
    setLoading(true);
    setError(null);
    setSelectedSpan(null);
    try {
      const res = await fetchTrace(traceId, signal);
      if (res.ErrorMsg) {
        setError(res.ErrorMsg);
        return;
      }
      setSpans(res.Data.spans);
    } catch (err) {
      if (err instanceof DOMException && err.name === "AbortError") return;
      setError(
        err instanceof Error ? err.message : "Failed to fetch trace"
      );
    } finally {
      setLoading(false);
    }
  }, [traceId]);

  useEffect(() => {
    const controller = new AbortController();
    loadTrace(controller.signal);
    return () => { controller.abort(); };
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

  const ticks = useMemo(() => {
    if (totalDuration <= 0) return [];
    const count = 5;
    return Array.from(
      { length: count + 1 },
      (_, i) => (i / count) * totalDuration
    );
  }, [totalDuration]);

  const rootSpan = spans.find(
    (s) => !s.parent_span_id || s.parent_span_id === ""
  );

  const handleSpanClick = useCallback((span: Span) => {
    setSelectedSpan((prev) =>
      prev?.span_id === span.span_id ? null : span
    );
  }, []);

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
            onClick={() => loadTrace()}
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
              <svg
                width="14"
                height="14"
                viewBox="0 0 14 14"
                fill="none"
              >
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
                {getProcessDisplayName(rootSpan?.process)}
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
              onClick={() => loadTrace()}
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

        <div className="flex-1 overflow-auto">
          {spans.length === 0 ? (
            <div className="flex h-full items-center justify-center text-text-muted">
              <p className="text-sm">No spans in this trace</p>
            </div>
          ) : (
            <div className="flex flex-col">
              <div className="sticky top-0 z-10 flex h-12 shrink-0 items-center border-b border-border-subtle bg-panel/50 backdrop-blur-sm">
                <div className="w-64 shrink-0 px-4 text-[10px] font-semibold uppercase tracking-wider text-text-muted">
                  Service &amp; Operation
                </div>
                <div className="relative flex-1 h-full">
                  {ticks.map((tick, i) => {
                    const pct = (tick / totalDuration) * 100;
                    return (
                      <div
                        key={i}
                        className="absolute top-0 bottom-0 border-l border-dashed border-border/20"
                        style={{ left: `${pct}%` }}
                      >
                        <span className="absolute top-2.5 left-1.5 font-mono text-[10px] text-text-muted/50">
                          {formatDurationShort(tick * 1_000_000)}
                        </span>
                      </div>
                    );
                  })}
                </div>
              </div>

              <AnimatePresence initial={true}>
                {flatSpans.map((span, i) => (
                  <SpanRow
                    key={span.span_id}
                    span={span}
                    index={i}
                    totalSpans={flatSpans.length}
                    flatSpans={flatSpans}
                    timeRange={timeRange}
                    totalDuration={totalDuration}
                    ticks={ticks}
                    isSelected={selectedSpan?.span_id === span.span_id}
                    isHovered={hoveredSpan === span.span_id}
                    onSelect={handleSpanClick}
                    onHover={setHoveredSpan}
                  />
                ))}
              </AnimatePresence>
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
