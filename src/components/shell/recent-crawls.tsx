"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useSyncExternalStore } from "react";
import { hostOf, pathOf } from "@/lib/address";
import { emptyHistory, readHistory, watchHistory } from "@/lib/history";

export function RecentCrawls() {
  const pathname = usePathname();
  const entries = useSyncExternalStore(watchHistory, readHistory, emptyHistory);
  if (entries.length === 0) {
    return null;
  }
  return (
    <nav aria-label="Recent crawls">
      <h2 className="mb-2 text-sm font-medium text-muted lg:px-2">Recent</h2>
      <ul className="grid gap-0.5">
        {entries.map((entry) => {
          const href = `/jobs/${entry.id}`;
          return (
            <li key={entry.id}>
              <Link
                href={href}
                aria-current={pathname === href ? "page" : undefined}
                className="block rounded px-2 py-2 hover:bg-line/60 aria-[current=page]:bg-accent-soft"
              >
                <span className="block truncate text-[0.9375rem] font-medium">{hostOf(entry.url)}</span>
                <span className="block truncate text-sm text-muted">{pathOf(entry.url) || "Home page"}</span>
              </Link>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
