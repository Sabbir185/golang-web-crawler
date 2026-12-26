"use client";

import { Results } from "@/components/results/results";
import { ButtonLink } from "@/components/ui/button";
import { useJob } from "@/hooks/use-job";
import { useVisit } from "@/hooks/use-visit";
import { hostOf } from "@/lib/address";
import { isRunning, statusView } from "@/lib/job-status";
import { fieldLabel } from "@/lib/results";
import { BlockNotice } from "./block-notice";
import { FailurePanel } from "./failure-panel";
import { JobActions } from "./job-actions";
import { Progress } from "./progress";
import { StatusBadge } from "./status-badge";

export function JobView({ id }: { id: string }) {
  const { job, error, setJob } = useJob(id);
  const visit = useVisit();

  if (!job) {
    return (
      <div className="max-w-xl px-4 py-10 sm:px-8 lg:px-12" aria-live="polite">
        <h1 className="text-2xl font-semibold">
          {error ? "This crawl could not be opened" : "Opening your crawl…"}
        </h1>
        {error && (
          <>
            <p className="mb-8 mt-3 text-body">{error}</p>
            <ButtonLink href="/">Start a new crawl</ButtonLink>
          </>
        )}
      </div>
    );
  }

  const { detail } = statusView(job);
  const failed = job.status === "failed";
  const stoppedByBlock = job.status === "partial" && job.blocked;
  return (
    <div className="px-4 py-8 sm:px-8 lg:px-12 lg:py-10">
      <div className="flex flex-wrap items-start justify-between gap-6">
        <div className="min-w-0" aria-live="polite">
          <StatusBadge job={job} />
          <h1 className="mt-2 break-words text-2xl font-semibold">
            {hostOf(job.reference_url)}
          </h1>
          <a
            href={job.reference_url}
            target="_blank"
            rel="noopener noreferrer"
            className="mt-1 block max-w-2xl truncate text-body underline-offset-4 hover:underline"
          >
            {job.reference_url}
          </a>
        </div>
        <JobActions job={job} onChange={setJob} />
      </div>
      {error && (
        <p role="alert" className="mt-4 text-sm text-danger">
          {error}
        </p>
      )}

      {failed ? (
        <FailurePanel key={visit} job={job} />
      ) : (
        <>
          <Progress job={job} />
          {detail && !stoppedByBlock && <p className="mt-3 text-body">{detail}</p>}
          <BlockNotice key={visit} job={job} />
          {job.absent_fields.length > 0 && !isRunning(job.status) && (
            <p className="mt-6 text-body">
              <span className="font-medium text-ink">Not on these pages:</span>{" "}
              {job.absent_fields.map(fieldLabel).join(", ")}
            </p>
          )}
          <Results job={job} />
        </>
      )}
    </div>
  );
}
