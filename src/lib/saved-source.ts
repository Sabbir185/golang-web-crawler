import { hostOf, withProtocol } from "./address";

export type SavedSource = "unknown" | "ready" | "none";

export function savedSourceFor(address: string, domains: string[] | undefined): SavedSource {
  const host = hostOf(withProtocol(address)).toLowerCase();
  if (!domains || !/\.[a-z]{2,}$/.test(host)) {
    return "unknown";
  }
  return domains.some((domain) => host === domain || host.endsWith(`.${domain}`)) ? "ready" : "none";
}
