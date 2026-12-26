"use client";

import { ChevronDown } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { FieldError, inputStyles } from "@/components/ui/field";
import { useLimits } from "@/hooks/use-limits";
import { withProtocol } from "@/lib/address";
import { ApiError, createJob, errorMessage } from "@/lib/api";
import { rememberJob } from "@/lib/history";
import { parseShape } from "@/lib/shape";
import { AlternativeOptions } from "./alternative-options";
import { ItemCount } from "./item-count";
import { ShapeOptions } from "./shape-options";

const FALLBACK_LIMITS = { max_items: 300, default_items: 20, saved_domains: undefined };

export function CrawlForm({ initialAddress }: { initialAddress: string }) {
  const router = useRouter();
  const limits = useLimits() ?? FALLBACK_LIMITS;
  const [address, setAddress] = useState(initialAddress);
  const [itemCount, setItemCount] = useState<number | null>(null);
  const [alternativeAddress, setAlternativeAddress] = useState("");
  const [findAlternative, setFindAlternative] = useState(false);
  const [shapeText, setShapeText] = useState<string | null>(null);
  const [problems, setProblems] = useState<Record<string, string>>({});
  const [failure, setFailure] = useState<string | null>(null);
  const [sending, setSending] = useState(false);

  const items = itemCount ?? limits.default_items;
  const custom = shapeText === null ? null : parseShape(shapeText);
  const ready = items >= 1 && items <= limits.max_items && !custom?.error && !sending;

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    if (!ready) {
      return;
    }
    setSending(true);
    setProblems({});
    setFailure(null);
    try {
      const job = await createJob({
        reference_url: withProtocol(address),
        alternative_url: alternativeAddress.trim() ? withProtocol(alternativeAddress) : undefined,
        allow_alternative: findAlternative,
        shape: custom?.shape ?? undefined,
        item_limit: items,
      });
      rememberJob(job);
      router.push(`/jobs/${job.id}`);
    } catch (error) {
      setProblems(error instanceof ApiError ? error.fields : {});
      setFailure(errorMessage(error));
      setSending(false);
    }
  }

  return (
    <form onSubmit={submit} className="mt-6">
      <label htmlFor="address" className="mb-1.5 block font-medium">
        Page address
      </label>
      <div className="flex flex-col gap-2 sm:flex-row">
        <input
          id="address"
          inputMode="url"
          autoComplete="url"
          autoCapitalize="none"
          spellCheck={false}
          required
          placeholder="https://example.com/products"
          value={address}
          aria-invalid={Boolean(problems.reference_url)}
          aria-describedby={problems.reference_url ? "address-error" : undefined}
          onChange={(event) => setAddress(event.target.value)}
          className={`${inputStyles} min-h-11 min-w-0 sm:flex-1`}
        />
        <Button type="submit" disabled={!ready}>
          {sending ? "Starting…" : "Start crawl"}
        </Button>
      </div>
      {problems.reference_url && <FieldError id="address-error">{problems.reference_url}</FieldError>}
      {failure && !problems.reference_url && <FieldError>{failure}</FieldError>}

      <details className="group mt-3" open={Object.keys(problems).some((name) => name !== "reference_url") || undefined}>
        <summary className="inline-flex min-h-11 list-none items-center gap-2 rounded font-medium text-body hover:text-ink [&::-webkit-details-marker]:hidden">
          <ChevronDown aria-hidden className="size-4 transition-transform group-open:rotate-180" />
          Options
          <span className="font-normal text-muted">(optional)</span>
        </summary>
        <div className="mt-2 divide-y divide-line rounded-md border border-line">
          <ItemCount value={items} max={limits.max_items} onChange={setItemCount} />
          <AlternativeOptions
            crawlAddress={address}
            savedDomains={limits.saved_domains}
            address={alternativeAddress}
            error={problems.alternative_url}
            automatic={findAlternative}
            onAddress={setAlternativeAddress}
            onAutomatic={setFindAlternative}
          />
          <ShapeOptions value={shapeText} error={custom?.error ?? problems.shape} onChange={setShapeText} />
        </div>
      </details>
    </form>
  );
}
