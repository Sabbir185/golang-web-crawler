"use client";

import { useMemo, useState } from "react";
import { useRecords } from "@/hooks/use-records";
import { isRunning, targetCount } from "@/lib/job-status";
import { fieldLabel, ITEMS_TABLE, toTables } from "@/lib/results";
import type { Job } from "@/lib/types";
import { ItemPanel } from "./item-panel";
import { ResultsTable } from "./results-table";

const MAX_WAITING_ROWS = 4;

export function Results({ job }: { job: Job }) {
  const records = useRecords(job);
  const tables = useMemo(() => toTables(records), [records]);
  const [selected, setSelected] = useState(ITEMS_TABLE);
  const [opened, setOpened] = useState<number | null>(null);
  const table = tables.find(({ name }) => name === selected) ?? tables[0];
  const waiting = isRunning(job.status) ? Math.min(MAX_WAITING_ROWS, targetCount(job) - job.counts.done) : 0;

  if (records.length === 0 && waiting <= 0) {
    return null;
  }
  return (
    <section aria-label="Results" className="mt-6 overflow-hidden rounded-md border border-line">
      {tables.length > 1 && (
        <div role="group" aria-label="Tables" className="flex gap-1 overflow-x-auto border-b border-line px-2 pt-2">
          {tables.map(({ name, rows }) => (
            <button
              key={name}
              type="button"
              aria-pressed={name === table.name}
              onClick={() => setSelected(name)}
              className="-mb-px min-h-11 whitespace-nowrap border-b-2 border-transparent px-3 text-body hover:text-ink aria-pressed:border-accent aria-pressed:font-medium aria-pressed:text-ink"
            >
              {fieldLabel(name)} <span className="text-muted tabular-nums">{rows.length}</span>
            </button>
          ))}
        </div>
      )}
      <ResultsTable table={table} waitingRows={table.name === ITEMS_TABLE ? waiting : 0} onOpen={setOpened} />
      {job.counts.done > records.length && records.length > 0 && !isRunning(job.status) && (
        <p className="border-t border-line px-4 py-3 text-sm text-muted">
          Showing the first {records.length} items. The file has all {job.counts.done}.
        </p>
      )}
      {opened !== null && records[opened] && <ItemPanel record={records[opened]} onClose={() => setOpened(null)} />}
    </section>
  );
}
