import type { Metadata } from "next";
import { Suspense } from "react";
import { JobView } from "@/components/job/job-view";

export const metadata: Metadata = {
  title: "Crawl",
  robots: { index: false },
};

async function JobContent({ params }: Pick<PageProps<"/jobs/[id]">, "params">) {
  const { id } = await params;
  return <JobView key={id} id={id} />;
}

export default function JobPage({ params }: PageProps<"/jobs/[id]">) {
  return (
    <Suspense>
      <JobContent params={params} />
    </Suspense>
  );
}
