import type { Span } from "../types";
import { formatDuration, formatTime, prettifyJson } from "../utils/format";
import TypeBadge from "./TypeBadge";
import { motion, AnimatePresence } from "motion/react";
import { useState } from "react";

interface Props {
  span: Span;
  selected: boolean;
  onSelect: (span: Span) => void;
}

type Tab = "tags" | "logs" | "extra";

export default function SpanDetail({ span, selected, onSelect }: Props) {
  const [activeTab, setActiveTab] = useState<Tab>("tags");

  const hasTags = Object.keys(span.tags).length > 0;
  const hasLogs = span.logs.length > 0;
  const hasExtra = !!span.extra;

  const tagsCount = Object.keys(span.tags).length;
  const logsCount = span.logs.length;

  const tabs: { key: Tab; label: string; count?: number; enabled: boolean }[] = [
    { key: "tags", label: "Tags", count: tagsCount, enabled: hasTags },
    { key: "logs", label: "Logs", count: logsCount, enabled: hasLogs },
    { key: "extra", label: "Extra", enabled: hasExtra },
  ];

  return (
    <AnimatePresence>
      {selected && (
        <motion.div
          initial={{ opacity: 0, x: 20 }}
          animate={{ opacity: 1, x: 0 }}
          exit={{ opacity: 0, x: 20 }}
          transition={{ duration: 0.2, ease: "easeOut" }}
          className="flex h-full w-[420px] shrink-0 flex-col border-l border-border bg-deep"
        >
          <div className="flex items-center justify-between border-b border-border px-4 py-3">
            <h3 className="truncate text-sm font-semibold text-text-primary">
              {span.name || span.operation}
            </h3>
            <button
              onClick={() => onSelect(span)}
              className="flex h-6 w-6 items-center justify-center rounded text-text-muted transition-colors hover:bg-surface hover:text-text-primary"
            >
              <svg width="14" height="14" viewBox="0 0 14 14" fill="none">
                <path
                  d="M4 4l6 6M10 4l-6 6"
                  stroke="currentColor"
                  strokeWidth="1.5"
                  strokeLinecap="round"
                />
              </svg>
            </button>
          </div>

          <div className="grid grid-cols-2 gap-3 border-b border-border px-4 py-3">
            <MetaField label="Span ID" value={span.span_id} mono />
            <MetaField label="Type" value={<TypeBadge type={span.type} />} />
            <MetaField label="Duration" value={formatDuration(span.duration_ns)} />
            <MetaField label="Start" value={formatTime(span.start_time)} />
          </div>

          <div className="flex gap-0 border-b border-border px-4">
            {tabs.map(
              (tab) =>
                tab.enabled && (
                  <button
                    key={tab.key}
                    onClick={() => setActiveTab(tab.key)}
                    className={`relative px-3 py-2.5 text-xs font-medium transition-colors ${
                      activeTab === tab.key
                        ? "text-accent"
                        : "text-text-muted hover:text-text-secondary"
                    }`}
                  >
                    <span>
                      {tab.label}
                      {tab.count !== undefined && (
                        <span className="ml-1.5 text-text-muted">
                          {tab.count}
                        </span>
                      )}
                    </span>
                    {activeTab === tab.key && (
                      <motion.div
                        layoutId="span-tab"
                        className="absolute right-0 bottom-0 left-0 h-px bg-accent"
                        transition={{
                          type: "spring",
                          stiffness: 350,
                          damping: 30,
                        }}
                      />
                    )}
                  </button>
                )
            )}
          </div>

          <div className="flex-1 overflow-y-auto p-4">
            {activeTab === "tags" && hasTags && (
              <div className="space-y-1.5">
                {Object.entries(span.tags).map(([k, v]) => (
                  <div
                    key={k}
                    className="flex items-baseline gap-2 rounded bg-surface/50 px-3 py-1.5"
                  >
                    <span className="shrink-0 font-mono text-xs text-accent-dim">
                      {k}
                    </span>
                    <span className="truncate font-mono text-xs text-text-primary">
                      {v}
                    </span>
                  </div>
                ))}
              </div>
            )}

            {activeTab === "logs" && hasLogs && (
              <div className="space-y-2">
                {span.logs.map((log, i) => (
                  <div
                    key={i}
                    className="rounded border border-border bg-surface/30 px-3 py-2"
                  >
                    <div className="mb-1 text-xs text-text-muted">
                      {formatTime(log.timestamp)}
                    </div>
                    <div className="text-sm text-text-primary">
                      {log.message}
                    </div>
                    {Object.keys(log.fields).length > 0 && (
                      <div className="mt-1.5 space-y-0.5">
                        {Object.entries(log.fields).map(([k, v]) => (
                          <div
                            key={k}
                            className="flex items-baseline gap-2 text-xs"
                          >
                            <span className="font-mono text-text-muted">
                              {k}
                            </span>
                            <span className="font-mono text-text-secondary">
                              {v}
                            </span>
                          </div>
                        ))}
                      </div>
                    )}
                  </div>
                ))}
              </div>
            )}

            {activeTab === "extra" && hasExtra && (
              <pre className="overflow-x-auto whitespace-pre-wrap rounded border border-border bg-surface/30 p-3 font-mono text-xs leading-relaxed text-text-secondary">
                {prettifyJson(span.extra)}
              </pre>
            )}
          </div>
        </motion.div>
      )}
    </AnimatePresence>
  );
}

function MetaField({
  label,
  value,
  mono,
}: {
  label: string;
  value: React.ReactNode;
  mono?: boolean;
}) {
  return (
    <div>
      <div className="mb-0.5 text-[10px] font-semibold uppercase tracking-wider text-text-muted">
        {label}
      </div>
      <div
        className={`text-sm text-text-primary ${mono ? "font-mono" : ""}`}
      >
        {value}
      </div>
    </div>
  );
}
