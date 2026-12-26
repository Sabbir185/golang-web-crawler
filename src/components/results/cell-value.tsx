import { ImageOff } from "lucide-react";
import { imagesOf } from "@/lib/results";
import type { JsonValue } from "@/lib/types";
import { RemoteImage } from "./remote-image";

type CellValueProps = {
  name: string;
  value: JsonValue | undefined;
};

export function CellValue({ name, value }: CellValueProps) {
  if (value === undefined || value === null) {
    return null;
  }
  const images = imagesOf(name, value);
  if (images.length > 0) {
    return (
      <RemoteImage
        src={images[0]}
        className="size-12 rounded-md bg-panel object-contain"
        fallback={<ImageOff aria-hidden className="size-5 text-muted" />}
      />
    );
  }
  return <span className="block truncate">{cellText(value)}</span>;
}

export function cellText(value: JsonValue): string {
  if (typeof value === "boolean") {
    return value ? "Yes" : "No";
  }
  if (typeof value === "number") {
    return value.toLocaleString("en", { maximumFractionDigits: 4 });
  }
  if (Array.isArray(value)) {
    return value.map(cellText).join(", ");
  }
  return typeof value === "object" ? JSON.stringify(value) : String(value);
}
