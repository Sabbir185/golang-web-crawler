import type { Job } from "./types";

export type HistoryEntry = {
  id: string;
  url: string;
  createdAt: string;
};

const STORAGE_KEY = "crawlify.jobs";
const MAX_ENTRIES = 12;
const EMPTY: HistoryEntry[] = [];

const listeners = new Set<() => void>();
let cachedText: string | null = null;
let cachedEntries = EMPTY;

export function readHistory(): HistoryEntry[] {
  const text = localStorage.getItem(STORAGE_KEY);
  if (text !== cachedText) {
    cachedText = text;
    cachedEntries = parseHistory(text);
  }
  return cachedEntries;
}

export const emptyHistory = () => EMPTY;

export function rememberJob(job: Job) {
  const entry = { id: job.id, url: job.reference_url, createdAt: job.created_at };
  const others = readHistory().filter((known) => known.id !== job.id);
  localStorage.setItem(STORAGE_KEY, JSON.stringify([entry, ...others].slice(0, MAX_ENTRIES)));
  listeners.forEach((notify) => notify());
}

export function watchHistory(onChange: () => void) {
  listeners.add(onChange);
  window.addEventListener("storage", onChange);
  return () => {
    listeners.delete(onChange);
    window.removeEventListener("storage", onChange);
  };
}

function parseHistory(text: string | null): HistoryEntry[] {
  try {
    const entries = JSON.parse(text ?? "[]");
    return Array.isArray(entries) ? entries : EMPTY;
  } catch {
    return EMPTY;
  }
}
