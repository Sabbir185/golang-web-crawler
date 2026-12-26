"use client";

import { useSearchParams } from "next/navigation";
import { useVisit } from "@/hooks/use-visit";
import { CrawlForm } from "./crawl-form";

export function NewCrawl() {
  const visit = useVisit();
  const address = useSearchParams().get("url") ?? "";
  return <CrawlForm key={`${visit}:${address}`} initialAddress={address} />;
}
