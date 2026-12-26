import { useEffect, useState } from "react";
import { ApiError, errorMessage, getJob } from "@/lib/api";
import { isRunning } from "@/lib/job-status";
import type { Job } from "@/lib/types";

const POLL_INTERVAL = 3000;

export function useJob(id: string) {
  const [job, setJob] = useState<Job | null>(null);
  const [error, setError] = useState<string | null>(null);
  const waiting = job !== null && !isRunning(job.status);

  useEffect(() => {
    if (waiting) {
      return;
    }
    let active = true;
    let timer: ReturnType<typeof setTimeout>;

    async function load() {
      let expired = false;
      try {
        const latest = await getJob(id);
        if (active) {
          setJob(latest);
          setError(null);
        }
      } catch (cause) {
        expired = cause instanceof ApiError && cause.code === "not_found";
        if (active) {
          setError(errorMessage(cause));
        }
      }
      if (active && !expired) {
        timer = setTimeout(load, POLL_INTERVAL);
      }
    }

    load();
    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [id, waiting]);

  return { job, error, setJob };
}
