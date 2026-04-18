const TYPE_STYLES: Record<string, string> = {
  internal: "bg-surface text-text-muted ring-1 ring-border",
  database: "bg-info-dim/60 text-info ring-1 ring-info/20",
  "internal-service": "bg-success-dim/60 text-success ring-1 ring-success/20",
  middleware: "bg-warning-dim/60 text-warning ring-1 ring-warning/20",
  "external-service": "bg-external-dim/60 text-external ring-1 ring-external/20",
};

const TYPE_DOTS: Record<string, string> = {
  internal: "bg-text-muted",
  database: "bg-info",
  "internal-service": "bg-success",
  middleware: "bg-warning",
  "external-service": "bg-external",
};

const FALLBACK = "bg-surface text-text-muted ring-1 ring-border";
const FALLBACK_DOT = "bg-text-muted";

export default function TypeBadge({ type }: { type: string }) {
  const style = TYPE_STYLES[type] ?? FALLBACK;
  const dot = TYPE_DOTS[type] ?? FALLBACK_DOT;

  return (
    <span
      className={`inline-flex items-center rounded-sm px-1.5 py-0.5 text-xs font-semibold tracking-wide ${style}`}
    >
      <span className={`mr-1.5 inline-block h-1.5 w-1.5 rounded-full ${dot}`} />
      {type}
    </span>
  );
}
