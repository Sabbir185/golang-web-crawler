import { isObject } from "./shape";
import type { JobRecord, JsonObject, JsonValue } from "./types";

export type ResultRow = {
  item: number;
  values: Record<string, JsonValue>;
};

export type ResultTable = {
  name: string;
  columns: string[];
  rows: ResultRow[];
};

export const ITEMS_TABLE = "items";
const IMAGE_NAME = /(image|photo|picture|thumbnail)/i;
const IMAGE_ADDRESS = /^https?:\/\//;

export function toTables(records: JobRecord[]): ResultTable[] {
  const items: ResultRow[] = [];
  const lists = new Map<string, ResultRow[]>();
  records.forEach((record, item) => {
    const values: Record<string, JsonValue> = {};
    for (const [path, value] of flatten(record.data)) {
      if (Array.isArray(value) && value.some(isObject)) {
        const rows = lists.get(path) ?? [];
        rows.push(...value.filter(isObject).map((entry) => ({ item, values: Object.fromEntries(flatten(entry)) })));
        lists.set(path, rows);
      } else {
        values[path] = value;
      }
    }
    items.push({ item, values });
  });
  return [
    { name: ITEMS_TABLE, columns: columnsOf(items), rows: items },
    ...Array.from(lists, ([name, rows]) => ({ name, columns: columnsOf(rows), rows })),
  ];
}

export function imagesOf(name: string, value: JsonValue): string[] {
  if (!IMAGE_NAME.test(name)) {
    return [];
  }
  const addresses = Array.isArray(value) ? value : [value];
  return addresses.filter((address): address is string => typeof address === "string" && IMAGE_ADDRESS.test(address));
}

export function titleOf(data: JsonObject): string {
  const key = Object.keys(data).find((name) => /(name|title)$/i.test(name) && typeof data[name] === "string");
  return key ? String(data[key]) : "Item";
}

export function fieldLabel(path: string): string {
  const words = path.replace(/^image_urls?$/, "images").replaceAll("_", " ").replaceAll(".", " › ");
  return words.charAt(0).toUpperCase() + words.slice(1);
}

function flatten(data: JsonObject, prefix = ""): [string, JsonValue][] {
  return Object.entries(data).flatMap(([name, value]) => {
    if (value === null || value === "" || (Array.isArray(value) && value.length === 0)) {
      return [];
    }
    return isObject(value) ? flatten(value, `${prefix}${name}.`) : [[`${prefix}${name}`, value] as [string, JsonValue]];
  });
}

function columnsOf(rows: ResultRow[]): string[] {
  const names = [...new Set(rows.flatMap((row) => Object.keys(row.values)))];
  const isImage = (name: string) => rows.some((row) => name in row.values && imagesOf(name, row.values[name]).length > 0);
  const images = names.filter(isImage);
  return [...images, ...names.filter((name) => !images.includes(name))];
}
