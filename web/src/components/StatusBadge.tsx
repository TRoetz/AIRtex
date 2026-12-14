export function StatusBadge({
  status,
  paused,
}: {
  status: string;
  paused?: boolean;
}) {
  const cls =
    status === "done"
      ? "badge badge-ok"
      : status === "failed" || status === "timeout"
        ? "badge badge-err"
        : paused
          ? "badge badge-warn"
          : "badge badge-run";
  const label = paused && status !== "done" ? "paused" : status;
  return <span className={cls}>{label}</span>;
}