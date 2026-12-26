"use client";

import { useRouter } from "next/navigation";
import { useId, useState } from "react";
import { Button } from "@/components/ui/button";
import { FieldError, TextField } from "@/components/ui/field";
import { useLimits } from "@/hooks/use-limits";
import { withProtocol } from "@/lib/address";
import { ApiError, createJob, errorMessage } from "@/lib/api";
import { rememberJob } from "@/lib/history";
import { savedSourceFor } from "@/lib/saved-source";
import type { Job, JobRequest } from "@/lib/types";

export function AlternativeForm({ job }: { job: Job }) {
  const router = useRouter();
  const saved = savedSourceFor(job.reference_url, useLimits()?.saved_domains);
  const addressId = useId();
  const [address, setAddress] = useState("");
  const [sending, setSending] = useState(false);
  const [problem, setProblem] = useState<string>();
  const [failure, setFailure] = useState<string | null>(null);

  async function start(alternative: Pick<JobRequest, "alternative_url" | "allow_alternative">) {
    setSending(true);
    setProblem(undefined);
    setFailure(null);
    try {
      const next = await createJob({
        reference_url: job.reference_url,
        shape: job.auto_shape ? undefined : job.shape,
        item_limit: job.item_limit,
        ...alternative,
      });
      rememberJob(next);
      router.push(`/jobs/${next.id}`);
    } catch (error) {
      const invalid = error instanceof ApiError ? error.fields.alternative_url : undefined;
      setProblem(invalid);
      setFailure(invalid ? null : errorMessage(error));
      setSending(false);
    }
  }

  function submit(event: React.FormEvent) {
    event.preventDefault();
    start({ alternative_url: withProtocol(address), allow_alternative: job.allow_alternative });
  }

  return (
    <form onSubmit={submit} className="mt-6 max-w-2xl">
      <TextField
        id={addressId}
        label="Another site with the same items"
        inputMode="url"
        autoCapitalize="none"
        spellCheck={false}
        required
        placeholder="https://another-store.com/products"
        value={address}
        error={problem}
        onChange={(event) => setAddress(event.target.value)}
      />
      <div className="mt-4 flex flex-wrap gap-2">
        <Button type="submit" disabled={sending || !address.trim()}>
          {sending ? "Starting…" : "Collect from this site"}
        </Button>
        {!job.allow_alternative && saved === "ready" && (
          <Button variant="quiet" disabled={sending} onClick={() => start({ allow_alternative: true })}>
            Use the saved source
          </Button>
        )}
      </div>
      {failure && <FieldError>{failure}</FieldError>}
    </form>
  );
}
