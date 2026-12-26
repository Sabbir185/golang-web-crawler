import { FieldError, inputStyles } from "@/components/ui/field";
import { exampleShape } from "@/lib/shape";
import { OptionRow } from "./option-row";

type ShapeOptionsProps = {
  value: string | null;
  error?: string | null;
  onChange: (value: string | null) => void;
};

export function ShapeOptions({ value, error, onChange }: ShapeOptionsProps) {
  const choices = [
    { label: "Find them for me", selected: value === null, choose: () => onChange(null) },
    { label: "I will list them", selected: value !== null, choose: () => onChange(value ?? exampleShape) },
  ];
  return (
    <OptionRow title="Which fields" detail="Names, prices, images and sizes are found without any setup.">
      <div role="group" aria-label="Which fields" className="inline-flex rounded-md border border-strong">
        {choices.map(({ label, selected, choose }) => (
          <button
            key={label}
            type="button"
            aria-pressed={selected}
            onClick={choose}
            className="min-h-10 px-4 text-body first:rounded-l-md last:rounded-r-md aria-pressed:bg-accent-soft aria-pressed:font-medium aria-pressed:text-accent-dark"
          >
            {label}
          </button>
        ))}
      </div>
      {value !== null && (
        <div className="mt-4">
          <label htmlFor="shape" className="block text-sm text-muted">
            Describe one item as JSON. The values only show the type: text, number, true or false, link or list.
          </label>
          <textarea
            id="shape"
            rows={10}
            spellCheck={false}
            value={value}
            aria-invalid={Boolean(error)}
            aria-describedby={error ? "shape-error" : undefined}
            onChange={(event) => onChange(event.target.value)}
            className={`${inputStyles} mt-2 resize-y py-3 font-mono text-sm leading-relaxed`}
          />
          {error && <FieldError id="shape-error">{error}</FieldError>}
        </div>
      )}
    </OptionRow>
  );
}
