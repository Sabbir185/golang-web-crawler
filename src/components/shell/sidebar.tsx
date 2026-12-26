import { Plus } from "lucide-react";
import Link from "next/link";
import { Suspense } from "react";
import { buttonStyles } from "@/components/ui/button";
import { Logo } from "./logo";
import { RecentCrawls } from "./recent-crawls";

export function Sidebar() {
  return (
    <header className="flex items-center justify-between gap-4 border-b border-line bg-panel px-4 py-3 sm:px-8 lg:sticky lg:top-0 lg:h-dvh lg:flex-col lg:items-stretch lg:justify-start lg:gap-6 lg:overflow-y-auto lg:border-b-0 lg:border-r lg:px-4 lg:py-6">
      <Link href="/" className="flex items-center gap-2.5 rounded-md text-lg font-semibold tracking-tight lg:px-2">
        <Logo />
        Crawlify
      </Link>
      <Link href="/" className={buttonStyles("quiet", "px-4 lg:justify-start")}>
        <Plus aria-hidden className="size-4" />
        New crawl
      </Link>
      <div className="hidden lg:block">
        <Suspense>
          <RecentCrawls />
        </Suspense>
      </div>
    </header>
  );
}
