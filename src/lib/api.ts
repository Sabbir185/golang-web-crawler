import type { ExportFormat, Job, JobRecord, JobRequest, Limits } from "./types";

const API_URL = `${process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080"}/api/v1`;

type Envelope<T> = {
  code: string;
  message: string;
  data?: T;
  error?: Record<string, string>;
};

export class ApiError extends Error {
  constructor(
    message: string,
    readonly code: string,
    readonly fields: Record<string, string> = {},
  ) {
    super(message);
  }
}

async function request<T>(path: string, method = "GET", body?: unknown): Promise<T> {
  let response: Response;
  try {
    response = await fetch(`${API_URL}${path}`, {
      method,
      headers: body === undefined ? undefined : { "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new ApiError("The server could not be reached. Check your connection and try again.", "network");
  }
  const envelope = (await response.json().catch(() => null)) as Envelope<T> | null;
  if (!response.ok || !envelope) {
    throw new ApiError(
      envelope?.message ?? "The server sent an unexpected answer. Try again in a moment.",
      envelope?.code ?? "unknown",
      envelope?.error,
    );
  }
  return envelope.data as T;
}

export const getLimits = () => request<Limits>("/limits");
export const createJob = (job: JobRequest) => request<Job>("/jobs", "POST", job);
export const getJob = (id: string) => request<Job>(`/jobs/${id}`);
export const getRecords = (id: string) => request<JobRecord[]>(`/jobs/${id}/records`);
export const cancelJob = (id: string) => request<Job>(`/jobs/${id}/cancel`, "POST");
export const exportUrl = (id: string, format: ExportFormat) => `${API_URL}/jobs/${id}/export?format=${format}`;

export function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : "Something went wrong. Try again.";
}
