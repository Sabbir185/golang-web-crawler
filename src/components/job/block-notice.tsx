import { ArrowRightLeft, ShieldAlert } from "lucide-react";
import { hostOf } from "@/lib/address";
import { isRunning } from "@/lib/job-status";
import type { Job } from "@/lib/types";
import { AlternativeForm } from "./alternative-form";

export function BlockNotice({ job }: { job: Job }) {
  if (!job.block_reason) {
    return null;
  }
  const switched = job.source?.alternative ?? false;
  const stoppedEarly = !switched && !isRunning(job.status);
  const Icon = switched ? ArrowRightLeft : ShieldAlert;
  return (
    <section role="status" className="mt-6 flex items-start gap-3 rounded-md border border-warn/25 bg-warn-soft p-4">
      <Icon aria-hidden className="mt-0.5 size-5 shrink-0 text-warn" />
      <div className="min-w-0 flex-1">
        <h2 className="font-medium">
          {hostOf(job.reference_url)} {job.blocked ? "blocks automated access" : "could not be used"}
        </h2>
        <p className="mt-1 text-body">{job.block_reason}.</p>
        {switched && job.source && (
          <p className="mt-1 text-body">
            Using another source instead:{" "}
            <a
              href={job.source.url}
              target="_blank"
              rel="noopener noreferrer"
              className="font-medium text-ink underline underline-offset-4"
            >
              {job.source.name}
            </a>
          </p>
        )}
        {!switched && isRunning(job.status) && <p className="mt-1 text-body">Checking for another source…</p>}
        {stoppedEarly && (
          <>
            <p className="mt-1 text-body">The items collected before the block are saved below.</p>
            <AlternativeForm job={job} />
          </>
        )}
      </div>
    </section>
  );
}
