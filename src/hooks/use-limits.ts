import { useEffect, useState } from "react";
import { getLimits } from "@/lib/api";
import type { Limits } from "@/lib/types";

export function useLimits() {
  const [limits, setLimits] = useState<Limits | null>(null);

  useEffect(() => {
    let active = true;
    getLimits()
      .then((latest) => active && setLimits(latest))
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, []);

  return limits;
}
