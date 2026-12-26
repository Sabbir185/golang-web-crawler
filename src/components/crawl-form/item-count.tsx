import { TriangleAlert } from "lucide-react";
import { inputStyles } from "@/components/ui/field";
import { OptionRow } from "./option-row";

type ItemCountProps = {
  value: number;
  max: number;
  onChange: (value: number) => void;
};

export function ItemCount({ value, max, onChange }: ItemCountProps) {
  const tooMany = value > max;
  return (
    <OptionRow title="How many items" detail={`Up to ${max} in one crawl.`}>
      <input
        type="number"
        min={1}
        max={max}
        required
        value={value || ""}
        aria-label="How many items"
        aria-invalid={tooMany}
        aria-describedby={tooMany ? "item-count-warning" : undefined}
        onChange={(event) => onChange(Math.floor(Number(event.target.value)))}
        className={`${inputStyles} h-11 max-w-32 tabular-nums`}
      />
      {tooMany && (
        <p
          id="item-count-warning"
          role="alert"
          className="mt-3 flex items-start gap-2 rounded-md bg-warn-soft px-3 py-2 text-sm text-warn"
        >
          <TriangleAlert aria-hidden className="mt-0.5 size-4 shrink-0" />
          One crawl can collect at most {max} items. Lower the number to continue.
        </p>
      )}
    </OptionRow>
  );
}
