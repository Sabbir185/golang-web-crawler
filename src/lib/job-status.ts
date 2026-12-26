import type { Job, JobStatus } from "./types";

type Tone = "active" | "ok" | "warn" | "danger" | "neutral";

type StatusView = {
  label: string;
  detail: string;
  tone: Tone;
};

const views: Record<JobStatus, StatusView> = {
  queued: { label: "Waiting", detail: "The crawl starts as soon as a worker is free.", tone: "active" },
  probing: { label: "Finding items", detail: "Opening the page and looking for its items.", tone: "active" },
  crawling: { label: "Collecting", detail: "You can close this page. The crawl keeps going.", tone: "active" },
  completed: { label: "Done", detail: "", tone: "ok" },
  partial: { label: "Done, some items missing", detail: "", tone: "warn" },
  failed: { label: "Could not finish", detail: "", tone: "danger" },
  cancelled: { label: "Cancelled", detail: "", tone: "neutral" },
};

export function statusView(job: Job): StatusView {
  const view = views[job.status];
  if (job.status === "probing" && job.block_reason) {
    return { ...view, label: "Trying another source", detail: "" };
  }
  if (job.status === "failed" && job.blocked) {
    return { ...view, label: "Blocked by the site", tone: "warn" };
  }
  return { ...view, detail: job.message || view.detail };
}

export const isRunning = (status: JobStatus) => ["queued", "probing", "crawling"].includes(status);

export const canDownload = (job: Job) => job.counts.done > 0 && !isRunning(job.status) && job.status !== "failed";

export const targetCount = (job: Job) =>
  job.counts.found > 0 ? Math.min(job.item_limit, job.counts.found) : job.item_limit;
