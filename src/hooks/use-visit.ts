import { useLayoutEffect, useState } from "react";

export function useVisit(): number {
  const [visit, setVisit] = useState(0);

  useLayoutEffect(() => () => setVisit((current) => current + 1), []);

  return visit;
}
