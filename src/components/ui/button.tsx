import Link from "next/link";
import type { ComponentProps } from "react";

const variants = {
  primary: "bg-accent text-white hover:bg-accent-dark disabled:bg-line disabled:text-muted",
  quiet: "border border-strong bg-white text-ink hover:bg-panel disabled:text-muted",
};

type Variant = keyof typeof variants;

export const buttonStyles = (variant: Variant = "primary", className = "") =>
  `inline-flex min-h-11 items-center justify-center gap-2 whitespace-nowrap rounded-md px-4 font-medium transition-colors ${variants[variant]} ${className}`;

export function Button({
  variant,
  className,
  type = "button",
  ...props
}: ComponentProps<"button"> & { variant?: Variant }) {
  return <button type={type} className={buttonStyles(variant, className)} {...props} />;
}

export function ButtonLink({ variant, className, ...props }: ComponentProps<typeof Link> & { variant?: Variant }) {
  return <Link className={buttonStyles(variant, className)} {...props} />;
}
