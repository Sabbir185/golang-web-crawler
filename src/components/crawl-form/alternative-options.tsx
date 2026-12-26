import { TextField } from "@/components/ui/field";
import { hostOf, withProtocol } from "@/lib/address";
import { savedSourceFor } from "@/lib/saved-source";
import { OptionRow } from "./option-row";

type AlternativeOptionsProps = {
  crawlAddress: string;
  savedDomains?: string[];
  address: string;
  error?: string;
  automatic: boolean;
  onAddress: (address: string) => void;
  onAutomatic: (automatic: boolean) => void;
};

export function AlternativeOptions({
  crawlAddress,
  savedDomains,
  address,
  error,
  automatic,
  onAddress,
  onAutomatic,
}: AlternativeOptionsProps) {
  const saved = savedSourceFor(crawlAddress, savedDomains);
  const host = hostOf(withProtocol(crawlAddress));
  const details = {
    unknown: "Tried when the site cannot be read.",
    ready: `There is one for ${host}.`,
    none: `There is none for ${host}. Enter another site below.`,
  };

  return (
    <OptionRow title="If the site blocks crawlers" detail="You are told when that happens. Say where to look instead.">
      <label className="flex items-start gap-3 has-enabled:cursor-pointer">
        <input
          type="checkbox"
          checked={automatic && saved !== "none"}
          disabled={saved === "none"}
          onChange={(event) => onAutomatic(event.target.checked)}
          className="mt-0.5 size-5 shrink-0 accent-accent"
        />
        <span>
          <span className="block font-medium">Use a saved source for that site</span>
          <span className="mt-0.5 block text-sm text-muted">{details[saved]}</span>
        </span>
      </label>
      <div className="mt-5">
        <TextField
          id="alternative-address"
          label="Another site with the same items"
          hint="This one is tried first. The result always names the site it came from."
          inputMode="url"
          autoCapitalize="none"
          spellCheck={false}
          placeholder="https://another-store.com/products"
          value={address}
          error={error}
          onChange={(event) => onAddress(event.target.value)}
        />
      </div>
    </OptionRow>
  );
}
