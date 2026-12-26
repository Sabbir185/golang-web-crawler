"use client";

import { Button } from "@/components/ui/button";

export default function ErrorPage({ reset }: { error: Error; reset: () => void }) {
  return (
    <div className="max-w-xl px-4 py-10 sm:px-8 lg:px-12">
      <h1 className="text-2xl font-semibold">This page could not be shown</h1>
      <p className="mb-8 mt-3 text-body">Your crawls are safe. Try loading the page again.</p>
      <Button onClick={reset}>Try again</Button>
    </div>
  );
}
