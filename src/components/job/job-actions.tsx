"use client";

import { Download } from "lucide-react";
import { useState } from "react";
import { Button, buttonStyles } from "@/components/ui/button";
import { FieldError } from "@/components/ui/field";
import { cancelJob, errorMessage, exportUrl } from "@/lib/api";
import { canDownload, isRunning } from "@/lib/job-status";
import type { Job } from "@/lib/types";

type JobActionsProps = {
  job: Job;
  onChange: (job: Job) => void;
};

export function JobActions({ job, onChange }: JobActionsProps) {
  const [cancelling, setCancelling] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);

  async function cancel() {
    setCancelling(true);
    setFailure(null);
    try {
      onChange(await cancelJob(job.id));
    } catch (error) {
      setFailure(errorMessage(error));
      setCancelling(false);
    }
  }

  return (
    <div>
      <div className="flex flex-wrap gap-2">
        {canDownload(job) && (
          <>
            <a href={exportUrl(job.id, "xlsx")} className={buttonStyles("primary")}>
              <Download aria-hidden className="size-4" />
              Download Excel
            </a>
            <a href={exportUrl(job.id, "json")} className={buttonStyles("quiet")}>
              Download JSON
            </a>
          </>
        )}
        {isRunning(job.status) && (
          <Button variant="quiet" onClick={cancel} disabled={cancelling}>
            {cancelling ? "Cancelling…" : "Cancel"}
          </Button>
        )}
      </div>
      {failure && <FieldError>{failure}</FieldError>}
    </div>
  );
}
