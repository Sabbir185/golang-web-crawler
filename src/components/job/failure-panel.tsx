import { ShieldAlert, TriangleAlert } from "lucide-react";
import { ButtonLink } from "@/components/ui/button";
import { hostOf } from "@/lib/address";
import type { Job } from "@/lib/types";
import { AlternativeForm } from "./alternative-form";

export function FailurePanel({ job }: { job: Job }) {
  const Icon = job.blocked ? ShieldAlert : TriangleAlert;
  return (
    <section role="alert" className="mt-6 max-w-3xl rounded-md border border-line p-5 sm:p-6">
      <h2 className="flex items-center gap-2 text-lg font-semibold">
        <Icon aria-hidden className={`size-5 shrink-0 ${job.blocked ? "text-warn" : "text-danger"}`} />
        {job.blocked ? `${hostOf(job.reference_url)} blocks automated access` : "No items could be collected"}
      </h2>
      <p className="mt-2 max-w-2xl break-words text-body">{job.message}.</p>
      <AlternativeForm job={job} />
      <p className="mt-6 border-t border-line pt-5 text-sm text-muted">
        Wrong address?{" "}
        <ButtonLink
          href={`/?url=${encodeURIComponent(job.reference_url)}`}
          variant="quiet"
          className="ml-2"
        >
          Change it
        </ButtonLink>
      </p>
    </section>
  );
}
