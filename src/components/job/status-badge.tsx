import { statusView } from "@/lib/job-status";
import type { Job } from "@/lib/types";

const tones = {
  active: "bg-accent-soft text-accent-dark",
  ok: "bg-ok-soft text-ok",
  warn: "bg-warn-soft text-warn",
  danger: "bg-danger-soft text-danger",
  neutral: "bg-panel text-body",
};

export function StatusBadge({ job }: { job: Job }) {
  const { label, tone } = statusView(job);
  return (
    <span className={`inline-block rounded px-2 py-0.5 text-sm font-medium ${tones[tone]}`}>
      {label}
    </span>
  );
}
