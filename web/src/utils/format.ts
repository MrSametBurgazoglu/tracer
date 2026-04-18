/**
 * Format nanoseconds into a human-readable string.
 * 70000000 → "70ms"
 * 2000000  → "2ms"
 * 500000   → "500µs"
 * 1500     → "1.5µs"
 * 500      → "500ns"
 */
export function formatDuration(ns: number): string {
  if (ns < 1_000) return `${ns}ns`;
  if (ns < 1_000_000) {
    const us = ns / 1_000;
    return us % 1 === 0 ? `${us}µs` : `${us.toFixed(1)}µs`;
  }
  if (ns < 1_000_000_000) {
    const ms = ns / 1_000_000;
    return ms % 1 === 0 ? `${ms}ms` : `${ms.toFixed(1)}ms`;
  }
  const s = ns / 1_000_000_000;
  return s % 1 === 0 ? `${s}s` : `${s.toFixed(2)}s`;
}

/**
 * Format nanoseconds into a short duration for tight UI spaces.
 */
export function formatDurationShort(ns: number): string {
  if (ns < 1_000) return `${ns}ns`;
  if (ns < 1_000_000) return `${(ns / 1_000).toFixed(0)}µs`;
  if (ns < 1_000_000_000) return `${(ns / 1_000_000).toFixed(0)}ms`;
  return `${(ns / 1_000_000_000).toFixed(1)}s`;
}

/**
 * Format an ISO timestamp into a local time string.
 * "2026-04-18T09:55:00Z" → "09:55:00"
 */
export function formatTime(iso: string): string {
  const d = new Date(iso);
  const h = String(d.getHours()).padStart(2, "0");
  const m = String(d.getMinutes()).padStart(2, "0");
  const s = String(d.getSeconds()).padStart(2, "0");
  const ms = String(d.getMilliseconds()).padStart(3, "0");
  return `${h}:${m}:${s}.${ms}`;
}

/**
 * Format an ISO timestamp into a full datetime string.
 * "2026-04-18T09:55:00Z" → "Apr 18, 09:55:00"
 */
export function formatDateTime(iso: string): string {
  const d = new Date(iso);
  const month = d.toLocaleString(undefined, { month: "short" });
  const day = d.getDate();
  const time = formatTime(iso);
  return `${month} ${day}, ${time}`;
}

/**
 * Format a relative time string ("2 minutes ago").
 */
export function formatRelativeTime(iso: string): string {
  const now = Date.now();
  const then = new Date(iso).getTime();
  const diff = now - then;

  if (diff < 0) return "just now";
  if (diff < 60_000) return "just now";
  if (diff < 3_600_000) {
    const mins = Math.floor(diff / 60_000);
    return `${mins}m ago`;
  }
  if (diff < 86_400_000) {
    const hrs = Math.floor(diff / 3_600_000);
    return `${hrs}h ago`;
  }
  const days = Math.floor(diff / 86_400_000);
  return `${days}d ago`;
}

export function getProcessDisplayName(process?: { name?: string; service_name: string }): string {
  if (!process) return "—";
  return process.name || process.service_name || "—";
}

/**
 * Prettify a JSON string.
 */
export function prettifyJson(raw: string): string {
  if (!raw) return "";
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    return raw;
  }
}
