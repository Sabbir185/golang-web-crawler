"use client";

import { ExternalLink, X } from "lucide-react";
import { useEffect, useRef } from "react";
import { fieldLabel, imagesOf, titleOf } from "@/lib/results";
import { isObject } from "@/lib/shape";
import type { JobRecord, JsonObject, JsonValue } from "@/lib/types";
import { cellText } from "./cell-value";
import { RemoteImage } from "./remote-image";

type ItemPanelProps = {
  record: JobRecord;
  onClose: () => void;
};

export function ItemPanel({ record, onClose }: ItemPanelProps) {
  const dialog = useRef<HTMLDialogElement>(null);
  const images = Object.entries(record.data).flatMap(([name, value]) => imagesOf(name, value));
  const fields = Object.entries(record.data).filter(([name, value]) => imagesOf(name, value).length === 0);

  useEffect(() => {
    dialog.current?.showModal();
  }, []);

  return (
    <dialog
      ref={dialog}
      aria-labelledby="item-title"
      onClose={onClose}
      onClick={(event) => event.target === dialog.current && dialog.current.close()}
      className="fixed inset-y-0 left-auto right-0 m-0 h-dvh max-h-none w-full max-w-xl animate-panel overflow-y-auto bg-white"
    >
      <div className="p-5 sm:p-8">
        <div className="flex items-start justify-between gap-4">
          <h2 id="item-title" className="text-xl font-semibold leading-snug">
            {titleOf(record.data)}
          </h2>
          <button
            type="button"
            aria-label="Close"
            onClick={() => dialog.current?.close()}
            className="grid size-11 shrink-0 place-items-center rounded-md hover:bg-panel"
          >
            <X aria-hidden className="size-5" />
          </button>
        </div>
        <a
          href={record.url}
          target="_blank"
          rel="noopener noreferrer"
          className="mt-2 inline-flex min-h-11 items-center gap-2 font-medium underline underline-offset-4"
        >
          Open the original page
          <ExternalLink aria-hidden className="size-4" />
        </a>
        {images.length > 0 && (
          <div className="mt-4 flex gap-3 overflow-x-auto pb-2">
            {images.map((address) => (
              <RemoteImage
                key={address}
                src={address}
                className="size-40 shrink-0 rounded-md bg-panel object-contain"
                fallback="No image"
              />
            ))}
          </div>
        )}
        <dl className="mt-4 divide-y divide-line">
          {fields.map(([name, value]) => (
            <div key={name} className="py-4">
              <dt className="text-sm text-muted">{fieldLabel(name)}</dt>
              <dd className="mt-1 break-words">
                <FieldValue value={value} />
              </dd>
            </div>
          ))}
        </dl>
      </div>
    </dialog>
  );
}

function FieldValue({ value }: { value: JsonValue }) {
  if (Array.isArray(value) && value.some(isObject)) {
    return <ObjectList rows={value.filter(isObject)} />;
  }
  if (isObject(value)) {
    return <ObjectList rows={[value]} />;
  }
  return cellText(value);
}

function ObjectList({ rows }: { rows: JsonObject[] }) {
  const columns = [...new Set(rows.flatMap((row) => Object.keys(row)))];
  return (
    <div className="mt-1 overflow-x-auto">
      <table className="w-full text-left text-[0.9375rem]">
        <thead className="border-b border-line text-sm text-muted">
          <tr>
            {columns.map((column) => (
              <th key={column} scope="col" className="py-2 pr-4 font-medium">
                {fieldLabel(column)}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row, index) => (
            <tr key={index}>
              {columns.map((column) => (
                <td key={column} className="py-1.5 pr-4 align-top">
                  {row[column] === undefined ? null : cellText(row[column])}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
