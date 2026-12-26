import type { JsonObject, JsonValue } from "./types";

export type ParsedShape = { shape: JsonObject; error: null } | { shape: null; error: string };

export const exampleShape = `{
  "name": "Classic T-shirt",
  "price": 4400,
  "in_stock": true,
  "image_urls": ["https://example.com/shirt.jpg"],
  "size_chart": [
    { "size": "M", "measurement": "Chest", "value": 98, "unit": "cm" }
  ]
}`;

export function parseShape(text: string): ParsedShape {
  try {
    const value = JSON.parse(text) as JsonValue;
    if (!isObject(value) || Object.keys(value).length === 0) {
      return { shape: null, error: "Start with { and add at least one field" };
    }
    return { shape: value, error: null };
  } catch (error) {
    return { shape: null, error: describeSyntaxError(text, error) };
  }
}

export function isObject(value: JsonValue | undefined): value is JsonObject {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function describeSyntaxError(text: string, error: unknown): string {
  const position = error instanceof Error ? /position (\d+)/.exec(error.message) : null;
  if (!position) {
    return "This is not complete JSON yet. Check the quotes, commas and brackets";
  }
  const line = text.slice(0, Number(position[1])).split("\n").length;
  return `Line ${line} is not valid JSON. Check the quotes, commas and brackets`;
}
