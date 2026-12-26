import { fieldLabel, type ResultTable } from "@/lib/results";
import { CellValue } from "./cell-value";

type ResultsTableProps = {
  table: ResultTable;
  waitingRows: number;
  onOpen: (item: number) => void;
};

export function ResultsTable({ table, waitingRows, onOpen }: ResultsTableProps) {
  const numeric = (column: string) =>
    table.rows.every(({ values }) => !(column in values) || typeof values[column] === "number");
  return (
    <div className="overflow-x-auto" tabIndex={0} role="region" aria-label={fieldLabel(table.name)}>
      <table className="w-full text-left text-[0.9375rem]">
        <thead>
          <tr className="border-b border-line bg-panel text-sm text-muted">
            <th scope="col" className="w-12 py-3 pl-4 pr-2 font-medium">
              <span className="sr-only">Item</span>
            </th>
            {table.columns.map((column) => (
              <th
                key={column}
                scope="col"
                className={`whitespace-nowrap px-3 py-3 font-medium ${numeric(column) ? "text-right" : ""}`}
              >
                {fieldLabel(column)}
              </th>
            ))}
          </tr>
        </thead>
        <tbody className="divide-y divide-line">
          {table.rows.map((row, index) => (
            <tr key={index} onClick={() => onOpen(row.item)} className="cursor-pointer hover:bg-panel">
              <td className="py-1 pl-2 pr-1">
                <button
                  type="button"
                  aria-label={`Open item ${row.item + 1}`}
                  className="min-h-11 min-w-10 rounded-md text-sm tabular-nums text-muted hover:text-ink"
                >
                  {row.item + 1}
                </button>
              </td>
              {table.columns.map((column) => (
                <td key={column} className={`max-w-72 px-3 py-2 ${numeric(column) ? "text-right tabular-nums" : ""}`}>
                  <CellValue name={column} value={row.values[column]} />
                </td>
              ))}
            </tr>
          ))}
          {Array.from({ length: waitingRows }, (_, index) => (
            <tr key={`waiting-${index}`} aria-hidden>
              <td colSpan={table.columns.length + 1} className="px-4 py-5">
                <span className="block h-3 rounded bg-line/60" style={{ width: `${80 - index * 12}%` }} />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
