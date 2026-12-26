import { useEffect, useState } from "react";
import { getRecords } from "@/lib/api";
import type { Job, JobRecord } from "@/lib/types";

const PREVIEW_SIZE = 50;

export function useRecords(job: Job): JobRecord[] {
  const [records, setRecords] = useState<JobRecord[]>([]);
  const available = Math.min(job.counts.done, PREVIEW_SIZE);

  useEffect(() => {
    if (available === 0) {
      return;
    }
    let active = true;
    getRecords(job.id)
      .then((latest) => active && setRecords(latest))
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, [job.id, available]);

  return records;
}
