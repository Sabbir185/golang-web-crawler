import { isRunning, targetCount } from "@/lib/job-status";
import type { Job } from "@/lib/types";

export function Progress({ job }: { job: Job }) {
  const target = targetCount(job);
  const percent = Math.min(100, Math.round((job.counts.done / target) * 100));
  return (
    <div className="mt-6">
      <p className="flex items-baseline gap-2">
        <span className="text-3xl font-semibold tabular-nums">{job.counts.done}</span>
        <span className="text-muted">of {target} items</span>
        {job.counts.failed > 0 && (
          <span className="ml-auto text-sm text-muted">Pages that could not be read: {job.counts.failed}</span>
        )}
      </p>
      {isRunning(job.status) && (
        <div
          role="progressbar"
          aria-label="Items collected"
          aria-valuemin={0}
          aria-valuemax={target}
          aria-valuenow={job.counts.done}
          className="mt-3 h-1.5 overflow-hidden rounded bg-line"
        >
          <div
            className="h-full bg-accent transition-[width] duration-500"
            style={{ width: `${percent}%` }}
          />
        </div>
      )}
    </div>
  );
}
