import { Suspense } from "react";
import { NewCrawl } from "@/components/crawl-form/new-crawl";
import { RecentCrawls } from "@/components/shell/recent-crawls";

export default function HomePage() {
  return (
    <div className="max-w-4xl px-4 py-8 sm:px-8 lg:px-12 lg:py-10">
      <h1 className="text-2xl font-semibold">New crawl</h1>
      <p className="mt-1 text-body">
        Enter a page that lists products or articles. The items are saved as an Excel or JSON file.
      </p>
      <Suspense>
        <NewCrawl />
      </Suspense>
      <div className="mt-12 lg:hidden">
        <RecentCrawls />
      </div>
    </div>
  );
}
