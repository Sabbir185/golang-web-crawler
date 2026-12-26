export type ExportFormat = "xlsx" | "json";

export type JobStatus = "queued" | "probing" | "crawling" | "completed" | "partial" | "failed" | "cancelled";

export type JsonValue = string | number | boolean | null | JsonValue[] | JsonObject;
export type JsonObject = { [key: string]: JsonValue };

export type Limits = {
  max_items: number;
  default_items: number;
  max_jobs_per_day: number;
  retention_days: number;
  saved_domains: string[];
};

export type JobRequest = {
  reference_url: string;
  alternative_url?: string;
  allow_alternative?: boolean;
  shape?: JsonObject;
  item_limit?: number;
};

export type JobSource = {
  name: string;
  url: string;
  alternative: boolean;
};

export type Job = {
  id: string;
  reference_url: string;
  alternative_url: string;
  allow_alternative: boolean;
  shape: JsonObject;
  auto_shape: boolean;
  item_limit: number;
  status: JobStatus;
  source: JobSource | null;
  blocked: boolean;
  block_reason: string;
  message: string;
  counts: { found: number; done: number; failed: number };
  absent_fields: string[];
  created_at: string;
  finished_at: string | null;
};

export type JobRecord = {
  url: string;
  fetched_at: string | null;
  data: JsonObject;
};
