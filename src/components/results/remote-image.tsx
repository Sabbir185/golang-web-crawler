"use client";

import { useState, type ReactNode } from "react";

type RemoteImageProps = {
  src: string;
  className: string;
  fallback: ReactNode;
};

export function RemoteImage({ src, className, fallback }: RemoteImageProps) {
  const [broken, setBroken] = useState(false);
  if (broken) {
    return <span className={`${className} grid place-items-center`}>{fallback}</span>;
  }
  return (
    <img
      src={src}
      alt=""
      loading="lazy"
      referrerPolicy="no-referrer"
      onError={() => setBroken(true)}
      className={className}
    />
  );
}
